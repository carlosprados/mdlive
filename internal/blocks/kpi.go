package blocks

import (
	"fmt"
	"html"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/carlosprados/mdlive/internal/data"
	"github.com/carlosprados/mdlive/internal/theme"
)

// A ```kpi block is a row of key figures as cards, drawn at build time: no
// script, nothing to fail in the reader's browser. A value is a number, a
// text, or a data path (data.file.key), so the card shows the figure the
// tables show and nobody copies it by hand. A number is printed in the
// page's language; a change carries its sign and an arrow, never colour
// alone, and its colour is held to 4.5:1 on the card in both themes.

var kpiKeys = []string{"label", "value", "unit", "decimals", "delta", "delta_unit", "better", "note"}

type kpiCard struct {
	label, unit, note, deltaUnit, better string
	value                                any
	delta                                any
	decimals                             *int
}

func (r *Result) kpi(src []byte, b block) (string, error) {
	var raw []map[string]yaml.Node
	if err := yaml.Unmarshal(src, &raw); err != nil {
		return "", fmt.Errorf("%s: not a YAML list of cards: %w", b, err)
	}
	if len(raw) == 0 {
		return "", fmt.Errorf("%s: no cards: write a list, one `- label: …, value: …` per card", b)
	}
	var cards []string
	for i, nodes := range raw {
		m := map[string]any{}
		for k, n := range nodes {
			var v any
			if err := n.Decode(&v); err != nil {
				return "", fmt.Errorf("%s, card %d: %s: %w", b, i+1, k, err)
			}
			// A number keeps the digits it was written with (13.60, not
			// 13.6), as mdbrand prints it in the PDF.
			if n.Tag == "!!float" || n.Tag == "!!int" {
				v = written{n.Value}
			}
			m[k] = v
		}
		c, err := r.kpiCard(m)
		if err != nil {
			return "", fmt.Errorf("%s, card %d: %w", b, i+1, err)
		}
		cards = append(cards, c)
	}
	var f strings.Builder
	f.WriteString("\n```{=html}\n")
	f.WriteString(r.kpiStyle())
	fmt.Fprintf(&f, "<figure class=\"mdlive-kpis\" data-mdlive-kpi=\"%s\">\n<div class=\"mdlive-kpi-row\">\n", html.EscapeString(b.String()))
	f.WriteString(strings.Join(cards, ""))
	f.WriteString("</div>\n")
	if b.caption != "" {
		fmt.Fprintf(&f, "<figcaption>%s</figcaption>\n", html.EscapeString(b.caption))
	}
	f.WriteString("</figure>\n```\n\n")
	return f.String(), nil
}

