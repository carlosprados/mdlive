// Package check opens the finished page in headless Chrome, in both themes
// and at a phone's width and a laptop's, and stops the build on what would
// reach the reader broken: an error the page logs, a request off the page, a
// block that drew nothing, words that do not read on their ground, a page
// wider than the screen, a face that failed to load. The exit code of a
// build says nothing about any of these; only the browser does.
package check

import (
	_ "embed"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/carlosprados/mdlive/internal/browser"
)

//go:embed check.js
var script string

// Widths the page must fit: a phone and a laptop.
var Widths = []int64{390, 1280}

// SlideW and SlideH are the screen a slide is laid out for (see present.js).
const SlideW, SlideH = 1280, 720

const height = 900

type contrastFinding struct {
	FG, BG, Sample, Heading string
	Ratio, Need             float64
	Count                   int
	Code                    bool
}

type blockFinding struct {
	Name, Why string
	Table     bool
}

type overflowFinding struct {
	Tag, Name, Heading, Sample string
	Width, Right, Viewport     int
	Fixed                      bool // a width written in the source's HTML
}

// Run checks the page at pageURL and returns every problem found, each a
// sentence naming where it is and the fix; none is a clean page.
func Run(br *browser.Browser, pageURL string) ([]string, error) {
	page, events, err := br.Visit(pageURL, Widths[len(Widths)-1], height)
	if err != nil {
		return nil, fmt.Errorf("browser check: %w", err)
	}
	defer page.Close()
	var ok bool
	if err := page.Eval(script, &ok, 10*time.Second); err != nil {
		return nil, fmt.Errorf("browser check: %w", err)
	}
	var problems []string
	add := func(f string, a ...any) { problems = append(problems, fmt.Sprintf(f, a...)) }

	if err := waitReady(page); err != nil {
		add("the charts did not finish drawing in 15 s: %v", err)
	}
	var isDark bool
	if err := page.Eval("__mdliveCheck.dark()", &isDark, 5*time.Second); err == nil && !isDark {
		add("the page did not open in the dark theme, which is mdlive's default: this is mdlive's defect, please report it")
	}
	for i, theme := range []string{"dark", "light"} {
		if i == 1 {
			var toggled bool
			if err := page.Eval("__mdliveCheck.toggle()", &toggled, 5*time.Second); err != nil || !toggled {
				add("the page has no theme switch: this is mdlive's defect, please report it")
				break
			}
			if err := waitReady(page); err != nil {
				add("the charts did not redraw in the light theme in 15 s: %v", err)
			}
		}
		var blocks []blockFinding
		if err := page.Eval("__mdliveCheck.blocks()", &blocks, 10*time.Second); err != nil {
			return nil, err
		}
		for _, b := range blocks {
			if b.Table {
				add("%s %s (%s theme): this is mdlive's defect, please report it", b.Name, b.Why, theme)
				continue
			}
			add("%s %s (%s theme). Check that its data has rows and that each field it plots is a column of the data", b.Name, b.Why, theme)
		}
		var low []contrastFinding
		if err := page.Eval("__mdliveCheck.contrast()", &low, 20*time.Second); err != nil {
			return nil, err
		}
		for _, c := range low {
			where := ""
			if c.Heading != "" {
				where = fmt.Sprintf(" under %q", c.Heading)
			}
			fix := "a colour set in raw HTML in the source, or the brand's colour: take it out of the source, or check the brand's colors in brand.yaml"
			if c.Code {
				fix = "code highlighting is mdlive's: this is mdlive's defect, please report it"
			}
			add("%d run(s) of text read at %.2f:1, under %.1f:1, in the %s theme%s: %q, %s on %s. Fix: %s",
				c.Count, c.Ratio, c.Need, theme, where, c.Sample, c.FG, c.BG, fix)
		}
		var faces []string
		if err := page.Eval("__mdliveCheck.fonts()", &faces, 5*time.Second); err != nil {
			return nil, err
		}
		for _, f := range faces {
			add("the face %s failed to load: the page falls back to another, wider or narrower than the one it was laid out for. Run mdlive doctor, or clear ~/.cache/mdlive/fonts", f)
		}
	}

	seen := map[string]bool{}
	for _, w := range Widths {
		if err := page.Resize(w, height); err != nil {
			return nil, err
		}
		// A block that redraws to its new width is measured once it has.
		var settled bool
		if err := page.Eval("__mdliveCheck.settle()", &settled, 5*time.Second); err != nil {
			return nil, err
		}
		if err := waitReady(page); err != nil {
			add("the charts did not redraw at %d px in 15 s: %v", w, err)
		}
		var wide []overflowFinding
		if err := page.Eval("__mdliveCheck.overflow()", &wide, 10*time.Second); err != nil {
			return nil, err
		}
		for _, o := range wide {
			what := o.Name
			if what == "" {
				what = fmt.Sprintf("a %s (%q)", o.Tag, o.Sample)
			}
			key := what + o.Heading
			if seen[key] {
				continue
			}
			seen[key] = true
			where := ""
			if o.Heading != "" && o.Name == "" { // a block's name carries its heading
				where = fmt.Sprintf(" under %q", o.Heading)
			}
			add("%s%s runs to %d px on a %d px wide screen: the page scrolls sideways. Fix: %s",
				what, where, o.Right, o.Viewport, overflowFix(o))
		}
	}

	slides, err := checkSlides(page)
	if err != nil {
		return nil, err
	}
	problems = append(problems, slides...)

	own := ""
	if u, err := url.Parse(pageURL); err == nil {
		own = u.Host
	}
	offline := map[string]bool{}
	for _, e := range events() {
		switch e.Kind {
		case "request":
			u, err := url.Parse(e.Text)
			if err != nil || u.Scheme == "file" || u.Scheme == "data" || u.Scheme == "blob" || u.Scheme == "about" {
				continue
			}
			if own != "" && u.Host == own {
				continue // the page's own server, in serve
			}
			offline[e.Text] = true
		case "console", "exception":
			if e.Text == "" || strings.Contains(e.Text, "net::ERR_PROXY_CONNECTION_FAILED") {
				continue // a blocked request, reported as one below
			}
			add("the page logs an error in the browser: %s. Fix: if it names a chart, its spec; otherwise this is mdlive's defect, please report it", firstLine(e.Text))
		}
	}
	var urls []string
	for u := range offline {
		urls = append(urls, u)
	}
	sort.Strings(urls)
	for _, u := range urls {
		add("the page fetches %s when it opens: offline, or on another machine, that is missing. Fix: download it beside the source and link the file", u)
	}
	return problems, nil
}

