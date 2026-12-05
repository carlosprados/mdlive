package theme

import "math"

// Neon is the palette of the slides' pause screen (B): the brand's dark
// ground taken darker, so bright lines glow on it, and five colours drawn
// from the primary's hue: itself, its neighbours either side, a pale one
// and a neutral grey. Amplía's orange gives orange, amber and a red on
// charcoal; a sky blue gives sky, teal and blue on near black.
func Neon(b Brand) (bg string, pal []string) {
	bg = Mix(b.Dark(), "#000000", 0.6)
	h, s, _ := toHSL(mustParse(b.Primary))
	if s < 0.15 { // a grey primary has no hue to glow in: blue
		h = 210.0 / 360
	}
	// Each lifted in its own hue where it does not glow: a blue at that
	// lightness is darker to the eye than an orange.
	at := func(dh, s, l float64) string {
		return Reach(format(fromHSL(math.Mod(h+dh/360+1, 1), s, l)), bg, 4.5)
	}
	pal = []string{at(0, 0.92, 0.58), at(28, 0.9, 0.62), at(-28, 0.88, 0.62), at(0, 0.85, 0.8), at(0, 0.05, 0.68)}
	return bg, pal
}
