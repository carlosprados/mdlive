package theme

import "testing"

// Every series colour must read as a line on its ground, and no two may share
// a hue: either failure draws a chart whose series cannot be told apart, and
// nothing on the page says so.
func TestSeries(t *testing.T) {
	// Amplía without figures.palette: orange, blue, and an accent 4° from the
	// orange, which must be dropped.
	for _, ground := range []string{LightGround, DarkGround} {
		got := Series([]string{"#F68E1B", "#1565C0", "#B35A00"}, ground)
		if len(got) != SeriesLen {
			t.Fatalf("%s: %d colours, want %d: %v", ground, len(got), SeriesLen, got)
		}
		for i, c := range got {
			if r := Contrast(c, ground); r < Graphics-0.01 {
				t.Errorf("%s: %s is %.2f:1, under 3:1", ground, c, r)
			}
			h1, _, _ := toHSL(mustParse(c))
			for _, o := range got[:i] {
				h2, _, _ := toHSL(mustParse(o))
				if hueGap(h1*360, h2*360) < minHueGap {
					t.Errorf("%s: %s and %s are %0.f° apart", ground, c, o, hueGap(h1*360, h2*360))
				}
			}
		}
		if got[0] != Reach("#F68E1B", ground, Graphics) {
			t.Errorf("%s: the primary is not the first series: %v", ground, got)
		}
	}
}
