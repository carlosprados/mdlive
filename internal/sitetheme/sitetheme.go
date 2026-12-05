// Package sitetheme reads a site theme: a folder that dresses every page of a
// site the same way, beside the brand (which still gives the logo and the
// faces). It holds up to four files, each optional:
//
//	theme.yaml   the colours of each scheme, which win over the derived ones,
//	             and the charts' series palette, which wins over the brand's
//	site.css     the site's own CSS, loaded after all of mdlive's
//	header.html  above the page, {{title}} and {{meta.<key>}} filled in
//	footer.html  below it, the same
//
// A theme lives with the site it dresses, never in mdlive: the page is still
// dark and light, and every check still runs on both, with the theme on.
package sitetheme

import (
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/carlosprados/mdlive/internal/brand"
	"github.com/carlosprados/mdlive/internal/near"
	"github.com/carlosprados/mdlive/internal/theme"
)

// Files a theme folder may hold; anything else is the site's (a picture its
// CSS draws), unless its name is one edit from these: a theme.yml would be
// ignored in silence.
var files = []string{"theme.yaml", "site.css", "header.html", "footer.html"}

// Keys of a scheme in theme.yaml.
var keys = []string{"ground", "text", "heading", "link", "code", "surface", "muted", "quote", "rule", "accent"}

// Theme is a theme folder, read.
type Theme struct {
	Dir            string
	Light, Dark    theme.Own
	CSS            string
	Header, Footer string
	// Palette is the charts' series colours, "#RRGGBB", in order.
	Palette           []string
	lightSet, darkSet map[string]bool
}

// Load reads the theme in dir.
func Load(dir string) (*Theme, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return nil, fmt.Errorf("theme %s: %w", dir, err)
	}
	t := &Theme{Dir: abs}
	found := false
	for _, e := range entries {
		name := e.Name()
		known := false
		for _, f := range files {
			known = known || name == f
		}
		found = found || known
		if !known && !e.IsDir() {
			if n := near.Closest(name, files); n != "" {
				return nil, fmt.Errorf("theme %s: %s is not a file a theme reads — did you mean %s?", dir, name, n)
			}
		}
	}
	if !found {
		return nil, fmt.Errorf("theme %s holds none of %s. Fix: point --theme at the theme's folder", dir, strings.Join(files, ", "))
	}
	read := func(name string) (string, error) {
		raw, err := os.ReadFile(filepath.Join(abs, name))
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return string(raw), err
	}
	if t.CSS, err = read("site.css"); err != nil {
		return nil, err
	}
	if t.Header, err = read("header.html"); err != nil {
		return nil, err
	}
	if t.Footer, err = read("footer.html"); err != nil {
		return nil, err
	}
	y, err := read("theme.yaml")
	if err != nil {
		return nil, err
	}
	if err := t.colours(y); err != nil {
		return nil, fmt.Errorf("theme %s: theme.yaml: %w", dir, err)
	}
	return t, nil
}

var ruleRe = regexp.MustCompile(`^rgba?\(\s*[0-9.]+\s*,\s*[0-9.]+\s*,\s*[0-9.]+\s*(,\s*[0-9.]+\s*)?\)$`)