func (r *Result) kpiCard(m map[string]any) (string, error) {
	var unknown []string
	for k := range m {
		if !contains(kpiKeys, k) {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return "", fmt.Errorf("unknown key %s: the keys are %s", strings.Join(unknown, ", "), strings.Join(kpiKeys, ", "))
	}
	str := func(k string) string {
		if v, ok := m[k]; ok && v != nil {
			return fmt.Sprint(v)
		}
		return ""
	}
	c := kpiCard{label: str("label"), unit: str("unit"), note: str("note"), deltaUnit: str("delta_unit"), better: str("better")}
	if c.label == "" {
		return "", fmt.Errorf("no label: every card says what its figure counts")
	}
	if m["value"] == nil {
		return "", fmt.Errorf("%q has no value", c.label)
	}
	if d, ok := m["decimals"]; ok {
		w, _ := d.(written)
		n, ok := w.int()
		if !ok || n < 0 || n > 10 {
			return "", fmt.Errorf("%q: decimals %v is not a whole number from 0 to 10", c.label, d)
		}
		c.decimals = &n
	}
	switch c.better {
	case "", "up", "down", "none":
	default:
		return "", fmt.Errorf("%q: better %q — it is up (a rise is good, the default), down or none", c.label, c.better)
	}

	value, places, err := r.kpiValue(m["value"])
	if err != nil {
		return "", fmt.Errorf("%q: value: %w", c.label, err)
	}
	var s strings.Builder
	s.WriteString("<div class=\"mdlive-kpi\">\n")
	fmt.Fprintf(&s, "<div class=\"mdlive-kpi-label\">%s</div>\n", html.EscapeString(c.label))
	shown := value
	if n, ok := value.(float64); ok {
		shown = r.formatNumber(n, or(c.decimals, places), false)
	}
	// --n is the value's width in characters, the unit's counted at half:
	// the stylesheet sizes the figure to fit its card, since a number
	// broken over two lines reads as two numbers.
	n := float64(len([]rune(shown.(string))))
	if c.unit != "" {
		n += 0.5 * float64(len([]rune(c.unit))+1)
	}
	fmt.Fprintf(&s, "<div class=\"mdlive-kpi-value\" style=\"--n: %.1f\">%s", math.Max(n, 1), html.EscapeString(shown.(string)))
	if c.unit != "" {
		// A no-break space: the unit never wraps away from its number.
		fmt.Fprintf(&s, "<span class=\"mdlive-kpi-unit\"> %s</span>", html.EscapeString(c.unit))
	}
	s.WriteString("</div>\n")

	if m["delta"] != nil {
		dv, dplaces, err := r.kpiValue(m["delta"])
		if err != nil {
			return "", fmt.Errorf("%q: delta: %w", c.label, err)
		}
		d, ok := dv.(float64)
		if !ok {
			return "", fmt.Errorf("%q: delta %q is not a number: a change is signed, so it must be one", c.label, dv)
		}
		mood, arrow := "mdlive-flat", "="
		if d != 0 {
			arrow = "▲"
			if d < 0 {
				arrow = "▼"
			}
			good := (d > 0) == (c.better != "down")
			switch {
			case c.better == "none":
			case good:
				mood = "mdlive-good"
			default:
				mood = "mdlive-bad"
			}
		}
		text := r.formatNumber(d, or(c.decimals, dplaces), true)
		if c.deltaUnit != "" {
			text += " " + c.deltaUnit
		}
		fmt.Fprintf(&s, "<div class=\"mdlive-kpi-delta %s\"><span aria-hidden=\"true\">%s</span> %s</div>\n", mood, arrow, html.EscapeString(text))
	}
	if c.note != "" {
		fmt.Fprintf(&s, "<div class=\"mdlive-kpi-note\">%s</div>\n", html.EscapeString(c.note))
	}
	s.WriteString("</div>\n")
	return s.String(), nil
}

// written is a number as the YAML spelled it.
type written struct{ text string }

// String keeps error messages as the author wrote the number.
func (w written) String() string { return w.text }

func (w written) int() (int, bool) {
	n, err := strconv.Atoi(w.text)
	return n, err == nil
}

var placesRe = regexp.MustCompile(`^[-+]?\d*[.,](\d+)$`)

// places is how many decimals s was written with, or nil when it has none
// or is not plain digits (1e3).
func places(s string) *int {
	m := placesRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return nil
	}
	n := len(m[1])
	return &n
}

func or(a, b *int) *int {
	if a != nil {
		return a
	}
	return b
}

// kpiValue is a number (float64) with the decimals it was written with, or a
// text (string). A data path is looked up, and is a number when the data's
// text reads as one.
func (r *Result) kpiValue(v any) (any, *int, error) {
	switch t := v.(type) {
	case written:
		n, err := strconv.ParseFloat(t.text, 64)
		if err != nil {
			return t.text, nil, nil // .inf, 0x1F: YAML numbers, not figures
		}
		return n, places(t.text), nil
	case string:
		if !strings.HasPrefix(t, "data.") && !strings.HasPrefix(t, "data[") {
			return t, nil, nil
		}
		if r.data == nil {
			return nil, nil, fmt.Errorf("%s is a data path, and there are no data files", t)
		}
		got, err := r.data.Lookup(t)
		if err != nil {
			return nil, nil, err
		}
		// Quoted in the data ("2021", a year), it is text: printed as
		// written, as in the prose and the tables, not as 2,021.
		if n, ok := parseNumber(got.Text, r.lang); ok && got.Unquoted {
			return n, places(got.Text), nil
		}
		return got.Text, nil, nil
	}
	return nil, nil, fmt.Errorf("%v is neither a number, a text nor a data path", v)
}

