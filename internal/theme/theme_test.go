package theme

import "testing"

func TestContrastMatchesWCAG(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want float64
	}{
		{"#000000", "#FFFFFF", 21},
		{"#FFFFFF", "#FFFFFF", 1},
		{"#F68E1B", "#FFFFFF", 2.4}, // Amplía's orange as words on white
		{"#5D6266", "#FFFFFF", 6.17},
	} {
		if got := Contrast(c.a, c.b); got < c.want-0.06 || got > c.want+0.06 {
			t.Errorf("Contrast(%s, %s) = %.2f, want %.1f", c.a, c.b, got, c.want)
		}
	}
}

// The dark palette is the reason this package exists: the brand's colours
// were written for white, and on a dark ground some fail and some pass.
func TestDeriveHoldsEveryColourToItsRatio(t *testing.T) {
	amplia := Brand{Primary: "#F68E1B", Text: "#5D6266", Rule: "#C8CCCE", Link: "#1565C0", Accent: "#B35A00"}
	light, dark, err := Derive(amplia)
	if err != nil {
		t.Fatal(err)
	}
	if light.Foreground != "#5D6266" || light.Link != "#1565C0" || light.Accent != "#B35A00" {
		t.Errorf("light changed a colour that reads on white: %+v", light)
	}
	if light.Primary != "#F68E1B" {
		t.Errorf("light primary %s: a fill is not held to the words' ratio", light.Primary)
	}
	for name, c := range map[string]struct {
		got   string
		ratio float64
	}{
		"foreground": {dark.Foreground, Body},
		"link":       {dark.Link, Text},
		"accent":     {dark.Accent, Text},
		"primary":    {dark.Primary, Graphics},
	} {
		if r := Contrast(c.got, DarkGround); r < c.ratio {
			t.Errorf("dark %s %s is %.2f:1 on the ground, want %.1f", name, c.got, r, c.ratio)
		}
	}
	// The orange already reads on dark: kept, not moved.
	if dark.Primary != "#F68E1B" {
		t.Errorf("dark primary %s, want the brand's own #F68E1B", dark.Primary)
	}
}

func TestReachKeepsTheHue(t *testing.T) {
	got := Reach("#1565C0", DarkGround, Text)
	h0, _, _ := toHSL(mustParse("#1565C0"))
	h1, _, _ := toHSL(mustParse(got))
	if d := h0 - h1; d > 0.01 || d < -0.01 {
		t.Errorf("hue moved from %.3f to %.3f (%s)", h0, h1, got)
	}
}

func TestDeriveRefusesAColourItCannotRead(t *testing.T) {
	if _, _, err := Derive(Brand{Primary: "orange", Text: "#000000", Rule: "#000000", Link: "#000000", Accent: "#000000"}); err == nil {
		t.Error("a named colour passed")
	}
}

// A brand's own dark is the page's ground, and every colour is held to its
// ratio against it; a light slides background is not a dark ground.
func TestBrandGround(t *testing.T) {
	b := Brand{Primary: "#0EA5E9", Text: "#0F172A", Rule: "#94A3B8", Link: "#0369A1", Accent: "#0369A1"}
	for ground, want := range map[string]string{"": DarkGround, "#05080D": "#05080D", "#222629": "#222629", "#F2EDF5": DarkGround, "#3A4A5A": DarkGround} {
		b.Ground = ground
		_, dark, err := Derive(b)
		if err != nil {
			t.Fatal(err)
		}
		if dark.Background != want {
			t.Errorf("ground %q: page on %s, want %s", ground, dark.Background, want)
		}
		if r := Contrast(dark.Foreground, dark.Background); r < Body {
			t.Errorf("ground %q: text at %.2f:1", ground, r)
		}
		if r := Contrast(dark.Link, dark.Background); r < Text {
			t.Errorf("ground %q: links at %.2f:1", ground, r)
		}
	}
}

// A site theme's colour wins; what it leaves out is derived against its
// ground, not the brand's.
func TestDeriveOwn(t *testing.T) {
	b := Brand{Primary: "#0EA5E9", Text: "#0F172A", Rule: "#94A3B8", Link: "#0369A1", Accent: "#0369A1", Ground: "#05080D",
		OwnDark: Own{Ground: "#04070C", Quote: "#AAB4C4", Rule: "rgba(148,180,220,0.18)"}}
	_, dark, err := Derive(b)
	if err != nil {
		t.Fatal(err)
	}
	if dark.Background != "#04070C" || dark.Quote != "#AAB4C4" || dark.PageRule != "rgba(148,180,220,0.18)" {
		t.Errorf("own colours lost: %+v", dark)
	}
	if r := Contrast(dark.Foreground, "#04070C"); r < Body {
		t.Errorf("text derived at %.2f:1 on the theme's ground", r)
	}
	if r := Contrast(dark.Muted, "#04070C"); r < Text {
		t.Errorf("muted derived at %.2f:1 on the theme's ground", r)
	}
	if dark.Rule == dark.PageRule {
		t.Error("the page's alpha rule reached the figures' rule")
	}
}
