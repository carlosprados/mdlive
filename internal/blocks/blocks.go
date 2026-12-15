// Package blocks turns the catalogue's blocks in a Markdown body into what
// the page draws. A block becomes a figure marked data-mdlive-block holding
// its spec as JSON, with every datum inlined: a page opened from disk never
// fetches, and a spec that would draw nothing stops the build here, where the
// error can still name the block.
//
// The syntax is mdbrand's, so one source builds both the PDF and the page:
// a fence ```vegalite (or vega-lite, vega, vl) with caption="…", or a link
// ![Caption](chart.vl.json). A ```plotly fence or a .plotly.json file is a 3D
// figure, which only the page draws.
package blocks

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/carlosprados/mdlive/internal/brand"
	"github.com/carlosprados/mdlive/internal/browser"
	"github.com/carlosprados/mdlive/internal/data"
)

// ChartScript draws every chart block once the page has loaded.
//
//go:embed charts.js
var ChartScript string

// Result is a body with its blocks expanded.
type Result struct {
	Body   []byte
	Charts int
	// Plots counts the 3D blocks, which Plotly draws.
	Plots int
	// Refs are the files the blocks read, absolute: serve watches them.
	Refs []string
	// Diagrams counts the d2 and Mermaid blocks.
	Diagrams int
	// Steppers counts the blocks a click steps through (scenes, terminals,
	// stepped charts), which scene.js drives.
	Steppers int
	// Brand draws the diagrams, which are coloured at build time.
	Brand *brand.Brand
	// Browser draws Mermaid; the caller owns it and closes it.
	Browser *browser.Browser
	mpage   *browser.Page
	lang    string
	styled  bool
	// data is the source's data files: a chart's "data": {"name": …}, a
	// card's value. own are the names a spec declares in "datasets".
	data      Data
	own       map[string]bool
	kpiStyled bool
	kpis      int
	deck      bool
}

// Data is the source's data files as the blocks read them: *data.Store.
type Data interface {
	Records(name, lang string) ([]map[string]any, error)
	Lookup(expr string) (data.Value, error)
}