// checkSlides holds a talk (style: slides) to the screen: every slide, each
// step shown, must fit 1280 × 720, the size the slides are laid out at and
// zoomed from. A page that is not a talk may be shown as slides too, and a
// long section then scrolls; nothing is measured for it. Overflow is layout,
// the same in either theme, so it is measured in one.
func checkSlides(page *browser.Page) ([]string, error) {
	var deck bool
	if err := page.Eval("!!(window.__mdlivePresent && __mdlivePresent.deck)", &deck, 5*time.Second); err != nil || !deck {
		return nil, err
	}
	if err := page.Resize(SlideW, SlideH); err != nil {
		return nil, err
	}
	var n int
	if err := page.Eval("__mdlivePresent.count()", &n, 5*time.Second); err != nil {
		return nil, err
	}
	var out []string
	for i := 0; i < n; i++ {
		var shown, settled bool
		if err := page.Eval(fmt.Sprintf("__mdlivePresent.show(%d)", i), &shown, 5*time.Second); err != nil {
			return nil, err
		}
		if err := page.Eval("__mdliveCheck.settle()", &settled, 5*time.Second); err != nil {
			return nil, err
		}
		if err := waitReady(page); err != nil {
			out = append(out, fmt.Sprintf("slide %d: the charts did not redraw in 15 s: %v", i+1, err))
		}
		var m struct {
			Title       string
			Down, Right int
		}
		js := fmt.Sprintf(`(() => { const m = document.querySelector("main");
			return {Title: __mdlivePresent.title(%d) || "",
				Down: Math.round(m.scrollHeight - m.clientHeight),
				Right: Math.round(m.scrollWidth - m.clientWidth)}; })()`, i)
		if err := page.Eval(js, &m, 5*time.Second); err != nil {
			return nil, err
		}
		var over []string
		if m.Down > 1 {
			over = append(over, fmt.Sprintf("%d px past the bottom", m.Down))
		}
		if m.Right > 1 {
			over = append(over, fmt.Sprintf("%d px past the right edge", m.Right))
		}
		if len(over) > 0 {
			out = append(out, fmt.Sprintf("slide %d %q runs %s of the %d × %d screen, with every step shown. Fix: split it with another ##, cut it, or make its figure smaller",
				i+1, m.Title, strings.Join(over, " and "), SlideW, SlideH))
		}
	}
	var done bool
	if err := page.Eval("__mdlivePresent.exit()", &done, 5*time.Second); err != nil {
		return nil, err
	}
	return out, nil
}

func waitReady(page *browser.Page) error {
	deadline := time.Now().Add(15 * time.Second)
	for {
		var ready bool
		if err := page.Eval("__mdliveCheck.ready()", &ready, 10*time.Second); err != nil {
			return err
		}
		if ready {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("still drawing")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func overflowFix(o overflowFinding) string {
	switch {
	case o.Fixed:
		return "a width written by hand in raw HTML in the source: take it out"
	case strings.HasPrefix(o.Tag, "table"):
		return "fewer columns, or shorter words in its cells (a long URL or identifier does not wrap)"
	case strings.HasPrefix(o.Tag, "img"):
		return "this picture has a fixed width in the source: take it out"
	case o.Name != "":
		return "the block is wider than the screen: this is mdlive's defect, please report it"
	}
	return "a long unbroken word (a URL, a path, an identifier): shorten it, or move it into a code block, which scrolls on its own"
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