// colours reads theme.yaml strictly: a key it does not know stops, as the
// colour it meant would be left derived and nobody would see why.
func (t *Theme) colours(src string) error {
	if strings.TrimSpace(src) == "" {
		return nil
	}
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(src), &root); err != nil {
		return err
	}
	if len(root.Content) == 0 {
		return nil
	}
	top := root.Content[0]
	if top.Kind != yaml.MappingNode {
		return errors.New("it is not a map of light: and dark:")
	}
	t.lightSet, t.darkSet = map[string]bool{}, map[string]bool{}
	for i := 0; i+1 < len(top.Content); i += 2 {
		scheme, body := top.Content[i].Value, top.Content[i+1]
		if scheme == "palette" {
			if err := t.palette(body); err != nil {
				return err
			}
			continue
		}
		var own *theme.Own
		var set map[string]bool
		switch scheme {
		case "light":
			own, set = &t.Light, t.lightSet
		case "dark":
			own, set = &t.Dark, t.darkSet
		default:
			return unknown(scheme, []string{"light", "dark", "palette"}, "a key")
		}
		if body.Kind != yaml.MappingNode {
			return fmt.Errorf("%s: it is not a map of colours (%s)", scheme, strings.Join(keys, ", "))
		}
		for j := 0; j+1 < len(body.Content); j += 2 {
			k, v := body.Content[j].Value, strings.TrimSpace(body.Content[j+1].Value)
			dst := field(own, k)
			if dst == nil {
				return unknown(scheme+"."+k, prefixed(scheme), "a colour")
			}
			if k == "rule" && ruleRe.MatchString(v) {
				*dst = v
			} else {
				c, err := theme.Normal(v)
				if err != nil {
					what := "RRGGBB"
					if k == "rule" {
						what = "RRGGBB, rgb() or rgba()"
					}
					return fmt.Errorf("%s.%s: %q is not %s", scheme, k, v, what)
				}
				*dst = c
			}
			set[k] = true
		}
	}
	return nil
}

// palette reads the series colours. Two the author chose too close in hue
// stop: Series would drop the second in silence, and a chart would draw one
// series fewer colours than the theme lists.
func (t *Theme) palette(n *yaml.Node) error {
	if n.Kind != yaml.SequenceNode || len(n.Content) == 0 {
		return errors.New("palette: it is not a list of colours, one per series, in order")
	}
	for i, c := range n.Content {
		v, err := theme.Normal(strings.TrimSpace(c.Value))
		if err != nil {
			return fmt.Errorf("palette[%d]: %q is not RRGGBB", i, c.Value)
		}
		t.Palette = append(t.Palette, v)
	}
	if a, b := theme.HueClash(t.Palette); a != "" {
		return fmt.Errorf("palette: %s and %s are too close in hue for a chart to tell their series apart (30° at least). Fix: take one of them out, or pick another hue", a, b)
	}
	return nil
}

func field(o *theme.Own, k string) *string {
	return map[string]*string{
		"ground": &o.Ground, "text": &o.Text, "heading": &o.Heading, "link": &o.Link,
		"code": &o.Code, "surface": &o.Surface, "muted": &o.Muted, "quote": &o.Quote,
		"rule": &o.Rule, "accent": &o.Accent,
	}[k]
}

func prefixed(scheme string) []string {
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = scheme + "." + k
	}
	return out
}

func unknown(k string, known []string, what string) error {
	msg := fmt.Sprintf("%s is not %s a theme knows.", k, what)
	if n := near.Closest(k, known); n != "" {
		msg = strings.TrimSuffix(msg, ".") + fmt.Sprintf(" — did you mean %s?", n)
	}
	return fmt.Errorf("%s Known: %s", msg, strings.Join(known, ", "))
}

// Apply dresses b in the theme's colours.
func (t *Theme) Apply(b brand.Brand) brand.Brand {
	b.OwnLight, b.OwnDark = t.Light, t.Dark
	if len(t.Palette) > 0 {
		b.Series = t.Palette
	}
	return b
}

