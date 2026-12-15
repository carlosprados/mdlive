package blocks

import (
	"fmt"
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

// SceneSlidePx and SceneSlideH are the most a scene takes of a talk's
// 1280 × 720 slide (see scene.js): it is read there, not in the column.
const SceneSlidePx, SceneSlideH = 1120.0, 400.0

// MinLabelPx is the smallest a label may reach on screen once shrunk.
const MinLabelPx = 11.0

var (
	// d2GroundRe is the diagram's ground: the first rect of its svg.
	d2GroundRe = regexp.MustCompile(`(<svg class="d2-[0-9]+ d2-svg"[^>]*>\s*<rect [^>]*class=" fill-N7")`)
	svgSizeRe  = regexp.MustCompile(`<svg class="d2-[0-9]+(?:-dark)? d2-svg" width="([0-9.]+)" height="([0-9.]+)"`)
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
	fill := func(c string, f float64) string { return fillUnder(text, c, ground, f) }
	return map[string]string{
		"N1": text, "N2": text, "N3": text,
		"N4": p.Rule, "N5": fill(p.Rule, 0.5), "N6": fill(p.Rule, 0.25), "N7": ground,
		"B1": text, "B2": line, "B3": line,
		"B4": fill(p.Primary, 0.35), "B5": fill(p.Primary, 0.18), "B6": fill(p.Primary, 0.09),
		"AA2": line, "AA4": fill(p.Primary, 0.35), "AA5": fill(p.Primary, 0.18),
		"AB4": fill(link, 0.35), "AB5": fill(link, 0.18),
	}
}

// theme0 is d2's theme 0, the one every diagram is drawn in, token by
// token. The brand's shades go in after the render, rather than through
// vars.d2-config: in d2 0.7.1 a source with a ** glob does not compile next
// to any d2-config ("style" needs a value), and every diagram of a site
// that sizes its labels with **.style.font-size broke.
var theme0 = [][2]string{
	{"N1", "#0A0F25"}, {"N2", "#676C7E"}, {"N3", "#9499AB"}, {"N4", "#CFD2DD"}, {"N5", "#DEE1EB"}, {"N6", "#EEF1F8"}, {"N7", "#FFFFFF"},
	{"B1", "#0D32B2"}, {"B2", "#0D32B2"}, {"B3", "#E3E9FD"}, {"B4", "#E3E9FD"}, {"B5", "#EDF0FD"}, {"B6", "#F7F8FE"},
	{"AA2", "#4A6FF3"}, {"AA4", "#EDF0FD"}, {"AA5", "#F7F8FE"}, {"AB4", "#EDF0FD"}, {"AB5", "#F7F8FE"},
}

// mdLine are the Markdown labels' variables d2 draws in B2 where theme 0
// cannot tell it from B1 by colour.
var mdLine = map[string]bool{"border-muted": true, "accent-fg": true, "accent-emphasis": true}

var (
	// One pass, a token's rule or a bare colour: a shade already put in
	// place is never read again as a colour of theme 0.
	colourRe    = regexp.MustCompile(`(\.(?:fill|stroke|background-color|color)-([A-Z0-9]+)\{(?:fill|stroke|background-color|color):)(#[0-9A-Fa-f]{6})|(--color-([a-z-]+):)(#[0-9A-Fa-f]{6})|#[0-9A-Fa-f]{6}\b`)
	styleElemRe = regexp.MustCompile(`(?s)<style[^>]*>.*?</style>`)
	d2IDRe      = regexp.MustCompile(`<svg[^>]*class="(d2-[0-9]+) d2-svg"`)
)

// recolour puts shades in place of theme 0 in a d2 SVG. Every shape, label
// and arrow carries its token's class (fill-B4), and a class rule outranks
// the colour attribute beside it, so the rules are rewritten by token,
// exactly. What is left in the stylesheets (Markdown labels' variables) is
// matched by colour; an author's own fill, inline on its element, is not
// touched.
func recolour(svg string, shades map[string]string) string {
	byHex := map[string]string{}
	for _, t := range theme0 {
		if _, seen := byHex[t[1]]; !seen {
			byHex[t[1]] = shades[t[0]]
		}
	}
	return styleElemRe.ReplaceAllStringFunc(svg, func(css string) string {
		return colourRe.ReplaceAllStringFunc(css, func(x string) string {
			m := colourRe.FindStringSubmatch(x)
			if m[1] != "" {
				if c, ok := shades[m[2]]; ok {
					return m[1] + c
				}
				return x
			}
			prefix, hex := "", x
			if m[4] != "" {
				if mdLine[m[5]] {
					return m[4] + shades["B2"]
				}
				prefix, hex = m[4], m[6]
			}
			if c, ok := byHex[strings.ToUpper(hex)]; ok {
				return prefix + c
			}
			return x
		})
	})
}

// diagram renders src twice and returns the figure.
func (r *Result) diagram(src []byte, dir string, b block) (string, error) {
	svgs, err := r.d2SVGs(src, dir, b, nil)
	if err != nil {
		return "", err
	}
	return figure("d2", b, svgs), nil
}

// d2SVGs renders src once per theme, the board target names (the root when
// target is nil, d2's default) sized, branded and legible.
func (r *Result) d2SVGs(src []byte, dir string, b block, target *string) ([2]string, error) {
	var none [2]string
	if r.Brand == nil {
		return none, fmt.Errorf("%s: no brand to draw it with", b)
	}
	light, dark, err := theme.Derive(r.Brand.Colours())
	if err != nil {
		return none, err
	}
	if run.Look("d2") == "" {
		return none, fmt.Errorf("%s: d2 is not installed: https://d2lang.com/tour/install", b)
	}
	var svgs [2]string
	for i, p := range []theme.Palette{light, dark} {
		args := []string{"--theme", "0", "--dark-theme", "0", "--pad", "20"}
		if target != nil {
			args = append(args, "--target", *target)
		}
		out, err := run.Pipe(dir, src, "d2", append(args, "-", "-")...)
		if err != nil {
			return none, fmt.Errorf("%s: %w", b, err)
		}
		svg := string(out)
		if j := strings.Index(svg, "<svg"); j > 0 {
			svg = svg[j:] // the XML declaration is not allowed inside HTML
		}
		if !authorThemeRe.MatchString(string(src)) {
			svg = recolour(svg, d2Shades(p, linkOf(r.Brand, p)))
			// Its ground is the page's: drawn, it only hid what the page
			// paints beneath (a site theme's grid) in a box.
			svg = d2GroundRe.ReplaceAllString(svg, `$1 fill-opacity="0"`)
		}
		// d2 names an SVG's classes after its source, the same for both
		// renders, and an inline SVG's stylesheet reaches the whole page:
		// the dark render's rules would paint the light one.
		if m := d2IDRe.FindStringSubmatch(svg); m != nil && i == 1 {
			svg = regexp.MustCompile(`\b`+m[1]+`\b`).ReplaceAllString(svg, m[1]+"-dark")
		}
		// The outer svg has a viewBox and no size, so it took the whole
		// column and blew a small diagram up: give it d2's own size, and
		// let max-width shrink it where it is wider than the column.
		if m := svgSizeRe.FindStringSubmatch(svg); m != nil {
			svg = strings.Replace(svg, "<svg ", fmt.Sprintf(`<svg width="%s" height="%s" `, m[1], m[2]), 1)
		}
		svgs[i] = svg
	}
	if err := legible(svgs[0], string(src), b, r.deck && b.kind == "scene"); err != nil {
		return none, err
	}
	return svgs, nil
}

// diagramStyle is the CSS that shows the diagram of the page's theme, given once
// before the first diagram: in the head it would have to be known before the
// body is read, and after the body both would show while the page loads.
func (r *Result) diagramStyle() string {
	if r.styled {
		return ""
	}
	r.styled = true
	return "\n```{=html}\n<style>\n" +
		".mdlive-diagram { margin: 1.5rem 0; }\n" +
		".mdlive-diagram svg { max-width: 100%; height: auto; display: block; margin: 0 auto; }\n" +
		".mdlive-diagram .mdlive-dark, body.quarto-dark .mdlive-diagram .mdlive-light { display: none; }\n" +
		"body.quarto-dark .mdlive-diagram .mdlive-dark { display: block; }\n" +
		".mdlive-diagram figcaption { margin-top: .5rem; font-size: .9em; text-align: center; }\n" +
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
func legible(svg, src string, b block, slide bool) error {
	m := svgSizeRe.FindStringSubmatch(svg)
	if m == nil {
		return fmt.Errorf("%s: d2's SVG has no size mdlive can read (d2 changed its output?)", b)
	}
	w, _ := strconv.ParseFloat(m[1], 64)
	h, _ := strconv.ParseFloat(m[2], 64)
	shrink, where := math.Min(1, ColumnPx/w), fmt.Sprintf("the %d px column", ColumnPx)
	if slide && h > 0 {
		// A talk's scene is read on the slide, grown to its width or to
		// its height, whichever it reaches first.
		shrink = math.Min(SceneSlidePx, w/h*SceneSlideH) / w
		where = fmt.Sprintf("the slide (%.0f px wide, %.0f px tall at most)", SceneSlidePx, SceneSlideH)
	}
	smallest := math.Inf(1)
	for _, f := range fontSizeRe.FindAllStringSubmatch(svg, -1) {
		if v, err := strconv.ParseFloat(f[1], 64); err == nil && v < smallest {
			smallest = v
		}
	}
	if math.IsInf(smallest, 1) {
		return nil // no text
	}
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
		return fmt.Errorf("%s is %.0f px wide: fitted to %s, its labels shrink to %.1f px, under %.0f px. Fixes:%s",
			b, w, where, px, MinLabelPx, s.String())
	}
	return nil
}
