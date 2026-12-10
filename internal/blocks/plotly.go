package blocks

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/carlosprados/mdlive/internal/brand"
	"github.com/carlosprados/mdlive/internal/data"
	"github.com/carlosprados/mdlive/internal/near"
	"github.com/carlosprados/mdlive/internal/theme"
)

// PlotlyScript draws every 3D block once the page has loaded, and again on a
// theme switch.
//
//go:embed plotly.js
var PlotlyScript string

// plotTypes are the traces the vendored gl3d bundle draws in 3D. A 2D chart
// is a vegalite block: it gets the brand, the locale and the marks check, and
// the PDF draws it too.
var plotTypes = map[string][]string{
	"scatter3d":  {"x", "y", "z"},
	"surface":    {"z"},
	"mesh3d":     {"x", "y", "z"},
	"cone":       {"x", "y", "z", "u", "v", "w"},
	"streamtube": {"x", "y", "z", "u", "v", "w"},
	"isosurface": {"x", "y", "z", "value"},
	"volume":     {"x", "y", "z", "value"},
}

// columnKeys are a trace's array attributes: with source, a string in one of
// them names a column of the data.
var columnKeys = []string{"x", "y", "z", "u", "v", "w", "value", "intensity", "i", "j", "k",
	"text", "hovertext", "customdata", "ids", "marker.color", "marker.size", "line.color"}

// numericKeys must hold numbers: Plotly skips what it cannot read as one and
// draws the rest, or nothing, with no error.
var numericKeys = map[string]bool{"z": true, "u": true, "v": true, "w": true, "value": true,
	"intensity": true, "i": true, "j": true, "k": true}

// plot parses a Plotly figure, fills its traces from the data files, checks
// that each would draw something, and returns the figure.
func (r *Result) plot(raw []byte, isYAML bool, b block) (string, error) {
	var spec map[string]any
	trimmed := bytes.TrimSpace(raw)
	if !isYAML && bytes.HasPrefix(trimmed, []byte("{")) {
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.UseNumber()
		if err := dec.Decode(&spec); err != nil {
			return "", fmt.Errorf("%s: not valid JSON: %w", b, err)
		}
	} else if err := yaml.Unmarshal(raw, &spec); err != nil {
		return "", fmt.Errorf("%s: not valid YAML: %w", b, err)
	}
	if spec == nil {
		return "", fmt.Errorf("%s: the figure is empty", b)
	}
	for k := range spec {
		if k != "data" && k != "layout" && k != "config" {
			return "", fmt.Errorf("%s: unknown key %q: a figure has data, layout and config", b, k)
		}
	}
	traces, ok := spec["data"].([]any)
	if !ok || len(traces) == 0 {
		return "", fmt.Errorf("%s has no data: list its traces under data:, each with a type such as scatter3d or surface", b)
	}
	for i, t := range traces {
		tr, ok := t.(map[string]any)
		if !ok {
			return "", fmt.Errorf("%s: trace %d is not a mapping", b, i+1)
		}
		if err := r.trace(tr, fmt.Sprintf("%s, trace %d", b, i+1)); err != nil {
			return "", err
		}
	}
	layout, _ := spec["layout"].(map[string]any)
	if layout == nil {
		layout = map[string]any{}
	}
	// The camera the reader turned to survives a theme switch: Plotly.react
	// keeps what the user changed while uirevision stays the same.
	if _, ok := layout["uirevision"]; !ok {
		layout["uirevision"] = "mdlive"
	}
	// 480 px holds a whole scene in the column; the page's script draws the
	// camera back far enough for it to fit at the box's width. A height the
	// author did not set is ours, and a slide may take some back (fit): a
	// scene turns, and reads smaller than a chart's labels do.
	fit := ""
	if _, ok := layout["height"]; !ok {
		layout["height"] = 480
		fit = " data-mdlive-fit"
	}
	spec["layout"] = layout
	config, _ := spec["config"].(map[string]any)
	if v, ok := config["showSendToCloud"]; ok && v != false {
		return "", fmt.Errorf("%s: config.showSendToCloud puts a \"Share chart\" button on the plot that uploads its data to plotly's cloud. Fix: take the key out; a page does not send its data anywhere", b)
	}
	if v, ok := config["plotlyServerURL"]; ok && v != "" {
		return "", fmt.Errorf("%s: config.plotlyServerURL is where plotly uploads a figure. Fix: take the key out; a page does not send its data anywhere", b)
	}
	spec["config"] = merge(map[string]any{"displaylogo": false}, config)
	// plotly.js 4 shows "Share chart..." by default, and a click posts the
	// figure, data and all, to cloud.plotly.com: off, whatever the template.
	spec["config"].(map[string]any)["showSendToCloud"] = false
	spec["config"].(map[string]any)["plotlyServerURL"] = ""

	js, err := json.Marshal(spec)
	if err != nil {
		return "", fmt.Errorf("%s: %w", b, err)
	}
	js = bytes.ReplaceAll(js, []byte("</"), []byte(`<\/`))
	js = bytes.ReplaceAll(js, []byte("`"), []byte(`\u0060`))
	var f strings.Builder
	f.WriteString("\n```{=html}\n")
	fmt.Fprintf(&f, "<figure class=\"mdlive-plot\" data-mdlive-block=\"plotly\" data-mdlive-name=\"%s\"%s>\n", html.EscapeString(b.String()), fit)
	f.WriteString("<div class=\"mdlive-view\"></div>\n")
	if b.caption != "" {
		fmt.Fprintf(&f, "<figcaption>%s</figcaption>\n", html.EscapeString(b.caption))
	}
	fmt.Fprintf(&f, "<script type=\"application/json\">%s</script>\n</figure>\n```\n\n", js)
	return f.String(), nil
}