var (
	fenceOpenRe = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})\\s*([^\\s`{]*)\\s*\\{?([^\\n]*?)\\}?\\s*$")
	chartLinkRe = regexp.MustCompile(`!\[([^\]]*)\]\((<[^>\n]+\.(?i:vl\.json|vl\.yaml|vl\.yml)>|[^)\s<]+\.(?i:vl\.json|vl\.yaml|vl\.yml))(?:\s+(?:"[^"]*"|'[^']*'))?\)(\{[^}]*\})?`)
	plotLinkRe  = regexp.MustCompile(`!\[([^\]]*)\]\((<[^>\n]+\.(?i:plotly\.json|plotly\.yaml|plotly\.yml)>|[^)\s<]+\.(?i:plotly\.json|plotly\.yaml|plotly\.yml))(?:\s+(?:"[^"]*"|'[^']*'))?\)(\{[^}]*\})?`)
	d2LinkRe    = regexp.MustCompile(`!\[([^\]]*)\]\((<[^>\n]+\.(?i:d2)>|[^)\s<]+\.(?i:d2))(?:\s+(?:"[^"]*"|'[^']*'))?\)(\{[^}]*\})?`)
	attrRe      = regexp.MustCompile(`(\w+)\s*=\s*"([^"]*)"|(\w+)\s*=\s*(\S+)`)
	headingRe   = regexp.MustCompile(`^ {0,3}#{1,6}\s+(.*?)\s*#*\s*$`)
	bgImageRe   = regexp.MustCompile(`\bbackground-image=(?:"([^"]*)"|'([^']*)'|([^\s}]+))`)
)

var chartFences = map[string]bool{"vegalite": true, "vega-lite": true, "vega": true, "vl": true}

// block names a block in an error, the way its author finds it.
type block struct {
	kind    string // "chart" when empty
	heading string
	caption string
	n       int
	file    string
	// label is {#fig:x} on the fence or after the link, in Quarto's form
	// (fig-x): the figure is then numbered and its caption printed under it
	// as "Figura 2: …" by Quarto, not by the block.
	label string
	// steps is steps=N on a chart: N clicks, each setting the spec's param
	// step to its number.
	steps int
}

// ownCaption is whether the block prints its caption itself.
func (b block) ownCaption() bool { return b.caption != "" && b.label == "" }

var labelAttrRe = regexp.MustCompile(`#(fig|tbl)[:-]([\w-]+)`)

// labelOf is the cross-reference label in a fence's or a link's attributes.
func labelOf(attrs string) string {
	if m := labelAttrRe.FindStringSubmatch(attrs); m != nil {
		return m[1] + "-" + m[2]
	}
	return ""
}

// labelled makes a labelled figure Quarto's: a div with the label and the
// caption as its last paragraph, which Quarto numbers ("Figura 2: …") and
// @fig:x points at. A figure with a label and no caption has nothing to
// number: Quarto prints the reference as ?@fig-x.
func labelled(fig string, b block) (string, error) {
	if b.label == "" {
		return fig, nil
	}
	if b.caption == "" {
		return "", fmt.Errorf("%s is labelled #%s and has no caption: a figure is numbered by its caption. Fix: add caption=\"…\" to the fence, or the words in ![…] of the link", b, strings.Replace(b.label, "-", ":", 1))
	}
	return "\n\n::: {#" + b.label + "}\n" + strings.TrimSpace(fig) + "\n\n" + b.caption + "\n:::\n\n", nil
}

func (b block) String() string {
	kind := b.kind
	if kind == "" {
		kind = "chart"
	}
	s := fmt.Sprintf("%s %d", kind, b.n)
	if b.caption != "" {
		s += fmt.Sprintf(" %q", b.caption)
	}
	if b.file != "" {
		s += " (" + b.file + ")"
	}
	if b.heading != "" {
		s += fmt.Sprintf(" under %q", b.heading)
	}
	return s
}

// backgroundName copies a slide's background-image, as written, into
// background-name: the page embeds the picture as a data: URI, and the check
// compares the name the author wrote in background-checked with this one.
func backgroundName(line string) string {
	m := bgImageRe.FindStringSubmatch(line)
	end := strings.LastIndex(line, "}")
	if m == nil || end < 0 {
		return line
	}
	name := m[1] + m[2] + m[3]
	return line[:end] + ` background-name="` + strings.ReplaceAll(name, `"`, "") + `"` + line[end:]
}

// Expand replaces every block in body. dir is the source's directory, what a
// relative path in it means; lang is the page's language; d is the source's
// data files, and may be nil; deck is a talk (style: slides), whose scenes
// are read on a slide, not in the page's column.
func Expand(body []byte, dir, lang string, b *brand.Brand, br *browser.Browser, d Data, deck bool) (*Result, error) {
	r := &Result{lang: lang, Brand: b, Browser: br, data: d, deck: deck}
	defer r.Close()
	var out bytes.Buffer
	lines := strings.SplitAfter(string(body), "\n")
	heading := ""
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		m := fenceOpenRe.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
		if m == nil {
			if h := headingRe.FindStringSubmatch(strings.TrimRight(line, "\r\n")); h != nil {
				heading = h[1]
				line = backgroundName(line)
			}
			s, err := r.links(line, dir, heading)
			if err != nil {
				return nil, err
			}
			out.WriteString(s)
			continue
		}
		// A fence: find its close, whatever it holds. A chart fence inside a
		// longer one (````markdown) is an example and is copied as written.
		fence, info := m[1], strings.ToLower(m[2])
		end := len(lines)
		for j := i + 1; j < len(lines); j++ {
			t := strings.TrimSpace(lines[j])
			if strings.HasPrefix(t, fence[:1]) && strings.Trim(t, fence[:1]) == "" && len(t) >= len(fence) {
				end = j
				break
			}
		}
		// An Observable cell ({ojs}; a bare ```ojs is a listing). Quarto's
		// runtime fetches its whole library (d3, Plot, Inputs) from a CDN as
		// the page opens: offline every cell is an error, and online Plot
		// draws in its own palette with English numbers.
		if f := strings.Fields(m[3]); info == "" && len(f) > 0 && strings.EqualFold(f[0], "ojs") {
			b := block{kind: "ojs cell", heading: heading, n: 1}
			return nil, fmt.Errorf("%s: mdlive does not run Observable JS. Its library loads from a CDN when the page opens, so offline the cell is blank, and its charts carry neither the brand nor the page's number format. Fix: a ```vegalite chart (a slider or a menu is a param with bind), a ```table or a ```kpi block", b)
		}
		if info == "mermaid" {
			if end == len(lines) {
				return nil, fmt.Errorf("a mermaid fence under %q is never closed: end it with %s", heading, fence)
			}
			attrs := parseAttrs(m[3])
			r.Diagrams++
			b := block{kind: "diagram", heading: heading, caption: attrs["caption"], n: r.Diagrams, label: labelOf(m[3])}
			fig, err := r.mermaid(strings.Join(lines[i+1:end], ""), b)
			if err == nil {
				fig, err = labelled(fig, b)
			}
			if err != nil {
				return nil, err
			}
			out.WriteString(r.diagramStyle() + fig)
			i = end
			continue
		}
		if info == "kpi" {
			if end == len(lines) {
				return nil, fmt.Errorf("a kpi fence under %q is never closed: end it with %s", heading, fence)
			}
			attrs := parseAttrs(m[3])
			r.kpis++
			b := block{kind: "kpi", heading: heading, caption: attrs["caption"], n: r.kpis}
			cards, err := r.kpi([]byte(strings.Join(lines[i+1:end], "")), b)
			if err != nil {
				return nil, err
			}
			out.WriteString(cards)
			i = end
			continue
		}
		if info == "plotly" || info == "plot3d" {
			if end == len(lines) {
				return nil, fmt.Errorf("a plotly fence under %q is never closed: end it with %s", heading, fence)
			}
			attrs := parseAttrs(m[3])
			r.Plots++
			b := block{kind: "3D plot", heading: heading, caption: attrs["caption"], n: r.Plots, label: labelOf(m[3])}
			fig, err := r.plot([]byte(strings.Join(lines[i+1:end], "")), true, b)
			if err == nil {
				fig, err = labelled(fig, b)
			}
			if err != nil {
				return nil, err
			}
			out.WriteString(fig)
			i = end
			continue
		}
		if info == "scene" || info == "terminal" {
			if end == len(lines) {
				return nil, fmt.Errorf("a %s fence under %q is never closed: end it with %s", info, heading, fence)
			}
			attrs := parseAttrs(m[3])
			body := []byte(strings.Join(lines[i+1:end], ""))
			r.Steppers++
			var fig string
			var err error
			if info == "scene" {
				r.Diagrams++
				b := block{kind: "scene", heading: heading, caption: attrs["caption"], n: r.Diagrams, label: labelOf(m[3])}
				fig, err = r.scene(body, dir, b)
				if err == nil {
					fig, err = labelled(fig, b)
					fig = r.diagramStyle() + fig
				}
			} else {
				b := block{kind: "terminal", heading: heading, caption: attrs["caption"], n: r.Steppers}
				fig, err = terminal(body, attrs, b)
			}
			if err != nil {
				return nil, err
			}
			out.WriteString(fig)
			i = end
			continue
		}
		if info == "d2" {
			if end == len(lines) {
				return nil, fmt.Errorf("a d2 fence under %q is never closed: end it with %s", heading, fence)
			}
			attrs := parseAttrs(m[3])
			r.Diagrams++
			b := block{kind: "diagram", heading: heading, caption: attrs["caption"], n: r.Diagrams, label: labelOf(m[3])}
			fig, err := r.diagram([]byte(strings.Join(lines[i+1:end], "")), dir, b)
			if err == nil {
				fig, err = labelled(fig, b)
			}
			if err != nil {
				return nil, err
			}
			out.WriteString(r.diagramStyle() + fig)
			i = end
			continue
		}
		if !chartFences[info] {
			for j := i; j <= end && j < len(lines); j++ {
				out.WriteString(lines[j])
			}
			i = end
			continue
		}
		if end == len(lines) {
			return nil, fmt.Errorf("a %s fence under %q is never closed: end it with %s", info, heading, fence)
		}
		attrs := parseAttrs(m[3])
		r.Charts++
		b := block{heading: heading, caption: attrs["caption"], n: r.Charts, label: labelOf(m[3])}
		if err := b.stepsOf(attrs); err != nil {
			return nil, err
		}
		src := strings.Join(lines[i+1:end], "")
		fig, err := r.chart([]byte(src), false, dir, b)
		if err == nil {
			fig, err = labelled(fig, b)
		}
		if err != nil {
			return nil, err
		}
		out.WriteString(fig)
		i = end
	}
	r.Body = out.Bytes()
	return r, nil
}