// Check measures, before anything is built, every colour that carries words
// in both schemes of b dressed in the theme, and stops on one under 4.5:1
// with the nearest colour that reads.
func (t *Theme) Check(b brand.Brand) error {
	light, dark, err := theme.Derive(t.Apply(b).Colours())
	if err != nil {
		return err
	}
	var lines []string
	for _, s := range []struct {
		name string
		p    theme.Palette
		set  map[string]bool
	}{{"light", light, t.lightSet}, {"dark", dark, t.darkSet}} {
		for _, f := range theme.Audit(s.p) {
			on := s.name + ".ground"
			switch f.Key {
			case "code":
				on = s.name + ".surface"
			case "surface":
				// The other way round: the surface sinks a token set on it.
				lines = append(lines, fmt.Sprintf("%s.surface %s leaves the code highlighting's %s at %.2f:1, under %.1f:1. Fix: set %s.surface: %s, on which every token reads",
					s.name, f.Colour, f.On, f.Ratio, f.Want, s.name, f.Fix))
				continue
			}
			how := fmt.Sprintf("set %s.%s: %s, the nearest that reads", s.name, f.Key, f.Fix)
			if !s.set[f.Key] {
				how = fmt.Sprintf("it is derived from the theme's other colours; set %s.%s: %s, the nearest that reads", s.name, f.Key, f.Fix)
			}
			lines = append(lines, fmt.Sprintf("%s.%s %s reads at %.2f:1 on %s %s, under %.1f:1. Fix: %s",
				s.name, f.Key, f.Colour, f.Ratio, on, f.On, f.Want, how))
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return fmt.Errorf("theme %s: words would not read; %d colour(s):\n  %s", t.Dir, len(lines), strings.Join(lines, "\n  "))
}

var placeholderRe = regexp.MustCompile(`\{\{\s*([^{}]*?)\s*\}\}`)

// Fill puts the page's title and front matter into a header or footer.
// Values are escaped: a title with an ampersand stays a title. A key the
// front matter does not have stops: printed as written, {{meta.back}} is a
// broken link on every page.
func Fill(name, tpl string, meta map[string]any) (string, error) {
	var bad []string
	out := placeholderRe.ReplaceAllStringFunc(tpl, func(m string) string {
		k := placeholderRe.FindStringSubmatch(m)[1]
		var v any
		var ok bool
		switch {
		case k == "title":
			v, ok = meta["title"]
		case strings.HasPrefix(k, "meta."):
			v, ok = lookup(meta, strings.Split(strings.TrimPrefix(k, "meta."), "."))
		default:
			msg := fmt.Sprintf("{{%s}} is not a placeholder: {{title}} or {{meta.<key>}}", k)
			if n := near.Closest(k, []string{"title"}); n != "" {
				msg += " — did you mean {{title}}?"
			}
			bad = append(bad, msg)
			return m
		}
		if !ok || v == nil {
			bad = append(bad, fmt.Sprintf("{{%s}}: the front matter has no %s. Fix: set it in the page's front matter, or take it out of %s", k, strings.TrimPrefix(k, "meta."), name))
			return m
		}
		switch v.(type) {
		case map[string]any, []any:
			bad = append(bad, fmt.Sprintf("{{%s}} is a list or a map, not a value to print", k))
			return m
		}
		return html.EscapeString(fmt.Sprint(v))
	})
	if len(bad) > 0 {
		sort.Strings(bad)
		return "", fmt.Errorf("%s: %s", name, strings.Join(bad, "; "))
	}
	return out, nil
}

func lookup(m map[string]any, path []string) (any, bool) {
	var v any = m
	for _, p := range path {
		mm, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		if v, ok = mm[p]; !ok {
			return nil, false
		}
	}
	return v, true
}

// hide keeps the header and footer off the slides: a site's navigation is
// not a slide's, and would eat the 1280 × 720 the slide is checked to fit.
const hide = `body.mdlive-present .mdlive-site-header, body.mdlive-present .mdlive-site-footer { display: none; }
`

// Parts are what the theme adds to a page: the header before its body, the
// footer after it, and the CSS, to go last of all, after all of mdlive's.
func (t *Theme) Parts(meta map[string]any) (header, footer, css string, err error) {
	if t.Header != "" {
		h, err := Fill("header.html", t.Header, meta)
		if err != nil {
			return "", "", "", fmt.Errorf("theme %s: %w", t.Dir, err)
		}
		header = `<div class="mdlive-site-header">` + h + "</div>\n"
	}
	if t.Footer != "" {
		f, err := Fill("footer.html", t.Footer, meta)
		if err != nil {
			return "", "", "", fmt.Errorf("theme %s: %w", t.Dir, err)
		}
		footer = `<div class="mdlive-site-footer">` + f + "</div>\n"
	}
	css = "<style>\n" + hide + "</style>\n"
	if t.CSS != "" {
		css += `<style id="mdlive-site-css">` + "\n" + t.CSS + "\n</style>\n"
	}
	return header, footer, css, nil
}
