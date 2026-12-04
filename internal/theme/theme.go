// Package theme derives the page's light and dark palettes from a brand's
// colours, which were chosen for paper: one set, on white. A dark page
// needs another set that nobody wrote, so it is computed — the same hue,
// moved in lightness until it reads — and held to WCAG's contrast ratios.
package theme

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Text is WCAG's minimum for words, Graphics its minimum for lines and
// fills a reader must tell apart.
const (
	Text     = 4.5
	Graphics = 3.0
	// Body is what running text is set to on the dark ground: 4.5:1 is the
	// floor for words, and a long read at the floor tires the eye.
	Body = 9.0
)

// Grounds. The dark one is a near-black with a little blue, which reads
// softer than pure black under light text.
const (
	LightGround = "#FFFFFF"
	DarkGround  = "#15181B"
)

// Brand is the brand's colours as written, "#RRGGBB". Ground is the brand's
// own dark, "" for none.
type Brand struct {
	Primary, Text, Rule, Link, Accent string
	Ground                            string
}

// OwnGround is how far a brand's dark must sit from white to be the page's
// ground: body text is held to 9:1 on it, and the cards and code blocks a
// step lighter still need room.
const OwnGround = 12.0

// Dark is the dark page's ground: the brand's own dark where it is dark
// enough, else DarkGround. A light slides background is a choice for
// slides, not a dark ground, and is left to them.
func (b Brand) Dark() string {
	if b.Ground != "" {
		if _, err := parse(b.Ground); err == nil && Contrast(b.Ground, LightGround) >= OwnGround {
			return normal(b.Ground)
		}
	}
	return DarkGround
}

// Palette is one theme's colours.
type Palette struct {
	Background, Foreground, Primary, Rule, Link, Accent string
}

// Derive gives the light and the dark palette. Light keeps every colour the
// brand chose where it reads on white and darkens it where it does not;
// dark lightens each in its own hue until it reads on the dark ground, the
// brand's own where it has one (see Brand.Dark).
func Derive(b Brand) (light, dark Palette, err error) {
	for _, c := range []string{b.Primary, b.Text, b.Rule, b.Link, b.Accent} {
		if _, err := parse(c); err != nil {
			return light, dark, err
		}
	}
	light = Palette{
		Background: LightGround,
		Foreground: Reach(b.Text, LightGround, Text),
		Primary:    b.Primary,
		Rule:       b.Rule,
		Link:       Reach(b.Link, LightGround, Text),
		Accent:     Reach(b.Accent, LightGround, Text),
	}
	g := b.Dark()
	dark = Palette{
		Background: g,
		Foreground: Reach(b.Text, g, Body),
		Primary:    Reach(b.Primary, g, Graphics),
		Rule:       Reach(b.Rule, g, 1.6),
		Link:       Reach(b.Link, g, Text),
		Accent:     Reach(b.Accent, g, Text),
	}
	return light, dark, nil
}

// Reach returns c when it already has ratio against ground, and otherwise c
// with its lightness moved away from the ground's, in its own hue and
// saturation, in the smallest step that gets there. A colour that cannot
// get there comes back as far as it goes: white or black.
func Reach(c, ground string, ratio float64) string {
	if Contrast(c, ground) >= ratio {
		return normal(c)
	}
	rgb, _ := parse(c)
	h, s, l := toHSL(rgb)
	up := luminance(mustParse(ground)) < 0.5
	best := c
	for i := 1; i <= 100; i++ {
		nl := l
		if up {
			nl = math.Min(1, l+float64(i)/100)
		} else {
			nl = math.Max(0, l-float64(i)/100)
		}
		best = format(fromHSL(h, s, nl))
		if Contrast(best, ground) >= ratio {
			return best
		}
	}
	return best
}

// Contrast is WCAG 2's contrast ratio between two colours.
func Contrast(a, b string) float64 {
	la, lb := luminance(mustParse(a)), luminance(mustParse(b))
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

type rgb [3]float64

func parse(c string) (rgb, error) {
	s := strings.TrimPrefix(strings.TrimSpace(c), "#")
	if len(s) != 6 {
		return rgb{}, fmt.Errorf("colour %q is not RRGGBB", c)
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return rgb{}, fmt.Errorf("colour %q is not RRGGBB", c)
	}
	return rgb{float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255}, nil
}

func mustParse(c string) rgb {
	v, err := parse(c)
	if err != nil {
		panic(err)
	}
	return v
}

func normal(c string) string { return format(mustParse(c)) }

func format(c rgb) string {
	return fmt.Sprintf("#%02X%02X%02X", int(math.Round(c[0]*255)), int(math.Round(c[1]*255)), int(math.Round(c[2]*255)))
}

func luminance(c rgb) float64 {
	lin := func(v float64) float64 {
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c[0]) + 0.7152*lin(c[1]) + 0.0722*lin(c[2])
}

func toHSL(c rgb) (h, s, l float64) {
	mx := math.Max(c[0], math.Max(c[1], c[2]))
	mn := math.Min(c[0], math.Min(c[1], c[2]))
	l = (mx + mn) / 2
	if mx == mn {
		return 0, 0, l
	}
	d := mx - mn
	if l > 0.5 {
		s = d / (2 - mx - mn)
	} else {
		s = d / (mx + mn)
	}
	switch mx {
	case c[0]:
		h = (c[1] - c[2]) / d
		if c[1] < c[2] {
			h += 6
		}
	case c[1]:
		h = (c[2]-c[0])/d + 2
	default:
		h = (c[0]-c[1])/d + 4
	}
	return h / 6, s, l
}

func fromHSL(h, s, l float64) rgb {
	if s == 0 {
		return rgb{l, l, l}
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q
	hue := func(t float64) float64 {
		if t < 0 {
			t++
		}
		if t > 1 {
			t--
		}
		switch {
		case t < 1.0/6:
			return p + (q-p)*6*t
		case t < 0.5:
			return q
		case t < 2.0/3:
			return p + (q-p)*(2.0/3-t)*6
		}
		return p
	}
	return rgb{hue(h + 1.0/3), hue(h), hue(h - 1.0/3)}
}