// links expands the chart links on one line outside code spans: a link in
// backticks is an example of one.
func (r *Result) links(line, dir, heading string) (string, error) {
	if !strings.Contains(line, "](") {
		return line, nil
	}
	parts := strings.Split(line, "`")
	for k := 0; k < len(parts); k += 2 {
		var err error
		parts[k] = chartLinkRe.ReplaceAllStringFunc(parts[k], func(s string) string {
			if err != nil {
				return s
			}
			m := chartLinkRe.FindStringSubmatch(s)
			p := strings.Trim(m[2], "<>")
			if !filepath.IsAbs(p) {
				p = filepath.Join(dir, p)
			}
			r.Charts++
			b := block{heading: heading, caption: m[1], n: r.Charts, file: m[2], label: labelOf(m[3])}
			if e := b.stepsOf(parseAttrs(m[3])); e != nil {
				err = e
				return s
			}
			raw, e := os.ReadFile(p)
			if e != nil {
				err = fmt.Errorf("%s: %w", b, e)
				return s
			}
			r.Refs = append(r.Refs, p)
			ext := strings.ToLower(filepath.Ext(p))
			var fig string
			fig, err = r.chart(raw, ext == ".yaml" || ext == ".yml", filepath.Dir(p), b)
			if err == nil {
				fig, err = labelled(fig, b)
			}
			// Raw HTML must start a line to stay raw: in a paragraph pandoc
			// would escape it.
			return "\n\n" + strings.TrimSpace(fig) + "\n\n"
		})
		if err != nil {
			return "", err
		}
	}
	line = strings.Join(parts, "`")
	parts = strings.Split(line, "`")
	for k := 0; k < len(parts); k += 2 {
		var err error
		parts[k] = d2LinkRe.ReplaceAllStringFunc(parts[k], func(s string) string {
			if err != nil {
				return s
			}
			m := d2LinkRe.FindStringSubmatch(s)
			p := strings.Trim(m[2], "<>")
			if !filepath.IsAbs(p) {
				p = filepath.Join(dir, p)
			}
			r.Diagrams++
			b := block{kind: "diagram", heading: heading, caption: m[1], n: r.Diagrams, file: m[2], label: labelOf(m[3])}
			raw, e := os.ReadFile(p)
			if e != nil {
				err = fmt.Errorf("%s: %w", b, e)
				return s
			}
			r.Refs = append(r.Refs, p)
			var fig string
			fig, err = r.diagram(raw, filepath.Dir(p), b)
			if err == nil {
				fig, err = labelled(fig, b)
			}
			return "\n\n" + r.diagramStyle() + strings.TrimSpace(fig) + "\n\n"
		})
		if err != nil {
			return "", err
		}
	}
	line = strings.Join(parts, "`")
	parts = strings.Split(line, "`")
	for k := 0; k < len(parts); k += 2 {
		var err error
		parts[k] = plotLinkRe.ReplaceAllStringFunc(parts[k], func(s string) string {
			if err != nil {
				return s
			}
			m := plotLinkRe.FindStringSubmatch(s)
			p := strings.Trim(m[2], "<>")
			if !filepath.IsAbs(p) {
				p = filepath.Join(dir, p)
			}
			r.Plots++
			b := block{kind: "3D plot", heading: heading, caption: m[1], n: r.Plots, file: m[2], label: labelOf(m[3])}
			raw, e := os.ReadFile(p)
			if e != nil {
				err = fmt.Errorf("%s: %w", b, e)
				return s
			}
			r.Refs = append(r.Refs, p)
			ext := strings.ToLower(filepath.Ext(p))
			var fig string
			fig, err = r.plot(raw, ext == ".yaml" || ext == ".yml", b)
			if err == nil {
				fig, err = labelled(fig, b)
			}
			return "\n\n" + strings.TrimSpace(fig) + "\n\n"
		})
		if err != nil {
			return "", err
		}
	}
	return strings.Join(parts, "`"), nil
}