// trace fills one trace from its source and checks it would draw.
func (r *Result) trace(tr map[string]any, name string) error {
	typ, _ := tr["type"].(string)
	need, ok := plotTypes[typ]
	switch {
	case typ == "":
		return fmt.Errorf("%s has no type: say scatter3d, surface, mesh3d, cone, streamtube, isosurface or volume", name)
	case !ok:
		return fmt.Errorf("%s: type %q is not 3D. A 2D chart is a vegalite block, which the PDF draws too", name, typ)
	}
	if src, ok := tr["source"]; ok {
		s, _ := src.(string)
		if s == "" {
			return fmt.Errorf("%s: source must name a data file, as in source: flota", name)
		}
		if err := r.fillTrace(tr, s, typ, name); err != nil {
			return err
		}
		delete(tr, "source")
	} else {
		for _, k := range columnKeys {
			if s, ok := get(tr, k).(string); ok && k != "text" && k != "hovertext" && !strings.HasSuffix(k, ".color") {
				return fmt.Errorf("%s: %s: %q names a column, so the trace needs source: with the data's name", name, k, s)
			}
		}
	}
	if typ == "surface" {
		return checkSurface(tr, name)
	}
	n := -1
	for _, k := range need {
		list, ok := tr[k].([]any)
		if !ok || len(list) == 0 {
			return fmt.Errorf("%s has no %s: it would draw nothing", name, k)
		}
		if n >= 0 && len(list) != n {
			return fmt.Errorf("%s: %s has %d values and %s has %d: Plotly would drop the extra points in silence", name, k, len(list), need[0], n)
		}
		n = len(list)
		if err := checkColumn(list, k, numericKeys[k] || typ != "scatter3d", name); err != nil {
			return err
		}
	}
	return nil
}

// fillTrace replaces each column name in the trace with that column's values.
// A surface whose x, y and z are all columns gets its grid built from the rows.
func (r *Result) fillTrace(tr map[string]any, src, typ, name string) error {
	if r.data == nil {
		return fmt.Errorf("%s reads %q, which only the source's data files can supply", name, src)
	}
	recs, err := r.data.Records(src, r.lang)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if len(recs) == 0 {
		return fmt.Errorf("%s: data %q has no rows: it would draw nothing", name, src)
	}
	cols := map[string]bool{}
	for _, rec := range recs {
		for k := range rec {
			cols[k] = true
		}
	}
	known := sortedKeys(cols)
	field := func(k string) (string, bool, error) {
		f, ok := get(tr, k).(string)
		if !ok {
			return "", false, nil
		}
		if !cols[f] {
			if strings.HasSuffix(k, ".color") {
				return "", false, nil // a colour for every point, as Plotly reads it
			}
			msg := fmt.Sprintf("%s: %s: %q is not a field of %s.", name, k, f, src)
			if n := near.Closest(f, known); n != "" {
				msg = strings.TrimSuffix(msg, ".") + fmt.Sprintf(" — did you mean %q?", n)
			}
			return "", false, fmt.Errorf("%s Its fields: %s", msg, strings.Join(known, ", "))
		}
		return f, true, nil
	}
	if typ == "surface" {
		fx, okx, err := field("x")
		if err != nil {
			return err
		}
		fy, oky, err := field("y")
		if err != nil {
			return err
		}
		fz, okz, err := field("z")
		if err != nil {
			return err
		}
		if okz {
			if !okx || !oky {
				return fmt.Errorf("%s: a surface built from rows needs x, y and z as fields, one row per point of the grid", name)
			}
			xs, ys, z, err := grid(recs, fx, fy, fz, name)
			if err != nil {
				return err
			}
			tr["x"], tr["y"], tr["z"] = xs, ys, z
		}
	}
	for _, k := range columnKeys {
		f, ok, err := field(k)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		vals := make([]any, len(recs))
		for i, rec := range recs {
			vals[i] = blankNull(rec[f])
		}
		set(tr, k, vals)
	}
	return nil
}

