package quarto

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A link preview reads these tags and says nothing when one is wrong: the
// post just shows up with no picture.
func TestHeadMeta(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "icon.svg"), []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := headMeta(map[string]any{
		"title":         `Flota "IoT"`,
		"lang":          "es-ES",
		"description":   "Cifras del mes",
		"canonical-url": "https://www.example.org/live/flota/",
		"image":         "og.png",
		"robots":        "noindex",
		"favicon":       "icon.svg",
	}, dir, "v9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<meta name="generator" content="mdlive v9.9.9">`,
		`<meta property="og:title" content="Flota &#34;IoT&#34;">`,
		`<meta property="og:description" content="Cifras del mes">`,
		`<meta property="og:url" content="https://www.example.org/live/flota/">`,
		`<meta property="og:image" content="https://www.example.org/live/flota/og.png">`,
		`<meta name="twitter:card" content="summary_large_image">`,
		`<meta property="og:site_name" content="example.org">`,
		`<meta property="og:locale" content="es_ES">`,
		`<meta name="robots" content="noindex">`,
		`<link rel="icon" href="data:image/svg+xml;base64,PHN2Zy8+">`,
		// Without data-external, embed-resources fetched the address and
		// put the published page inside this one.
		`<link rel="canonical" href="https://www.example.org/live/flota/" data-external="1">`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in\n%s", want, got)
		}
	}

	if got, _ := headMeta(map[string]any{"favicon": "/favicon.svg", "canonical-url": true}, dir, ""); got != "<link rel=\"icon\" href=\"/favicon.svg\" data-external=\"1\">\n" {
		t.Errorf("site favicon, Quarto's canonical-url: true: got %q", got)
	}
	if got, _ := headMeta(map[string]any{"title": "Solo"}, dir, ""); !strings.Contains(got, `twitter:card" content="summary"`) {
		t.Errorf("no image is a small card: %q", got)
	}

	for meta, want := range map[*map[string]any]string{
		{"image": "og.png"}:                            "set canonical-url",
		{"canonical-url": "/live/flota/"}:              "write it whole",
		{"favicon": "nope.svg"}:                        "not a file beside the source",
		{"favicon": "icon.svg", "robots": 3}:           "not text",
		{"favicon": filepath.Join(dir, "icon.svg")}:    "",
		{"title": "x", "image": "https://e.org/o.png"}: "",
	} {
		_, err := headMeta(*meta, dir, "")
		switch {
		case want == "" && err != nil:
			t.Errorf("%v: %v", *meta, err)
		case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("%v: want %q, got %v", *meta, want, err)
		}
	}
}
