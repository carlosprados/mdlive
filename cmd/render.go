package cmd

import (
	"path/filepath"

	"github.com/carlosprados/mdlive/internal/assets"
	"github.com/carlosprados/mdlive/internal/blocks"
	"github.com/carlosprados/mdlive/internal/brand"
	"github.com/carlosprados/mdlive/internal/browser"
	"github.com/carlosprados/mdlive/internal/doc"
	"github.com/carlosprados/mdlive/internal/quarto"
)

// render expands the blocks and renders the page. It returns the page and the
// directories of every file the blocks read, which serve watches.
func render(d *doc.Doc, b brand.Brand, mode quarto.Mode, work, afterBody string) (string, []string, error) {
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
	return p, dirs, err
}
