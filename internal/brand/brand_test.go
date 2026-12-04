package brand

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A bundle written for mdbrand carries keys mdlive never reads; reading it
// must not stop on them, or one bundle could not serve both tools.
func TestLoadIgnoresMdbrandOnlyKeys(t *testing.T) {
	dir := t.TempDir()
	bdir := filepath.Join(dir, "acme")
	if err := os.MkdirAll(bdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bdir, "logo.svg"), []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	yaml := `name: acme
requires: "0.17"
logo: logo.svg
colors: {primary: "F68E1B", text: "5D6266", rule: "C8CCCE"}
fonts:
  body: MdliveTestFace
  display: {family: Other, path: [fonts/otf]}
  office: {body: Inter, display: Montserrat, mono: Roboto Mono}
page: {papersize: a4, margin: 25mm}
slides: {logo_width_cover: 34mm, background: "222629", foreground: "F2EDF5"}
diagrams: {d2_scale: 0.5}
`
	if err := os.WriteFile(filepath.Join(bdir, "brand.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := Load(dir, "acme")
	if err != nil {
		t.Fatal(err)
	}
	if b.Ground != "#222629" {
		t.Errorf("ground %q: slides.background is the brand's dark", b.Ground)
	}
	if b.Primary != "#F68E1B" || b.Text != "#5D6266" {
		t.Errorf("colours %s %s", b.Primary, b.Text)
	}
	if b.Accent != b.Primary || b.Link != b.Primary {
		t.Errorf("accent %s and link %s should default to the primary, as in mdbrand", b.Accent, b.Link)
	}
	if b.Body != "Inter" || b.Display != "Montserrat" || b.Mono != "Roboto Mono" {
		t.Errorf("faces %s/%s/%s: a page takes fonts.office", b.Body, b.Display, b.Mono)
	}
	if b.Logo != filepath.Join(bdir, "logo.svg") {
		t.Errorf("logo %s", b.Logo)
	}
}

func TestLoadStopsOnAColourItCannotRead(t *testing.T) {
	_, err := parse([]byte(`name: x
colors: {primary: orange}`), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "colors.primary") {
		t.Errorf("got %v", err)
	}
}

func TestLoadNamesAMissingBundle(t *testing.T) {
	_, err := Load(t.TempDir(), "nowhere")
	if err == nil || !strings.Contains(err.Error(), "no brand.yaml") {
		t.Errorf("got %v", err)
	}
}
