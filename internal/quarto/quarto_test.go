package quarto

import (
	"strings"
	"testing"

	"github.com/carlosprados/mdlive/internal/doc"
	"github.com/carlosprados/mdlive/internal/theme"
)

// A free-text date printed "Invalid Date" and numbersections left the page
// unnumbered, both with exit 0.
func TestPageMeta(t *testing.T) {
	for _, c := range []struct {
		meta    map[string]any
		want    []string
		mustNot []string
	}{
		{map[string]any{"date": "29 de noviembre de 2026 (rev. 3)"}, []string{"mdlive-date: 29 de noviembre", "- quarto\n", "- date.lua"}, []string{"\ndate:"}},
		{map[string]any{"date": "2026-11-29"}, []string{"date: \"2026-11-29\""}, []string{"mdlive-date", "date.lua"}},
		{map[string]any{"date": "today"}, []string{"date: today"}, []string{"date.lua"}},
		{map[string]any{"numbersections": true}, []string{"number-sections: true"}, []string{"numbersections"}},
	} {
		q, err := page(Options{Doc: &doc.Doc{Path: "x.md", Meta: c.meta}})
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range c.want {
			if !strings.Contains(string(q), w) {
				t.Errorf("%v: missing %q in\n%s", c.meta, w, q)
			}
		}
		for _, w := range c.mustNot {
			if strings.Contains(string(q), w) {
				t.Errorf("%v: unexpected %q in\n%s", c.meta, w, q)
			}
		}
	}
}

// The brand's word colour must read at 4.5:1 on each theme's ground: Amplía's
// orange does on dark and not on white, where the accent takes its place.
func TestAccents(t *testing.T) {
	light, dark, err := theme.Derive(theme.Brand{Primary: "#F68E1B", Text: "#5D6266", Rule: "#C8CCCE", Link: "#1565C0", Accent: "#B35A00"})
	if err != nil {
		t.Fatal(err)
	}
	css := accents(light, dark)
	if !strings.Contains(css, "body.quarto-dark { --mdlive-brand: #F68E1B;") {
		t.Errorf("dark should take the primary, which reads there:\n%s", css)
	}
	if !strings.Contains(css, "body.quarto-light { --mdlive-brand: #B35A00;") {
		t.Errorf("light should take the accent, the primary is 2.2:1 on white:\n%s", css)
	}
}
