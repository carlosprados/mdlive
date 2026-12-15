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
	Chart                   string // the chart the text is in, when it is
	Step                    int    // the step of a stepped block it shows on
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
// sentence naming where it is and the fix; none is a clean page. guard, when
// given, judges the page's text: all of it, hidden included, since whoever
// receives the file has all of it.
func Run(br *browser.Browser, pageURL string, guard func(text string) []string) (problems, warnings []string, err error) {
	page, events, err := br.Visit(pageURL, Widths[len(Widths)-1], height)
	if err != nil {
		return nil, nil, fmt.Errorf("browser check: %w", err)
	}
	defer page.Close()
	var ok bool
	if err := page.Eval(script, &ok, 10*time.Second); err != nil {
		return nil, nil, fmt.Errorf("browser check: %w", err)
	}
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
			return nil, nil, err
		}
		for _, b := range blocks {
			if b.Table {
				add("%s %s (%s theme): this is mdlive's defect, please report it", b.Name, b.Why, theme)
				continue
			}
			add("%s %s (%s theme). Check that its data has rows and that each field it plots is a column of the data", b.Name, b.Why, theme)
		}
		var low, stepped []contrastFinding
		if err := page.Eval("__mdliveCheck.contrast()", &low, 20*time.Second); err != nil {
			return nil, nil, err
		}
		if err := page.Eval("__mdliveCheck.steps()", &stepped, 60*time.Second); err != nil {
			return nil, nil, err
		}
		low = append(low, stepped...)
		for _, c := range low {
			where := ""
			if c.Heading != "" {
				where = fmt.Sprintf(" under %q", c.Heading)
			}
			fix := "a colour set in raw HTML in the source, or the brand's colour: take it out of the source, or check the brand's colors in brand.yaml"
			if c.Code {
				fix = "code highlighting is mdlive's: this is mdlive's defect, please report it"
			}
			if c.Step > 0 {
				where = fmt.Sprintf(" in %s at step %d", c.Chart, c.Step)
				fix = "the words a scene draws are in the page's text on its surface: this is mdlive's defect, please report it, unless the brand's colours in brand.yaml set them"
			} else if c.Chart != "" {
				where += " in " + c.Chart
				fix = "a label on a mark lies on the series colour: move it off the mark (a text mark with radius past the slices, dx/dy past the bar), or give it a colour that reads on that one (\"color\": {\"value\": \"white\"} on a dark series)"
			}
			add("%d run(s) of text read at %.2f:1, under %.1f:1, in the %s theme%s: %q, %s on %s. Fix: %s",
				c.Count, c.Ratio, c.Need, theme, where, c.Sample, c.FG, c.BG, fix)
		}
		var faces []string
		if err := page.Eval("__mdliveCheck.fonts()", &faces, 5*time.Second); err != nil {
			return nil, nil, err
		}
		for _, f := range faces {
			add("the face %s failed to load: the page falls back to another, wider or narrower than the one it was laid out for. Run mdlive doctor, or clear ~/.cache/mdlive/fonts", f)
		}
	}

	seen := map[string]bool{}
	for _, w := range Widths {
		if err := page.Resize(w, height); err != nil {
			return nil, nil, err
		}
		// A block that redraws to its new width is measured once it has.
		var settled bool
		if err := page.Eval("__mdliveCheck.settle()", &settled, 5*time.Second); err != nil {
			return nil, nil, err
		}
		if err := waitReady(page); err != nil {
			add("the charts did not redraw at %d px in 15 s: %v", w, err)
		}
		var wide []overflowFinding
		if err := page.Eval("__mdliveCheck.overflow()", &wide, 10*time.Second); err != nil {
			return nil, nil, err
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

	if guard != nil {
		var text string
		if err := page.Eval(pageText, &text, 10*time.Second); err != nil {
			return nil, nil, err
		}
		problems = append(problems, guard(text)...)
	}

	slides, small, err := checkSlides(page)
	if err != nil {
		return nil, nil, err
	}
	problems = append(problems, slides...)

	// A slide on a picture: whether its words read over it depends on the
	// picture, which is not measured. A colour is: present.js inks the
	// words white or dark against it. The author who looked says so on the
	// slide, naming the picture looked at: another picture warns again.
	var pictured []struct{ Title, Image, Checked string }
	if err := page.Eval(`[...document.querySelectorAll("section[data-background-image]")].map(s => ({Title: (s.querySelector("h1, h2") || s).textContent.trim(), Image: s.dataset.backgroundName || s.dataset.backgroundImage, Checked: s.dataset.backgroundChecked || ""}))`, &pictured, 5*time.Second); err != nil {
		return nil, nil, err
	}
	for _, p := range pictured {
		switch p.Checked {
		case p.Image:
		case "":
			small = append(small, fmt.Sprintf("slide %q has a background image: whether its text reads over the picture is not measured. Fix: look at it in both themes, lower background-opacity if it does not read, then write background-checked=%q beside it", p.Title, p.Image))
		default:
			small = append(small, fmt.Sprintf("slide %q: background-checked names %q, but its picture is %q, not looked at. Fix: look at it in both themes, then write background-checked=%q", p.Title, p.Checked, p.Image, p.Image))
		}
	}

	own := ""
	if u, err := url.Parse(pageURL); err == nil {
		own = u.Host
	}
	// A favicon the front matter points at the site (/favicon.svg) is the
	// site's to serve: from disk it cannot load, and the tab only loses its
	// icon. Every other failed load still stops.
	var icons []string
	if err := page.Eval(`[...document.querySelectorAll("link[rel~=icon]")].map(l => l.href).filter(h => !h.startsWith("data:"))`, &icons, 5*time.Second); err != nil {
		return nil, nil, err
	}
	siteIcon := func(text string) bool {
		for _, h := range icons {
			if strings.Contains(text, h) {
				return true
			}
		}
		return false
	}
	offline := map[string]bool{}
	for _, e := range events() {
		if siteIcon(e.Text) {
			continue
		}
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
	return problems, small, nil
}

// pageText is every word of the page a reader can reach: its text nodes
// outside scripts and styles, hidden ones too (a tab, a collapsed block),
// the title, the head's meta and the attributes a browser shows or reads
// aloud. One line each, so a match never spans two.
const pageText = `(() => {
  const out = [document.title];
  const w = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  for (let n; (n = w.nextNode()); ) {
    if (!n.parentElement.closest("script, style")) out.push(n.nodeValue);
  }
  for (const e of document.querySelectorAll("meta[content]")) out.push(e.content);
  for (const e of document.querySelectorAll("[title], [aria-label], [alt], [placeholder]"))
    for (const a of ["title", "aria-label", "alt", "placeholder"]) if (e.hasAttribute(a)) out.push(e.getAttribute(a));
  return out.join("\n");
})()`

// checkSlides holds a talk (style: slides) to the screen: every slide, each
// step shown, must fit 1280 × 720, the size the slides are laid out at and
// zoomed from. present.js shrinks a slide's text to fit, down to a floor: a
// slide that fits only shrunk warns, since how small still reads is a
// judgement; one that runs past the screen even at the floor stops, since
// that is measured. A page that is not a talk may be shown as slides too, and
// a long section then shrinks and pages down: one that takes more than
// MaxPages screens warns, since the page itself is right as it is.
// Overflow is layout, the same in either theme, so it is measured in one.
func checkSlides(page *browser.Page) (problems, warnings []string, err error) {
	var deck, present bool
	if err := page.Eval("!!window.__mdlivePresent", &present, 5*time.Second); err != nil || !present {
		return nil, nil, err
	}
	if err := page.Eval("!!__mdlivePresent.deck", &deck, 5*time.Second); err != nil {
		return nil, nil, err
	}
	if err := page.Resize(SlideW, SlideH); err != nil {
		return nil, nil, err
	}
	var n int
	if err := page.Eval("__mdlivePresent.count()", &n, 5*time.Second); err != nil {
		return nil, nil, err
	}
	var long []string // slides of a page taking more than MaxPages screens
	for i := 0; i < n; i++ {
		var shown, settled bool
		if err := page.Eval(fmt.Sprintf("__mdlivePresent.show(%d)", i), &shown, 5*time.Second); err != nil {
			return nil, nil, err
		}
		if err := page.Eval("__mdliveCheck.settle()", &settled, 5*time.Second); err != nil {
			return nil, nil, err
		}
		if err := waitReady(page); err != nil {
			problems = append(problems, fmt.Sprintf("slide %d: the charts did not redraw in 15 s: %v", i+1, err))
		}
		var title string
		if err := page.Eval(fmt.Sprintf(`__mdlivePresent.title(%d) || ""`, i), &title, 5*time.Second); err != nil {
			return nil, nil, err
		}
		var empty []int
		if err := page.Eval(fmt.Sprintf("__mdlivePresent.empty(%d)", i), &empty, 5*time.Second); err != nil {
			return nil, nil, err
		}
		if len(empty) > 0 {
			problems = append(problems, fmt.Sprintf("slide %d %q: click(s) %v reveal nothing, and the reader thinks the page is stuck. Fix: take out a pause (. . .) with nothing after it, or a fragment-index no element uses", i+1, title, empty))
		}
		var f fitting
		if err := page.Eval("__mdlivePresent.fit()", &f, 5*time.Second); err != nil {
			return nil, nil, err
		}
		if f.Pages > 1 {
			var cuts []struct {
				Page int
				Text string
			}
			if err := page.Eval("__mdlivePresent.cuts()", &cuts, 10*time.Second); err != nil {
				return nil, nil, err
			}
			for _, c := range cuts {
				problems = append(problems, fmt.Sprintf("slide %d %q, presented, starts its page %d cutting %q: the room reads half a line. This is mdlive's paging, not the document: report it; meanwhile split the slide with another ##, so it takes one screen", i+1, title, c.Page, c.Text))
			}
		}
		if !deck {
			if f.Pages > MaxPages {
				long = append(long, fmt.Sprintf("%d %q (%d)", i+1, title, f.Pages))
			}
			continue
		}
		if p, w := f.judge(i+1, title); p != "" {
			problems = append(problems, p)
		} else if w != "" {
			warnings = append(warnings, w)
		}
	}
	var done bool
	if err := page.Eval("__mdlivePresent.exit()", &done, 5*time.Second); err != nil {
		return nil, nil, err
	}
	// One line for them all: a long report warns once, not per section.
	if len(long) > 0 {
		warnings = append(warnings, fmt.Sprintf("presented (P), these slides take more than %d screens each (in brackets): %s. Fine to read; to show it to a room, split them with another ##, or leave a long table to the page and put a summary on the slide",
			MaxPages, strings.Join(long, ", ")))
	}
	return problems, warnings, nil
}

// fitting is what present.js reports of a slide: the text size it fitted at,
// out of the full size, its floor, and what still runs past the screen.
type fitting struct {
	Size, Of, Floor int
	Down, Right     int
	Pages           int // screens it pages through, presented
}

// MaxPages is the most screens a slide of a page that is not a talk may
// take before the build warns.
const MaxPages = 3

// judge says whether a slide stops the build (problem) or only warns.
func (f fitting) judge(n int, title string) (problem, warning string) {
	var over []string
	if f.Down > 1 {
		over = append(over, fmt.Sprintf("%d px past the bottom", f.Down))
	}
	if f.Right > 1 {
		over = append(over, fmt.Sprintf("%d px past the right edge", f.Right))
	}
	if len(over) > 0 {
		return fmt.Sprintf("slide %d %q runs %s of the %d × %d screen, with every step shown and its text shrunk to %d px. Fix: split it with another ##, cut it, or make its figure smaller",
			n, title, strings.Join(over, " and "), SlideW, SlideH, f.Size), ""
	}
	if f.Size < f.Of {
		return "", fmt.Sprintf("slide %d %q fits only with its text at %d px of %d: it reads smaller than the others. Fix: split it with another ##, or cut it",
			n, title, f.Size, f.Of)
	}
	return "", ""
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

// Slides is every screen the page shows presented, as JPEG at twice
// 1280 × 720: each slide with every step shown, a page at a time, in the
// dark theme the page opens in.
func Slides(br *browser.Browser, pageURL string) ([][]byte, error) {
	frames, err := walk(br, pageURL, 2, false)
	if err != nil {
		return nil, err
	}
	shots := make([][]byte, len(frames))
	for i, f := range frames {
		shots[i] = f.JPEG
	}
	return shots, nil
}

// Frame is one screen of a talk as a click leaves it, for the video.
type Frame struct {
	JPEG  []byte
	Slide int     // 0-based
	Notes string  // the slide's speaker's notes as text, a paragraph a line; on a video only
	Hold  float64 // seconds on screen when the frame is motion filmed; 0: paced by the talk
}

// FilmSlow is how much slower a click's motion plays while it is filmed: a
// screenshot takes tens of milliseconds, and at full speed a packet would
// jump across the slide in three frames. Each frame is held 1/FilmSlow of
// the time it was on screen, so the video moves at the talk's own pace.
const FilmSlow = 3

// Frames is the talk click by click, at 1920 × 1080 in the dark theme:
// each step of each slide, and on its last step every page a long slide
// takes.
func Frames(br *browser.Browser, pageURL string) ([]Frame, error) {
	return walk(br, pageURL, 1.5, true)
}

// walk shows the page presented at scale × 1280 × 720 and takes a screen of
// every slide with every step shown, a page at a time; with steps, also one
// of every step before the last.
func walk(br *browser.Browser, pageURL string, scale float64, steps bool) ([]Frame, error) {
	page, _, err := br.Visit(pageURL, SlideW, SlideH)
	if err != nil {
		return nil, fmt.Errorf("slides: %w", err)
	}
	defer page.Close()
	var ok bool
	if err := page.Eval(script, &ok, 10*time.Second); err != nil {
		return nil, fmt.Errorf("slides: %w", err)
	}
	if err := page.ResizeScaled(SlideW, SlideH, scale); err != nil {
		return nil, err
	}
	// The check left the light theme chosen, and the page remembers it.
	var dark, toggled bool
	if err := page.Eval("__mdliveCheck.dark()", &dark, 5*time.Second); err == nil && !dark {
		if err := page.Eval("__mdliveCheck.toggle()", &toggled, 5*time.Second); err != nil {
			return nil, err
		}
		if err := waitReady(page); err != nil {
			return nil, err
		}
	}
	var n int
	if err := page.Eval("window.__mdlivePresent ? __mdlivePresent.count() : 0", &n, 5*time.Second); err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, fmt.Errorf("the page has no slides to print")
	}
	var shown, settled bool
	settle := func(i int) error {
		if err := page.Eval("__mdliveCheck.settle()", &settled, 5*time.Second); err != nil {
			return err
		}
		if err := waitReady(page); err != nil {
			return fmt.Errorf("slide %d: the charts did not redraw in 15 s: %w", i+1, err)
		}
		return nil
	}
	shoot := func() ([]byte, error) {
		// Two frames: the scroll and the sticky header painted.
		if err := page.Eval("new Promise(r => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))", &settled, 5*time.Second); err != nil {
			return nil, err
		}
		return page.Screenshot(80)
	}
	if steps {
		// No counter or step dots on a video: nobody clicks it.
		if err := page.Eval(`document.body.classList.add("mdlive-capture"), true`, &shown, 5*time.Second); err != nil {
			return nil, err
		}
	}
	var out []Frame
	for i := 0; i < n; i++ {
		var notes string
		if steps {
			if err := page.Eval(fmt.Sprintf("__mdlivePresent.notes(%d)", i), &notes, 5*time.Second); err != nil {
				return nil, err
			}
			var k int
			if err := page.Eval(fmt.Sprintf("__mdlivePresent.steps(%d)", i), &k, 5*time.Second); err != nil {
				return nil, err
			}
			for j := 0; j < k; j++ {
				if j > 0 {
					// The click from j-1 animates (a scene, a terminal): film it.
					motion, err := filmed(page, fmt.Sprintf("__mdlivePresent.step(%d, %d)", i, j), i, notes)
					if err != nil {
						return nil, err
					}
					out = append(out, motion...)
				} else if err := page.Eval(fmt.Sprintf("__mdlivePresent.step(%d, %d)", i, j), &shown, 5*time.Second); err != nil {
					return nil, err
				}
				if err := settle(i); err != nil {
					return nil, err
				}
				shot, err := shoot()
				if err != nil {
					return nil, err
				}
				out = append(out, Frame{JPEG: shot, Slide: i, Notes: notes})
			}
		}
		if steps && len(out) > 0 && out[len(out)-1].Slide == i {
			// The last click, from the step before it, is filmed too.
			motion, err := filmed(page, fmt.Sprintf("__mdlivePresent.show(%d)", i), i, notes)
			if err != nil {
				return nil, err
			}
			out = append(out, motion...)
		} else if err := page.Eval(fmt.Sprintf("__mdlivePresent.show(%d)", i), &shown, 5*time.Second); err != nil {
			return nil, err
		}
		if err := settle(i); err != nil {
			return nil, err
		}
		var f fitting
		if err := page.Eval("__mdlivePresent.fit()", &f, 5*time.Second); err != nil {
			return nil, err
		}
		for j := 0; j < max(1, f.Pages); j++ {
			if err := page.Eval(fmt.Sprintf("__mdlivePresent.page(%d)", j), &shown, 5*time.Second); err != nil {
				return nil, err
			}
			shot, err := shoot()
			if err != nil {
				return nil, err
			}
			out = append(out, Frame{JPEG: shot, Slide: i, Notes: notes})
		}
	}
	return out, nil
}

// filmed runs a click (call) with its motion on, slowed FilmSlow times, and
// screenshots it until nothing moves: the frames of a packet on its way, a
// command being typed. Nothing moving, it returns no frames.
func filmed(page *browser.Page, call string, slide int, notes string) ([]Frame, error) {
	var ok, moving bool
	if err := page.Eval(fmt.Sprintf("window.__mdliveFilm = %d, true", FilmSlow), &ok, 5*time.Second); err != nil {
		return nil, err
	}
	defer page.Eval("window.__mdliveFilm = 0, true", &ok, 5*time.Second)
	if err := page.Eval(call, &ok, 5*time.Second); err != nil {
		return nil, err
	}
	var out []Frame
	var at []time.Duration
	start := time.Now()
	// A cap: a step whose motion never ends must not film for ever.
	for time.Since(start) < 90*time.Second {
		if err := page.Eval(`!!document.querySelector(".mdlive-moving")`, &moving, 5*time.Second); err != nil {
			return nil, err
		}
		if !moving {
			break
		}
		t := time.Since(start)
		shot, err := page.Screenshot(80)
		if err != nil {
			return nil, err
		}
		out = append(out, Frame{JPEG: shot, Slide: slide, Notes: notes})
		at = append(at, t)
	}
	end := time.Since(start)
	for i := range out {
		next := end
		if i+1 < len(at) {
			next = at[i+1]
		}
		out[i].Hold = (next - at[i]).Seconds() / FilmSlow
	}
	return out, nil
}
