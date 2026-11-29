package blocks

import (
	"encoding/json"
	"fmt"
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/carlosprados/mdlive/internal/assets"
	"github.com/carlosprados/mdlive/internal/browser"
	"github.com/carlosprados/mdlive/internal/fonts"
	"github.com/carlosprados/mdlive/internal/theme"
)

// Mermaid is drawn at build time in headless Chrome, once per theme: the
// page gets two SVGs and no 2.7 MB library, and a diagram that does not
// parse stops the build instead of printing Mermaid's error in the page.

// mermaidFontPx is the size Mermaid sets its labels at.
const mermaidFontPx = 16.0

var mermaidWidthRe = regexp.MustCompile(`max-width:\s*([0-9.]+)px`)

// mermaidPage opens, once per build, a tab holding Mermaid and the brand's
// body face: Mermaid measures each label to size its box, and measured in a
// fallback face the words overflow the boxes on the page.
func (r *Result) mermaidPage() (*browser.Page, error) {
	if r.mpage != nil {
		return r.mpage, nil
	}
	if r.Browser == nil {
		return nil, fmt.Errorf("no browser to draw Mermaid in")
	}
	lib, err := assets.Read(assets.Mermaid)
	if err != nil {
		return nil, err
	}
	css := ""
	if f := r.bodyFace(); f != "" {
		if css, err = fonts.CSS([]fonts.Face{{Family: f, Weights: []int{400, 600}}}); err != nil {
			return nil, err
		}
	}
	p, err := r.Browser.Open("<!doctype html><html><head><meta charset=\"utf-8\"><style>" + css +
		"</style></head><body><script>" + string(lib) + "</script></body></html>")
	if err != nil {
		return nil, err
	}
	r.mpage = p
	return p, nil
}

func (r *Result) bodyFace() string {
	if r.Brand == nil {
		return ""
	}
	return r.Brand.Body
}

// Close releases what the blocks opened.
func (r *Result) Close() {
	if r.mpage != nil {
		r.mpage.Close()
		r.mpage = nil
	}
}

// mermaidVars are Mermaid's base-theme variables for one palette. Fills are
// tints held to 4.5:1 under the text, as d2's are.
func mermaidVars(p theme.Palette, link, accent string, series []string) map[string]any {
	text, ground := p.Foreground, p.Background
	line := theme.Reach(p.Primary, ground, theme.Graphics)
	fill := func(c string, f float64) string { return fillUnder(text, c, ground, f) }
	primary := fill(p.Primary, 0.35)
	v := map[string]any{
		"darkMode":   ground != theme.LightGround,
		"background": ground, "fontSize": fmt.Sprintf("%.0fpx", mermaidFontPx),
		"primaryColor": primary, "primaryTextColor": text, "primaryBorderColor": line,
		"secondaryColor": fill(link, 0.25), "secondaryTextColor": text, "secondaryBorderColor": theme.Reach(link, ground, theme.Graphics),
		"tertiaryColor": fill(p.Rule, 0.3), "tertiaryTextColor": text, "tertiaryBorderColor": p.Rule,
		"mainBkg": primary, "nodeBorder": line, "nodeTextColor": text,
		"lineColor": text, "textColor": text, "titleColor": text,
		"clusterBkg": fill(p.Primary, 0.12), "clusterBorder": p.Rule,
		"edgeLabelBackground": ground,
		"noteBkgColor":        fill(accent, 0.2), "noteTextColor": text, "noteBorderColor": p.Rule,
		"actorBkg": primary, "actorBorder": line, "actorTextColor": text, "actorLineColor": p.Rule,
		"signalColor": text, "signalTextColor": text, "labelBoxBkgColor": primary,
		"labelBoxBorderColor": line, "labelTextColor": text, "loopTextColor": text,
		"pieTitleTextColor": text, "pieLegendTextColor": text,
		"pieStrokeColor": ground, "pieOuterStrokeColor": p.Rule,
		// Mermaid draws slices at 0.7 by default: lighter than their legend,
		// and the words on them unmeasurable.
		"pieOpacity": "1",
	}
	slices := theme.Series(series, ground)
	for i, c := range slices {
		v[fmt.Sprintf("pie%d", i+1)] = c
	}
	v["pieSectionTextColor"] = bestOn(slices, text, ground, "#111111", "#FFFFFF")
	return v
}

