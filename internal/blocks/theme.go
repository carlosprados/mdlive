package blocks

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/carlosprados/mdlive/internal/brand"
	"github.com/carlosprados/mdlive/internal/theme"
)

// Theme is the Vega config of each theme, as the script element charts.js
// reads. vega-embed hands it to Vega-Lite as the default config, under the
// spec's own: the brand fills only what the author left unset, at any depth
// (mdbrand's invariant 21), and the spec itself is never rewritten.
func Theme(b brand.Brand, lang string) (string, error) {
	light, dark, err := theme.Derive(theme.Brand{
		Primary: b.Primary, Text: b.Text, Rule: b.Rule, Link: b.Link, Accent: b.Accent,
	})
	if err != nil {
		return "", err
	}
	series := b.Series
	if len(series) == 0 {
		// Not mdbrand's order: its text and rule are greys, and its accent is
		// often the primary darkened — series a reader cannot tell apart.
		series = []string{b.Primary, b.Link}
	}
	loc := localeConfig(lang)
	js, err := json.Marshal(map[string]any{
		"light": merge(vegaConfig(light, series, b.Body), loc),
		"dark":  merge(vegaConfig(dark, series, b.Body), loc),
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("<script type=\"application/json\" id=\"mdlive-vega-config\">%s</script>\n",
		strings.ReplaceAll(string(js), "</", `<\/`)), nil
}

func vegaConfig(p theme.Palette, series []string, font string) map[string]any {
	line := theme.Reach(p.Primary, p.Background, theme.Graphics)
	grid := theme.Mix(p.Rule, p.Background, 0.5)
	text := p.Foreground
	// Labels in the 11–16 px band: Vega's own 10 px axis labels are under it.
	labels := map[string]any{"labelColor": text, "titleColor": text, "labelFontSize": 12, "titleFontSize": 13}
	c := map[string]any{
		// The page's ground shows through: a chart in its own white box is
		// what a dark page must not have.
		"background": nil,
		"mark":       map[string]any{"color": p.Primary},
		// A line answers only where it has points: transparent ones give
		// every value a target without changing how the line looks.
		"line":  map[string]any{"color": line, "point": "transparent"},
		"area":  map[string]any{"color": p.Primary, "point": "transparent"},
		"point": map[string]any{"color": line},
		"rule":  map[string]any{"color": line},
		"trail": map[string]any{"color": line},
		"tick":  map[string]any{"color": line},
		"text":  map[string]any{"color": text},
		"range": map[string]any{"category": theme.Series(series, p.Background)},
		"axis": merge(labels, map[string]any{
			"domainColor": p.Rule, "tickColor": p.Rule, "gridColor": grid,
		}),
		"legend": labels,
		"header": labels,
		"title":  map[string]any{"color": text, "subtitleColor": text, "fontSize": 16},
		"view":   map[string]any{"stroke": grid},
	}
	// Every mark answers the pointer with what its encoding shows; a chart
	// whose author wrote no tooltip used to answer nothing. Set per mark
	// type, not on "mark": a selection's brush is a rect that inherits
	// "mark", and showed "true" over whatever was selected. rect is left
	// out for that reason; a heatmap names its own tooltip.
	for _, m := range []string{"bar", "line", "area", "point", "circle", "square", "arc", "tick", "trail", "geoshape"} {
		mc, _ := c[m].(map[string]any)
		if mc == nil {
			mc = map[string]any{}
			c[m] = mc
		}
		mc["tooltip"] = true
	}
	if font != "" {
		c["font"] = font
	}
	return c
}

func merge(a, b map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}