// chart parses a spec, inlines its data and returns the figure.
func (r *Result) chart(raw []byte, isYAML bool, dir string, b block) (string, error) {
	var spec map[string]any
	if isYAML {
		if err := yaml.Unmarshal(raw, &spec); err != nil {
			return "", fmt.Errorf("%s: not valid YAML: %w", b, err)
		}
	} else {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber() // a float64 round trip would reformat the spec's numbers
		if err := dec.Decode(&spec); err != nil {
			return "", fmt.Errorf("%s: not valid JSON: %w", b, err)
		}
	}
	if spec == nil {
		return "", fmt.Errorf("%s: the spec is empty", b)
	}
	r.own = map[string]bool{}
	if ds, ok := spec["datasets"].(map[string]any); ok {
		for k := range ds {
			r.own[k] = true
		}
	}
	if err := r.inline(spec, dir, b); err != nil {
		return "", err
	}
	if err := timeless(spec, r.lang, b); err != nil {
		return "", err
	}
	localDates(spec)
	timeAxes(spec, r.lang)
	for _, msg := range []string{unknownFields(spec), mixedFields(spec)} {
		if msg != "" {
			return "", fmt.Errorf("%s %s", b, msg)
		}
	}
	if err := stepParam(spec, b); err != nil {
		return "", err
	}
	fit(spec)
	js, err := json.Marshal(spec)
	if err != nil {
		return "", fmt.Errorf("%s: %w", b, err)
	}
	// "</script>" inside a string would close the element early.
	js = bytes.ReplaceAll(js, []byte("</"), []byte(`<\/`))
	// A backtick run could close the raw block that holds the figure.
	js = bytes.ReplaceAll(js, []byte("`"), []byte(`\u0060`))
	var f strings.Builder
	f.WriteString("\n```{=html}\n")
	stepped := ""
	if b.steps > 0 {
		r.Steppers++
		stepped = fmt.Sprintf(` data-mdlive-steps="%d" data-mdlive-start="end"`, b.steps)
	}
	fmt.Fprintf(&f, "<figure class=\"mdlive-chart\" data-mdlive-block=\"vega-lite\" data-mdlive-name=\"%s\"%s>\n", html.EscapeString(b.String()), stepped)
	f.WriteString("<div class=\"mdlive-view\"></div>\n")
	if b.ownCaption() {
		fmt.Fprintf(&f, "<figcaption>%s</figcaption>\n", html.EscapeString(b.caption))
	}
	fmt.Fprintf(&f, "<script type=\"application/json\">%s</script>\n</figure>\n```\n\n", js)
	return f.String(), nil
}

