package quarto

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePNG(t *testing.T, path string, alpha uint8) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 300, 600))
	for y := 0; y < 600; y++ {
		for x := 0; x < 300; x++ {
			v := uint8((x*7919 + y*104729 + x*y*31) % 251) // noise, as a photograph has
			img.Set(x, y, color.NRGBA{v, uint8(y), 255 - v, alpha})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestArtHTML(t *testing.T) {
	dir := t.TempDir()
	photo, cut := filepath.Join(dir, "photo.png"), filepath.Join(dir, "cut.png")
	writePNG(t, photo, 255)
	writePNG(t, cut, 128)
	svg := filepath.Join(dir, "art.svg")
	os.WriteFile(svg, []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 800"></svg>`), 0o644)
	pdf := filepath.Join(dir, "art.pdf")
	os.WriteFile(pdf, []byte("%PDF-1.4"), 0o644)

	for _, c := range []struct {
		path, has string
	}{
		{photo, `data-aspect="0.5000" data-ground="#0A0908" data-background-image="data:image/jpeg;`}, // a photograph goes as JPEG
		{cut, `data-background-image="data:image/png;`},                                               // its transparency kept
		{svg, `data-aspect="0.5000" data-ground="#0A0908" data-background-image="data:image/svg+xml;`},
	} {
		got, err := artHTML(c.path, "#0A0908")
		if err != nil || !strings.Contains(got, c.has) || !strings.Contains(got, ` hidden `) {
			t.Errorf("%s: %v\n%.200s\nwant %s", filepath.Base(c.path), err, got, c.has)
		}
	}
	if got, err := artHTML(pdf, ""); got != "" || err != nil {
		t.Errorf("a PDF art: %q %v, want it left out", got, err)
	}
}
