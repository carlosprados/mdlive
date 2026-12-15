package cmd

import (
	"errors"
	"fmt"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/carlosprados/mdlive/internal/assets"
	"github.com/carlosprados/mdlive/internal/blocks"
	"github.com/carlosprados/mdlive/internal/brand"
	"github.com/carlosprados/mdlive/internal/browser"
	"github.com/carlosprados/mdlive/internal/check"
	"github.com/carlosprados/mdlive/internal/data"
	"github.com/carlosprados/mdlive/internal/doc"
	"github.com/carlosprados/mdlive/internal/forbid"
	"github.com/carlosprados/mdlive/internal/quarto"
	"github.com/carlosprados/mdlive/internal/serve"
	"github.com/carlosprados/mdlive/internal/site"
	"github.com/carlosprados/mdlive/internal/sitetheme"
	"github.com/carlosprados/mdlive/internal/theme"
)

// render expands the blocks and renders the page. It returns the page and the
// directories of every file the blocks read, which serve watches.
// renderOpt is what a build adds to a render: the words the page must not
// name, and, for a site, where its libraries go.
type renderOpt struct {
	Rules []forbid.Rule
	Site  *siteOut
	// Slides, when set, receives every screen of the page presented, once
	// it passed the check (build --slides-pdf).
	Slides *[][]byte
	// Frames, when set, receives the talk click by click (build --video).
	Frames *[]check.Frame
}

// siteOut is a page built for a site: its shared files are referenced at
// Base and handed back in Files, written only once the page passed.
type siteOut struct {
	Base  string
	Files map[string][]byte
}

func render(d *doc.Doc, b brand.Brand, mode quarto.Mode, work, afterBody string, opt renderOpt, warn func(string)) (string, []string, error) {
	lang, _ := d.Meta["lang"].(string)
	page, store, err := fillData(d, lang)
	var dirs []string
	if store != nil {
		// A data file looked for and not found is watched too: creating it
		// is exactly the change that should rebuild.
		for _, p := range store.Refs() {
			dirs = append(dirs, filepath.Dir(p))
		}
	}
	if err != nil {
		return "", dirs, err
	}
	var header, footer, css string
	if g.theme != "" {
		// Watched before it is read: the fix to a theme that stops is a
		// save in its folder.
		dirs = append(dirs, abs(expand(g.theme)))
		t, err := sitetheme.Load(expand(g.theme))
		if err != nil {
			return "", dirs, err
		}
		b = t.Apply(b)
		if err := t.Check(b); err != nil {
			return "", dirs, err
		}
		if header, footer, css, err = t.Parts(page.Meta); err != nil {
			return "", dirs, err
		}
	}
	br := browser.New() // started only if a block needs it
	defer br.Close()
	r, err := blocks.Expand(page.Body, filepath.Dir(abs(d.Path)), lang, &b, br, store, d.Deck)
	if err != nil {
		return "", dirs, err
	}
	for _, p := range r.Refs {
		dirs = append(dirs, filepath.Dir(p))
	}
	read := r.Refs
	if store != nil {
		read = append(store.Refs(), read...)
	}
	if err := guardSources(d, opt.Rules, read); err != nil {
		return "", dirs, err
	}
	page.Body = r.Body
	o := quarto.Options{Doc: page, Brand: b, Mode: mode, Work: work, AfterBody: afterBody,
		Libraries: []string{assets.Van}, Generator: Version}
	o.AfterBody = blocks.SchemeScript + blocks.TableScript(lang) + blocks.PresentScript(lang, d.Deck, d.Duration, pause(b)) + o.AfterBody
	if r.Steppers > 0 {
		o.AfterBody = blocks.SceneScript(lang) + o.AfterBody
	}
	if r.Plots > 0 {
		o.Libraries = append(o.Libraries, assets.Plotly)
		cfg, err := blocks.PlotlyTheme(b, lang)
		if err != nil {
			return "", nil, err
		}
		o.AfterBody = cfg + blocks.PlotlyScript + o.AfterBody
	}
	if r.Charts > 0 {
		o.Libraries = append(o.Libraries, assets.Vega...)
		cfg, err := blocks.Theme(b, lang)
		if err != nil {
			return "", nil, err
		}
		o.AfterBody = cfg + blocks.ChartScript + o.AfterBody
	}
	// The theme's footer below the page, its CSS after all of mdlive's.
	o.BeforeBody, o.AfterBody = header, footer+o.AfterBody+css
	p, err := quarto.Render(o)
	if err != nil {
		return "", dirs, err
	}
	if browser.Find() == "" {
		if opt.Slides != nil || opt.Frames != nil {
			return "", dirs, errors.New("--slides-pdf and --video draw the slides in headless Chrome, which is not installed: https://www.google.com/chrome/ (or chromium)")
		}
		warn("the page was not checked in a browser: Chrome or Chromium is not installed (https://www.google.com/chrome/)")
		return p, dirs, nil
	}
	// A page to send is checked from disk, as its reader opens it. A served
	// page is not self-contained and its module scripts do not load from
	// disk, so it is checked over HTTP, as serve shows it.
	pageURL := "file://" + abs(p)
	if opt.Site != nil {
		// Split before the check: the page is checked as the site serves
		// it, its libraries fetched from Base.
		raw, err := os.ReadFile(p)
		if err != nil {
			return "", dirs, err
		}
		cut, files, err := site.Split(raw, opt.Site.Base)
		if err != nil {
			return "", dirs, err
		}
		if err := os.WriteFile(p, cut, 0o644); err != nil {
			return "", dirs, err
		}
		opt.Site.Files = files
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return "", dirs, err
		}
		srv := &http.Server{Handler: siteHandler(cut, opt.Site)}
		go srv.Serve(ln)
		defer srv.Close()
		pageURL = "http://" + ln.Addr().String() + "/"
	} else if mode == quarto.Serve {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return "", dirs, err
		}
		srv := &http.Server{Handler: serve.Files(p, filepath.Dir(abs(d.Path)))}
		go srv.Serve(ln)
		defer srv.Close()
		pageURL = "http://" + ln.Addr().String() + "/"
	}
	problems, warnings, err := check.Run(br, pageURL, func(text string) []string {
		var out []string
		for _, h := range forbid.Text(opt.Rules, text, "the page") {
			out = append(out, h.String()+". Fix: the source writes it another way (an entity, a link), or it comes from the brand, a diagram or an include: take it out there")
		}
		return out
	})
	if err != nil {
		return "", dirs, err
	}
	for _, w := range warnings {
		warn(w)
	}
	if len(problems) > 0 {
		var s strings.Builder
		fmt.Fprintf(&s, "the page would reach its reader broken; %d problem(s) found in the browser:", len(problems))
		for i, pr := range problems {
			fmt.Fprintf(&s, "\n  %d. %s", i+1, pr)
		}
		return "", dirs, errors.New(s.String())
	}
	if opt.Slides != nil {
		shots, err := check.Slides(br, pageURL)
		if err != nil {
			return "", dirs, err
		}
		*opt.Slides = shots
	}
	if opt.Frames != nil {
		frames, err := check.Frames(br, pageURL)
		if err != nil {
			return "", dirs, err
		}
		*opt.Frames = frames
	}
	return p, dirs, nil
}