// grid lays rows of (x, y, z) out as a surface's z[y][x], each axis sorted.
// A missing point would be a hole Plotly draws as a gap, with no error: it
// stops, and an empty z in the data says the hole is meant.
func grid(recs []map[string]any, fx, fy, fz, name string) ([]any, []any, []any, error) {
	xi, yi := map[string]int{}, map[string]int{}
	var xs, ys []any
	for _, rec := range recs {
		for _, p := range []struct {
			v   any
			idx map[string]int
			out *[]any
		}{{rec[fx], xi, &xs}, {rec[fy], yi, &ys}} {
			k := fmt.Sprint(p.v)
			if _, ok := p.idx[k]; !ok {
				p.idx[k] = 0
				*p.out = append(*p.out, p.v)
			}
		}
	}
	for _, axis := range [][]any{xs, ys} {
		sort.SliceStable(axis, func(i, j int) bool {
			a, aok := number(axis[i])
			b, bok := number(axis[j])
			if aok && bok {
				return a < b
			}
			return fmt.Sprint(axis[i]) < fmt.Sprint(axis[j])
		})
	}
	for i, v := range xs {
		xi[fmt.Sprint(v)] = i
	}
	for i, v := range ys {
		yi[fmt.Sprint(v)] = i
	}
	z := make([][]any, len(ys))
	seen := make([][]bool, len(ys))
	for i := range z {
		z[i] = make([]any, len(xs))
		seen[i] = make([]bool, len(xs))
	}
	for _, rec := range recs {
		x, y := xi[fmt.Sprint(rec[fx])], yi[fmt.Sprint(rec[fy])]
		if seen[y][x] {
			return nil, nil, nil, fmt.Errorf("%s: two rows for %s=%v, %s=%v: a surface has one %s per point", name, fx, rec[fx], fy, rec[fy], fz)
		}
		seen[y][x] = true
		z[y][x] = blankNull(rec[fz])
	}
	for y := range seen {
		for x := range seen[y] {
			if !seen[y][x] {
				return nil, nil, nil, fmt.Errorf("%s: no row for %s=%v, %s=%v, and the surface would have a hole there. Add the row, with %s empty if the hole is meant", name, fx, xs[x], fy, ys[y], fz)
			}
		}
	}
	rows := make([]any, len(z))
	for i, r := range z {
		rows[i] = r
	}
	return xs, ys, rows, nil
}

// checkSurface wants z as rows of numbers, all as long as each other.
func checkSurface(tr map[string]any, name string) error {
	rows, ok := tr["z"].([]any)
	if !ok || len(rows) == 0 {
		return fmt.Errorf("%s has no z: a surface is z as rows of numbers, or x, y and z fields with source:", name)
	}
	width := -1
	numbers := 0
	for i, row := range rows {
		cells, ok := row.([]any)
		if !ok {
			return fmt.Errorf("%s: z row %d is not a list: a surface's z is rows of numbers", name, i+1)
		}
		if width >= 0 && len(cells) != width {
			return fmt.Errorf("%s: z row %d has %d values and row 1 has %d", name, i+1, len(cells), width)
		}
		width = len(cells)
		for _, c := range cells {
			if c == nil {
				continue
			}
			if _, ok := number(c); !ok {
				return fmt.Errorf("%s: z row %d holds %v, not a number", name, i+1, c)
			}
			numbers++
		}
	}
	if numbers == 0 {
		return fmt.Errorf("%s: z has no numbers: it would draw nothing", name)
	}
	for _, k := range []string{"x", "y"} {
		want := width
		if k == "y" {
			want = len(rows)
		}
		if list, ok := tr[k].([]any); ok && len(list) != want {
			return fmt.Errorf("%s: %s has %d values and z is %d×%d (rows × columns): x runs along a row, y down the rows", name, k, len(list), len(rows), width)
		}
	}
	return nil
}

