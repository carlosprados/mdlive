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
		{map[string]any{"date": "29 de noviembre de 2026 (rev. 3)"}, []string{"mdlive-date: 29 de noviembre", "- quarto\n", "- mdlive.lua"}, []string{"\ndate:"}},
		{map[string]any{"date": "2026-11-29"}, []string{"date: \"2026-11-29\""}, []string{"mdlive-date"}},
		{map[string]any{"date": "today"}, []string{"date: today", "- mdlive.lua"}, []string{"mdlive-date"}},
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

// A logo drawn for paper keeps its colours where they read on the dark
// ground, and only the ones that do not are lightened: Amplía's orange and
// grey pass, a near-black wordmark would vanish.
func TestDarkSVG(t *testing.T) {
	out := darkSVG(`<path style="fill:#f68e1b"/><path fill="#a3a5a4"/><text fill="#222"/>`, theme.DarkGround)
	if !strings.Contains(out, "#F68E1B") || !strings.Contains(out, "#A3A5A4") {
		t.Errorf("colours that read on dark were changed: %s", out)
	}
	if strings.Contains(out, "#222") || strings.Contains(out, "#222222") {
		t.Errorf("a near-black stayed on the dark ground: %s", out)
	}
	for _, c := range hexRe.FindAllString(out, -1) {
		if r := theme.Contrast(c, theme.DarkGround); r < theme.Graphics-0.01 {
			t.Errorf("%s is %.2f:1 on the dark ground", c, r)
		}
	}
}

// A heading with a background, marked role="img" by pandoc, was read as a
// picture with no name, and carried the section's picture a second time; a
// real picture keeps its role.
func TestBackgroundRoles(t *testing.T) {
	in := `<section role="img" id="t" data-background-image="a.jpg"><h2 role="img" data-background-image="a.jpg" class="x">T</h2><img role="img" src="l.svg"><div role="img" class="d">`
	want := `<section id="t" data-background-image="a.jpg"><h2 class="x">T</h2><img role="img" src="l.svg"><div role="img" class="d">`
	if got := backgroundRoles(in); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