// fit makes a single view as wide as the column: Vega-Lite's default is a
// fixed 200 px whatever the screen. Composed views (facet, concat, repeat,
// layer) size their children, and "container" on them is ignored or breaks.
func fit(spec map[string]any) {
	if _, ok := spec["mark"]; !ok {
		return
	}
	for _, k := range []string{"facet", "repeat", "concat", "hconcat", "vconcat", "layer"} {
		if _, ok := spec[k]; ok {
			return
		}
	}
	if _, ok := spec["width"]; !ok {
		spec["width"] = "container"
	}
}

func parseAttrs(s string) map[string]string {
	out := map[string]string{}
	for _, m := range attrRe.FindAllStringSubmatch(s, -1) {
		if m[1] != "" {
			out[strings.ToLower(m[1])] = m[2]
		} else {
			out[strings.ToLower(m[3])] = m[4]
		}
	}
	return out
}

// stepsOf reads steps=N off a chart's attributes.
func (b *block) stepsOf(attrs map[string]string) error {
	v, ok := attrs["steps"]
	if !ok {
		return nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 30 {
		return fmt.Errorf("%s: steps=%s is the number of clicks the chart takes, 1 to 30", b, v)
	}
	b.steps = n
	return nil
}

// stepParam holds a stepped chart to a param named step, which each click
// sets (0 before the first, N after the last): without it the clicks would
// change nothing. A param step with no steps=N would sit at its value in
// the page and never move in a talk.
func stepParam(spec map[string]any, b block) error {
	has := false
	for _, p := range anyList(spec["params"]) {
		if m, ok := p.(map[string]any); ok && m["name"] == "step" {
			has = true
			if _, bound := m["bind"]; bound {
				return fmt.Errorf("%s: the param step is the clicks' and cannot be bound to a control: name the control's param otherwise", b)
			}
		}
	}
	switch {
	case b.steps > 0 && !has:
		return fmt.Errorf(`%s has steps=%d and no param named step, so its clicks would change nothing. Fix: add "params": [{"name": "step", "value": 0}] and use it, e.g. "transform": [{"filter": "datum.orden <= step"}] or an opacity condition {"test": "step >= 2", "value": 1}`, b, b.steps)
	case b.steps == 0 && has:
		return fmt.Errorf("%s has a param named step and no steps=N on its fence or link, so it never moves in a talk. Fix: give it steps=N (```vegalite steps=3), or name the param otherwise", b)
	}
	return nil
}
