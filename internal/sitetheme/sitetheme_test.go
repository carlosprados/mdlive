package sitetheme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlosprados/mdlive/internal/brand"
)

func dir(t *testing.T, files map[string]string) string {
	d := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(d, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

// A key the theme does not know would leave its colour derived in silence;
// a colour YAML reads as a number (000000) is still a colour.
func TestLoadStrict(t *testing.T) {
	for _, c := range []struct{ yaml, want string }{
		{"dark:\n  qoute: AAB4C4\n", "did you mean dark.quote"},
		{"drak:\n  text: CBD5E1\n", "did you mean dark"},
		{"dark:\n  text: '#12345'\n", `"#12345" is not RRGGBB`},
		{"dark:\n  text: rgba(1,2,3,.5)\n", "is not RRGGBB"}, // alpha only on rule
		{"dark:\n  rule: rgba(1, 2, 3, 0.5)\n  ground: 000000\n", ""},
	} {
		_, err := Load(dir(t, map[string]string{"theme.yaml": c.yaml}))
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%q: %v, want %q", c.yaml, err, c.want)
		}
	}
	th, err := Load(dir(t, map[string]string{"theme.yaml": "dark:\n  ground: 000000\n"}))
	if err != nil || th.Dark.Ground != "#000000" {
		t.Errorf("ground %q, %v", th.Dark.Ground, err)
	}
	if _, err := Load(dir(t, map[string]string{"theme.yml": "", "site.css": ""})); err == nil || !strings.Contains(err.Error(), "did you mean theme.yaml") {
		t.Errorf("theme.yml: %v", err)
	}
}

func TestFill(t *testing.T) {
	meta := map[string]any{"title": "R&D", "back": "/blog/", "site": map[string]any{"name": "x"}}
	got, err := Fill("header.html", `<a href="{{ meta.back }}">{{title}}</a> {{meta.site.name}}`, meta)
	if err != nil || got != `<a href="/blog/">R&amp;D</a> x` {
		t.Errorf("got %q, %v", got, err)
	}
	for tpl, want := range map[string]string{
		"{{meta.missing}}": "the front matter has no missing",
		"{{titel}}":        "did you mean {{title}}",
		"{{meta.site}}":    "a list or a map",
	} {
		if _, err := Fill("header.html", tpl, meta); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", tpl, err, want)
		}
	}
}

// The blog's quote, #6B7687 on its #04070C, reads at 4.39:1: it stops naming
// the key and a colour that reads; so does a surface that sinks the code
// highlighting's tokens.
func TestCheck(t *testing.T) {
	th, err := Load(dir(t, map[string]string{"theme.yaml": "dark:\n  ground: 04070C\n  quote: 6B7687\nlight:\n  surface: E2E8F0\n"}))
	if err != nil {
		t.Fatal(err)
	}
	err = th.Check(brand.None())
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"dark.quote #6B7687 reads at", "on dark.ground #04070C", "light.surface #E2E8F0 leaves the code highlighting"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
	ok, _ := Load(dir(t, map[string]string{"theme.yaml": "dark:\n  ground: 04070C\n  quote: AAB4C4\n"}))
	if err := ok.Check(brand.None()); err != nil {
		t.Errorf("a theme that reads: %v", err)
	}
}

// The theme's palette wins over the brand's; two hues a chart cannot tell
// apart stop, rather than one being dropped in silence.
func TestPalette(t *testing.T) {
	th, err := Load(dir(t, map[string]string{"theme.yaml": "palette: [38BDF8, 4ADE80, FBBF24, C084FC]\n"}))
	if err != nil {
		t.Fatal(err)
	}
	if b := th.Apply(brand.None()); strings.Join(b.Series, " ") != "#38BDF8 #4ADE80 #FBBF24 #C084FC" {
		t.Errorf("series %v", b.Series)
	}
	_, err = Load(dir(t, map[string]string{"theme.yaml": "palette: [38BDF8, 0EA5E9]\n"}))
	if err == nil || !strings.Contains(err.Error(), "#38BDF8 and #0EA5E9 are too close in hue") {
		t.Errorf("close hues: %v", err)
	}
}
