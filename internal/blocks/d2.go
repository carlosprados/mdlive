package blocks

import (
	"fmt"
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/carlosprados/mdlive/internal/brand"
	"github.com/carlosprados/mdlive/internal/run"
	"github.com/carlosprados/mdlive/internal/theme"
)

// D2 is rendered at build time, once per theme, and the page shows the one
// that matches: a diagram drawn for white stays white in a dark page, and
// d2's own prefers-color-scheme block follows the operating system, not the
// page's switch.

// ColumnPx is the width of the page's text column in CSS px: a diagram wider
// than this is shrunk to it, and its labels with it.
const ColumnPx = 800

// MinLabelPx is the smallest a label may reach on screen once shrunk.
const MinLabelPx = 11.0

var (
	svgSizeRe  = regexp.MustCompile(`<svg class="d2-[0-9]+ d2-svg" width="([0-9.]+)" height="([0-9.]+)"`)
	fontSizeRe = regexp.MustCompile(`font-size:([0-9.]+)px`)
	// The author who sets a theme takes the decision back.
	authorThemeRe = regexp.MustCompile(`theme-overrides|theme-id`)
	sidewaysRe    = regexp.MustCompile(`(?m)^direction:\s*(right|left)\s*$`)
)

// d2Shades recolours d2's theme 0 for one palette: shapes in the lightest
// tints of the primary towards the ground, text and strokes in the text
// colour, held to 4.5:1 on the deepest tint.
func d2Shades(p theme.Palette, link string) map[string]string {
	text, ground := p.Foreground, p.Background
	line := theme.Reach(p.Primary, ground, theme.Graphics)
	// fill is c mixed into the ground, keeping at most f of it, and less
	// where the text on it would fall under 4.5:1: a queue in mid grey with
	// light grey words was unreadable in the dark theme.
	fill := func(c string, f float64) string {
		for f > 0.02 && theme.Contrast(text, theme.Mix(c, ground, f)) < theme.Text {
			f -= 0.02
		}
		return theme.Mix(c, ground, f)
	}
	return map[string]string{
		"N1": text, "N2": text, "N3": text,
		"N4": p.Rule, "N5": fill(p.Rule, 0.5), "N6": fill(p.Rule, 0.25), "N7": ground,
		"B1": text, "B2": line, "B3": line,
		"B4": fill(p.Primary, 0.35), "B5": fill(p.Primary, 0.18), "B6": fill(p.Primary, 0.09),
		"AA2": line, "AA4": fill(p.Primary, 0.35), "AA5": fill(p.Primary, 0.18),
		"AB4": fill(link, 0.35), "AB5": fill(link, 0.18),
	}
}

func d2Vars(shades map[string]string) string {
	var s strings.Builder
	s.WriteString("\n# --- added by mdlive: the brand's colours ---\nvars: {\n  d2-config: {\n")
	// Both blocks the same: the SVG's dark-mode media query must not undo
	// the theme this render was made for.
	for _, block := range []string{"theme-overrides", "dark-theme-overrides"} {
		fmt.Fprintf(&s, "    %s: {\n", block)
		for _, k := range []string{"N1", "N2", "N3", "N4", "N5", "N6", "N7", "B1", "B2", "B3", "B4", "B5", "B6", "AA2", "AA4", "AA5", "AB4", "AB5"} {
			fmt.Fprintf(&s, "      %s: \"%s\"\n", k, shades[k])
		}
		s.WriteString("    }\n")
	}
	s.WriteString("  }\n}\n")
	return s.String()
}

