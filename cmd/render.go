package cmd

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/carlosprados/mdlive/internal/assets"
	"github.com/carlosprados/mdlive/internal/blocks"
	"github.com/carlosprados/mdlive/internal/brand"
	"github.com/carlosprados/mdlive/internal/browser"
	"github.com/carlosprados/mdlive/internal/check"
	"github.com/carlosprados/mdlive/internal/data"
	"github.com/carlosprados/mdlive/internal/doc"
	"github.com/carlosprados/mdlive/internal/quarto"
	"github.com/carlosprados/mdlive/internal/serve"
)

// render expands the blocks and renders the page. It returns the page and the
// directories of every file the blocks read, which serve watches.
func render(d *doc.Doc, b brand.Brand, mode quarto.Mode, work, afterBody string, warn func(string)) (string, []string, error) {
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
	br := browser.New() // started only if a block needs it
	defer br.Close()
	r, err := blocks.Expand(page.Body, filepath.Dir(abs(d.Path)), lang, &b, br, store)
	if err != nil {
		return "", dirs, err
	}
	for _, p := range r.Refs {
		dirs = append(dirs, filepath.Dir(p))
	}
	page.Body = r.Body
	o := quarto.Options{Doc: page, Brand: b, Mode: mode, Work: work, AfterBody: afterBody,
		Libraries: []string{assets.Van}, Generator: Version}
	o.AfterBody = blocks.SchemeScript + blocks.TableScript(lang) + blocks.PresentScript(lang, d.Deck, d.Duration) + o.AfterBody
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
	p, err := quarto.Render(o)
	if err != nil {
		return "", dirs, err
	}
	if browser.Find() == "" {
		warn("the page was not checked in a browser: Chrome or Chromium is not installed (https://www.google.com/chrome/)")
		return p, dirs, nil
	}
	// A page to send is checked from disk, as its reader opens it. A served
	// page is not self-contained and its module scripts do not load from
	// disk, so it is checked over HTTP, as serve shows it.
	pageURL := "file://" + abs(p)
	if mode == quarto.Serve {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return "", dirs, err
		}
		srv := &http.Server{Handler: serve.Files(p, filepath.Dir(abs(d.Path)))}
		go srv.Serve(ln)
		defer srv.Close()
		pageURL = "http://" + ln.Addr().String() + "/"
	}
	problems, warnings, err := check.Run(br, pageURL)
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
	return p, dirs, nil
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
