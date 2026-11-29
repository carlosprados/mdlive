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
	"github.com/carlosprados/mdlive/internal/doc"
	"github.com/carlosprados/mdlive/internal/quarto"
	"github.com/carlosprados/mdlive/internal/serve"
)

// render expands the blocks and renders the page. It returns the page and the
// directories of every file the blocks read, which serve watches.
func render(d *doc.Doc, b brand.Brand, mode quarto.Mode, work, afterBody string, warn func(string)) (string, []string, error) {
	lang, _ := d.Meta["lang"].(string)
	br := browser.New() // started only if a block needs it
	defer br.Close()
	r, err := blocks.Expand(d.Body, filepath.Dir(abs(d.Path)), lang, &b, br)
	if err != nil {
		return "", nil, err
	}
	var dirs []string
	for _, p := range r.Refs {
		dirs = append(dirs, filepath.Dir(p))
	}
	o := quarto.Options{Doc: d, Brand: b, Mode: mode, Work: work, AfterBody: afterBody}
	if r.Charts > 0 || r.Diagrams > 0 {
		page := *d
		page.Body = r.Body
		o.Doc = &page
	}
	if r.Charts > 0 {
		o.Libraries = assets.Vega
		cfg, err := blocks.Theme(b, lang)
		if err != nil {
			return "", nil, err
		}
		o.AfterBody = cfg + blocks.ChartScript + afterBody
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
	problems, err := check.Run(br, pageURL)
	if err != nil {
		return "", dirs, err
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