// checkColumn stops on text in a column that must be numbers, on a column
// mixing both, and on one with no value at all.
func checkColumn(list []any, k string, numeric bool, name string) error {
	nums, values := 0, 0
	var texts []string
	for _, v := range list {
		if v == nil {
			continue
		}
		values++
		if _, ok := number(v); ok {
			nums++
		} else if len(texts) < 3 {
			texts = append(texts, fmt.Sprintf("%q", fmt.Sprint(v)))
		}
	}
	switch {
	case values == 0:
		return fmt.Errorf("%s: %s has no values: it would draw nothing", name, k)
	case numeric && len(texts) > 0:
		return fmt.Errorf("%s: %s must be numbers and holds %s. A decimal comma reads as a number only where the page's language writes one", name, k, strings.Join(texts, ", "))
	case nums > 0 && len(texts) > 0:
		return fmt.Errorf("%s: %s mixes numbers and text (%s): Plotly would place the text on an axis of its own", name, k, strings.Join(texts, ", "))
	}
	return nil
}

func number(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case int:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	}
	return 0, false
}

// blankNull is a blank cell as null: Plotly leaves a gap for null, and draws
// "" as a category.
func blankNull(v any) any {
	if s, ok := v.(string); ok && strings.TrimSpace(s) == "" {
		return nil
	}
	return v
}

// get and set reach one level into a trace: "marker.color".
func get(tr map[string]any, k string) any {
	head, tail, nested := strings.Cut(k, ".")
	if !nested {
		return tr[k]
	}
	m, _ := tr[head].(map[string]any)
	return m[tail]
}

func set(tr map[string]any, k string, v any) {
	head, tail, nested := strings.Cut(k, ".")
	if !nested {
		tr[k] = v
		return
	}
	tr[head].(map[string]any)[tail] = v
}

// PlotlyTheme is each theme's Plotly template, as plotly.js reads it. A
// template fills only what the figure's own layout leaves unset; a figure
// with a template of its own keeps it.
func PlotlyTheme(b brand.Brand, lang string) (string, error) {
	light, dark, err := theme.Derive(b.Colours())
	if err != nil {
		return "", err
	}
	series := b.Series
	if len(series) == 0 {
		series = []string{b.Primary, b.Link}
	}
	thousands, decimal := data.Separators(lang)
	js, err := json.Marshal(map[string]any{
		"light":      plotlyTemplate(light, series, b.Body),
		"dark":       plotlyTemplate(dark, series, b.Body),
		"separators": decimal + thousands,
		"locale":     plotlyLocale(lang),
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("<script type=\"application/json\" id=\"mdlive-plotly-config\">%s</script>\n",
		strings.ReplaceAll(string(js), "</", `<\/`)), nil
}

func plotlyTemplate(p theme.Palette, series []string, font string) map[string]any {
	grid := theme.Mix(p.Rule, p.Background, 0.5)
	axis := map[string]any{
		"color": p.Foreground, "gridcolor": grid, "zerolinecolor": p.Rule, "linecolor": p.Rule,
		"showbackground": false, "tickfont": map[string]any{"size": 12}, "title": map[string]any{"font": map[string]any{"size": 13}},
	}
	f := map[string]any{"color": p.Foreground, "size": 13}
	if font != "" {
		f["family"] = font
	}
	return map[string]any{"layout": map[string]any{
		// The page's ground shows through, as in the Vega charts.
		"paper_bgcolor": "rgba(0,0,0,0)",
		"plot_bgcolor":  "rgba(0,0,0,0)",
		"font":          f,
		"colorway":      theme.Series(series, p.Background),
		"scene":         map[string]any{"xaxis": axis, "yaxis": axis, "zaxis": axis},
		"legend":        map[string]any{"font": map[string]any{"color": p.Foreground}},
		"hoverlabel":    map[string]any{"bgcolor": p.Background, "bordercolor": p.Rule, "font": map[string]any{"color": p.Foreground}},
		"margin":        map[string]any{"l": 0, "r": 0, "t": 24, "b": 0},
	}}
}
