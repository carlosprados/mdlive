package theme

import "math"

// SeriesLen is how many series colours a chart gets before Vega repeats them.
const SeriesLen = 8

// minHueGap is how far apart two series hues must be to be told apart at a
// glance: Amplía's primary and accent, both orange, are 4° apart.
const minHueGap = 30.0

// Series is a chart's categorical colours on ground: the brand's, each held
// to 3:1 as a line or point must be, then hues turned from the first by the
// golden angle until there are SeriesLen. A colour too close in hue to one
// already taken is dropped, the brand's own included: two series in nearly
// the same orange read as one, with nothing to say they are two.
func Series(brand []string, ground string) []string {
	var out []string
	var hues []float64
	take := func(c string) {
		c = Reach(c, ground, Graphics)
		h, s, _ := toHSL(mustParse(c))
		h *= 360       // toHSL gives turns
		if s >= 0.15 { // a grey has no hue to clash
			for _, o := range hues {
				if hueGap(h, o) < minHueGap {
					return
				}
			}
			hues = append(hues, h)
		}
		for _, o := range out {
			if o == c {
				return
			}
		}
		out = append(out, c)
	}
	for _, c := range brand {
		if len(out) < SeriesLen {
			take(c)
		}
	}
	h0, s0 := 210.0, 0.6
	if len(brand) > 0 {
		h0, s0, _ = toHSL(mustParse(brand[0]))
		h0 *= 360
	}
	s0 = math.Max(s0, 0.55)
	for k := 1; len(out) < SeriesLen && k < 64; k++ {
		take(format(fromHSL(math.Mod(h0+float64(k)*137.508, 360)/360, s0, 0.5)))
	}
	return out
}

// HueClash is the first pair of cs closer in hue than a chart can tell
// apart, or "", "": Series would drop the second. Greys have no hue.
func HueClash(cs []string) (string, string) {
	type hued struct {
		c string
		h float64
	}
	var seen []hued
	for _, c := range cs {
		h, s, _ := toHSL(mustParse(c))
		if s < 0.15 {
			continue
		}
		for _, o := range seen {
			if hueGap(h*360, o.h) < minHueGap {
				return o.c, c
			}
		}
		seen = append(seen, hued{c, h * 360})
	}
	return "", ""
}

func hueGap(a, b float64) float64 {
	d := math.Abs(a - b)
	return math.Min(d, 360-d)
}

// Mix is a with f of it kept and the rest b: 1 is a, 0 is b.
func Mix(a, b string, f float64) string {
	x, y := mustParse(a), mustParse(b)
	var out rgb
	for i := range out {
		out[i] = x[i]*f + y[i]*(1-f)
	}
	return format(out)
}