// guardSources stops a source, or a file it reads, that names what the
// page must not: before Quarto runs, and with the line to fix.
func guardSources(d *doc.Doc, rules []forbid.Rule, files []string) error {
	if len(rules) == 0 {
		return nil
	}
	hits := forbid.Lines(rules, string(d.Body), d.Path, d.BodyLine)
	hits = append(hits, forbid.Meta(rules, d.Meta, d.Path)...)
	seen := map[string]bool{}
	for _, f := range files {
		if seen[f] {
			continue
		}
		seen[f] = true
		raw, err := os.ReadFile(f)
		if err != nil || !utf8.Valid(raw) {
			continue // a picture, or a file a block reported missing already
		}
		hits = append(hits, forbid.Lines(rules, string(raw), f, 1)...)
	}
	if len(hits) == 0 {
		return nil
	}
	var s strings.Builder
	fmt.Fprintf(&s, "the page would name what it must not; %d place(s):", len(hits))
	for i, h := range hits {
		fmt.Fprintf(&s, "\n  %d. %s", i+1, h)
	}
	s.WriteString("\nFix: take each out of the source or its data (a lab's data reproduced for a demo is renamed, not shown)")
	return errors.New(s.String())
}

// siteHandler serves a split page as its site will: the page at /, its
// files under Base.
func siteHandler(page []byte, s *siteOut) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/favicon.ico" { // asked by the browser, the site's to serve
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		name, ok := strings.CutPrefix(r.URL.Path, s.Base)
		raw, found := s.Files[name]
		if !ok || !found {
			http.NotFound(w, r)
			return
		}
		if t := mime.TypeByExtension(path.Ext(name)); t != "" {
			w.Header().Set("Content-Type", t)
		}
		w.Write(raw)
	})
}

// fillData builds the ```table blocks and prints the {{data…}} values, in the
// body and the front matter, from the source's data roots: mdbrand's syntax,
// so one source makes both the PDF and the page. Without it the page printed
// the placeholders as written and exited 0.
func fillData(d *doc.Doc, lang string) (*doc.Doc, *data.Store, error) {
	store, err := data.Open(abs(d.Path), d.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", d.Path, err)
	}
	store.Lang = lang
	body, err := store.Tables(string(d.Body), lang)
	if err != nil {
		return nil, store, fmt.Errorf("%s: %w", d.Path, err)
	}
	if body, err = store.Fill(body); err != nil {
		return nil, store, fmt.Errorf("%s: %w", d.Path, err)
	}
	meta, err := fillMeta(store, d.Meta)
	if err != nil {
		return nil, store, fmt.Errorf("%s: front matter: %w", d.Path, err)
	}
	page := *d
	page.Body = []byte(body)
	page.Meta = meta.(map[string]any)
	return &page, store, nil
}

// fillMeta copies v with every string's placeholders filled, as written: the
// front matter is YAML, not Markdown.
func fillMeta(s *data.Store, v any) (any, error) {
	switch t := v.(type) {
	case string:
		return s.FillRaw(t)
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, c := range t {
			f, err := fillMeta(s, c)
			if err != nil {
				return nil, err
			}
			out[k] = f
		}
		return out, nil
	case []any:
		out := make([]any, len(t))
		for i, c := range t {
			f, err := fillMeta(s, c)
			if err != nil {
				return nil, err
			}
			out[i] = f
		}
		return out, nil
	}
	return v, nil
}

// pause is the slides' pause screen in the brand's colours.
func pause(b brand.Brand) blocks.Pause {
	bg, pal := theme.Neon(b.Colours())
	return blocks.Pause{BG: bg, Pal: pal}
}