// parseNumber reads a data file's text as a number: "1250,5" from a Spanish
// spreadsheet as well as "1250.5".
func parseNumber(s, lang string) (float64, bool) {
	s = strings.TrimSpace(s)
	if _, dec := data.Separators(lang); dec == "," && decimalCommaRe.MatchString(s) {
		s = strings.Replace(s, ",", ".", 1)
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || strings.ContainsAny(s, "xXpPiInN_") {
		return 0, false
	}
	return n, true
}

// formatNumber prints n in the page's language: decimals as asked, else as
// many as it has; the thousands mark from four digits in every language
// (3.125), as mdbrand prints the same figure in the PDF. signed puts + or −
// first.
func (r *Result) formatNumber(n float64, decimals *int, signed bool) string {
	thousands, dec := data.Separators(r.lang)
	prec := -1
	if decimals != nil {
		prec = *decimals
	}
	s := strconv.FormatFloat(math.Abs(n), 'f', prec, 64)
	whole, frac, _ := strings.Cut(s, ".")
	if len(whole) > 3 {
		var g strings.Builder
		for i, c := range whole {
			if i > 0 && (len(whole)-i)%3 == 0 {
				g.WriteString(thousands)
			}
			g.WriteRune(c)
		}
		whole = g.String()
	}
	out := whole
	if frac != "" {
		out += dec + frac
	}
	switch {
	case n < 0:
		out = "−" + out // a minus sign, not a hyphen
	case signed && n > 0:
		out = "+" + out
	}
	return out
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// kpiStyle is the cards' stylesheet, once per page, with each theme's colours:
// the change's green and red reached to 4.5:1 on the card, the label too.
func (r *Result) kpiStyle() string {
	if r.kpiStyled {
		return ""
	}
	r.kpiStyled = true
	light, dark := theme.Palette{Background: "#FFFFFF", Foreground: "#212529", Primary: "#0D6EFD"}, theme.Palette{Background: theme.DarkGround, Foreground: "#DEE2E6", Primary: "#6EA8FE"}
	if r.Brand != nil {
		if l, d, err := theme.Derive(r.Brand.Colours()); err == nil {
			light, dark = l, d
		}
	}
	vars := func(p theme.Palette) string {
		card := theme.Mix(p.Primary, p.Background, 0.07)
		return fmt.Sprintf("--mdlive-kpi-card: %s; --mdlive-kpi-edge: %s; --mdlive-kpi-label: %s; --mdlive-good: %s; --mdlive-bad: %s;",
			card, theme.Reach(p.Primary, card, theme.Graphics),
			theme.Reach(theme.Mix(p.Foreground, card, 0.75), card, theme.Text),
			theme.Reach("#1A7F37", card, theme.Text), theme.Reach("#CF222E", card, theme.Text))
	}
	return fmt.Sprintf(`<style>
:root, body.quarto-light { %s }
body.quarto-dark { %s }
.mdlive-kpis { margin: 1.5rem 0; }
.mdlive-kpi-row { display: grid; grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr)); gap: 1rem; }
.mdlive-kpi { container-type: inline-size; background: var(--mdlive-kpi-card); border-left: 4px solid var(--mdlive-kpi-edge); border-radius: 6px; padding: .9rem 1rem; }
.mdlive-kpi-label, .mdlive-kpi-note { color: var(--mdlive-kpi-label); font-size: .9rem; }
/* As large as fits its card, to 2rem: a figure never breaks inside a word. */
.mdlive-kpi-value { font-size: clamp(1.1rem, calc(100cqi / (var(--n) * .62)), 2rem); font-weight: 600; line-height: 1.2; margin: .2rem 0; font-variant-numeric: tabular-nums; word-break: keep-all; overflow-wrap: normal; }
.mdlive-kpi-unit { font-size: 1rem; font-weight: 400; color: var(--mdlive-kpi-label); }
.mdlive-kpi-delta { font-size: .95rem; font-weight: 600; font-variant-numeric: tabular-nums; }
.mdlive-good { color: var(--mdlive-good); }
.mdlive-bad { color: var(--mdlive-bad); }
.mdlive-flat { color: var(--mdlive-kpi-label); }
.mdlive-kpis figcaption { margin-top: .5rem; font-size: .9em; }
</style>
`, vars(light), vars(dark))
}
