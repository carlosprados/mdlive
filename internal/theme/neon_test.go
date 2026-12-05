package theme

import "testing"

// The pause screen glows only if its lines stand far off its ground: every
// colour reads at 4.5:1 or more, and the ground stays near black whatever
// the brand's primary.
func TestNeon(t *testing.T) {
	for _, b := range []Brand{
		{Primary: "#F68E1B", Ground: "#222629"}, // Amplía: orange on charcoal
		{Primary: "#036AA1"},                    // a sky blue, no ground
		{Primary: "#808080"},                    // grey
		{Primary: "#FFF200", Ground: "#F2EDF5"}, // a light ground is not taken
	} {
		bg, pal := Neon(b)
		if l := luminance(mustParse(bg)); l > 0.02 {
			t.Errorf("%s: ground %s is not dark (luminance %.3f)", b.Primary, bg, l)
		}
		if len(pal) != 5 {
			t.Fatalf("%s: %d colours", b.Primary, len(pal))
		}
		for _, c := range pal {
			if r := Contrast(c, bg); r < 4.5 {
				t.Errorf("%s: %s reads at %.2f:1 on %s", b.Primary, c, r, bg)
			}
		}
	}
}