// diagram renders src twice and returns the figure.
func (r *Result) diagram(src []byte, dir string, b block) (string, error) {
	if r.Brand == nil {
		return "", fmt.Errorf("%s: no brand to draw it with", b)
	}
	light, dark, err := theme.Derive(theme.Brand{
		Primary: r.Brand.Primary, Text: r.Brand.Text, Rule: r.Brand.Rule,
		Link: r.Brand.Link, Accent: r.Brand.Accent,
	})
	if err != nil {
		return "", err
	}
	if run.Look("d2") == "" {
		return "", fmt.Errorf("%s: d2 is not installed: https://d2lang.com/tour/install", b)
	}
	var svgs [2]string
	for i, p := range []theme.Palette{light, dark} {
		in := string(src)
		if !authorThemeRe.MatchString(in) {
			in += d2Vars(d2Shades(p, linkOf(r.Brand, p)))
		}
		out, err := run.Pipe(dir, []byte(in), "d2", "--theme", "0", "--dark-theme", "0", "--pad", "20", "-", "-")
		if err != nil {
			return "", fmt.Errorf("%s: %w", b, err)
		}
		svg := string(out)
		if j := strings.Index(svg, "<svg"); j > 0 {
			svg = svg[j:] // the XML declaration is not allowed inside HTML
		}
		// The outer svg has a viewBox and no size, so it took the whole
		// column and blew a small diagram up: give it d2's own size, and
		// let max-width shrink it where it is wider than the column.
		if m := svgSizeRe.FindStringSubmatch(svg); m != nil {
			svg = strings.Replace(svg, "<svg ", fmt.Sprintf(`<svg width="%s" height="%s" `, m[1], m[2]), 1)
		}
		svgs[i] = svg
	}
	if err := legible(svgs[0], string(src), b); err != nil {
		return "", err
	}
	var f strings.Builder
	f.WriteString("\n```{=html}\n")
	fmt.Fprintf(&f, "<figure class=\"mdlive-d2\" data-mdlive-block=\"d2\" data-mdlive-name=\"%s\">\n", html.EscapeString(b.String()))
	fmt.Fprintf(&f, "<div class=\"mdlive-d2-light\">%s</div>\n<div class=\"mdlive-d2-dark\">%s</div>\n", svgs[0], svgs[1])
	if b.caption != "" {
		fmt.Fprintf(&f, "<figcaption>%s</figcaption>\n", html.EscapeString(b.caption))
	}
	f.WriteString("</figure>\n```\n\n")
	return f.String(), nil
}

// d2Style is the CSS that shows the diagram of the page's theme, given once
// before the first diagram: in the head it would have to be known before the
// body is read, and after the body both would show while the page loads.
func (r *Result) d2Style() string {
	if r.styled {
		return ""
	}
	r.styled = true
	return "\n```{=html}\n<style>\n" +
		".mdlive-d2 { margin: 1.5rem 0; }\n" +
		".mdlive-d2 svg { max-width: 100%; height: auto; display: block; margin: 0 auto; }\n" +
		".mdlive-d2 .mdlive-d2-dark, body.quarto-dark .mdlive-d2 .mdlive-d2-light { display: none; }\n" +
		"body.quarto-dark .mdlive-d2 .mdlive-d2-dark { display: block; }\n" +
		".mdlive-d2 figcaption { margin-top: .5rem; font-size: .9em; opacity: .8; text-align: center; }\n" +
		"</style>\n```\n"
}

func linkOf(b *brand.Brand, p theme.Palette) string {
	if b.Link != "" {
		return p.Link
	}
	return p.Primary
}

// legible measures the smallest label once the diagram is fitted to the
// column, and stops below MinLabelPx naming the fixes in order.
func legible(svg, src string, b block) error {
	m := svgSizeRe.FindStringSubmatch(svg)
	if m == nil {
		return fmt.Errorf("%s: d2's SVG has no size mdlive can read (d2 changed its output?)", b)
	}
	w, _ := strconv.ParseFloat(m[1], 64)
	smallest := math.Inf(1)
	for _, f := range fontSizeRe.FindAllStringSubmatch(svg, -1) {
		if v, err := strconv.ParseFloat(f[1], 64); err == nil && v < smallest {
			smallest = v
		}
	}
	if math.IsInf(smallest, 1) {
		return nil // no text
	}
	shrink := math.Min(1, ColumnPx/w)
	if px := smallest * shrink; px < MinLabelPx {
		var fixes []string
		if sidewaysRe.MatchString(src) {
			fixes = append(fixes, "lay it out downwards: direction: down at the root, in place of the direction it has — a row runs out of width first")
		}
		fixes = append(fixes,
			"try the other layout engine: vars: { d2-config: { layout-engine: elk } }",
			"drop the labels on the edges you can, or shorten the shapes' labels",
			"split the diagram along a distinction that matters anyway")
		var s strings.Builder
		for i, fx := range fixes {
			fmt.Fprintf(&s, "\n   %d. %s", i+1, fx)
		}
		return fmt.Errorf("%s is %.0f px wide: fitted to the %d px column, its labels shrink to %.1f px, under %.0f px. Fixes:%s",
			b, w, ColumnPx, px, MinLabelPx, s.String())
	}
	return nil
}