// bestOn is the candidate whose worst contrast against the grounds is the
// highest: the percentages sit on every slice, so the weakest one decides.
func bestOn(grounds []string, candidates ...string) string {
	best, bestMin := candidates[0], 0.0
	for _, c := range candidates {
		min := math.Inf(1)
		for _, g := range grounds {
			min = math.Min(min, theme.Contrast(c, g))
		}
		if min > bestMin {
			best, bestMin = c, min
		}
	}
	return best
}

// fillUnder is c mixed into ground, keeping at most f of it, and less where
// text on it would fall under 4.5:1.
func fillUnder(text, c, ground string, f float64) string {
	for f > 0.02 && theme.Contrast(text, theme.Mix(c, ground, f)) < theme.Text {
		f -= 0.02
	}
	return theme.Mix(c, ground, f)
}

// mermaid draws src in both themes and returns the figure.
func (r *Result) mermaid(src string, b block) (string, error) {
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
	p, err := r.mermaidPage()
	if err != nil {
		return "", fmt.Errorf("%s: %w", b, err)
	}
	series := r.Brand.Series
	if len(series) == 0 {
		series = []string{r.Brand.Primary, r.Brand.Link}
	}
	var svgs [2]string
	for i, pal := range []theme.Palette{light, dark} {
		cfg, _ := json.Marshal(map[string]any{
			"startOnLoad": false, "securityLevel": "strict", "theme": "base",
			"fontFamily":     fontStack(r.bodyFace()),
			"themeVariables": mermaidVars(pal, linkOf(r.Brand, pal), pal.Accent, series),
		})
		id := fmt.Sprintf("mdlive-mermaid-%d-%s", b.n, []string{"light", "dark"}[i])
		js, _ := json.Marshal(src)
		var out struct{ SVG, Err string }
		err := p.Eval(fmt.Sprintf(`(async () => {
			await document.fonts.ready;
			mermaid.initialize(%s);
			try { const r = await mermaid.render(%q, %s); return {svg: r.svg}; }
			catch (e) { return {err: String((e && e.message) || e)}; }
		})()`, cfg, id, js), &out, 30*time.Second)
		if err != nil {
			return "", fmt.Errorf("%s: Chrome: %w", b, err)
		}
		if out.Err != "" {
			return "", fmt.Errorf("%s does not parse:\n%s", b, indent(out.Err))
		}
		svgs[i] = out.SVG
	}
	if err := mermaidLegible(svgs[0], b); err != nil {
		return "", err
	}
	return figure("mermaid", b, svgs), nil
}

func fontStack(face string) string {
	if face == "" {
		return "sans-serif"
	}
	return fmt.Sprintf("%q, sans-serif", face)
}

func indent(s string) string {
	return "  " + strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n  ")
}

// mermaidLegible holds Mermaid's labels to MinLabelPx once the diagram is
// fitted to the column, as d2's are.
func mermaidLegible(svg string, b block) error {
	m := mermaidWidthRe.FindStringSubmatch(svg)
	if m == nil {
		return nil // no fixed width: it scales with the column
	}
	w, _ := strconv.ParseFloat(m[1], 64)
	if px := mermaidFontPx * math.Min(1, ColumnPx/w); px < MinLabelPx {
		return fmt.Errorf(`%s is %.0f px wide: fitted to the %d px column, its labels shrink to %.1f px, under %.0f px. Fixes:
   1. lay it out downwards: flowchart TD in place of LR
   2. shorten the labels, or move detail into the text around it
   3. split the diagram along a distinction that matters anyway`, b, w, ColumnPx, px, MinLabelPx)
	}
	return nil
}

// figure is a diagram's two renders, one shown per theme.
func figure(kind string, b block, svgs [2]string) string {
	var f strings.Builder
	f.WriteString("\n```{=html}\n")
	fmt.Fprintf(&f, "<figure class=\"mdlive-diagram mdlive-%s\" data-mdlive-block=\"%s\" data-mdlive-name=\"%s\">\n", kind, kind, html.EscapeString(b.String()))
	fmt.Fprintf(&f, "<div class=\"mdlive-light\">%s</div>\n<div class=\"mdlive-dark\">%s</div>\n", svgs[0], svgs[1])
	if b.caption != "" {
		fmt.Fprintf(&f, "<figcaption>%s</figcaption>\n", html.EscapeString(b.caption))
	}
	f.WriteString("</figure>\n```\n\n")
	return f.String()
}
