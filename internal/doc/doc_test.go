package doc

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, s string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "d.md")
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// The same source builds a PDF with mdbrand and a page with mdlive: an
// mdbrand brand is taken, and an mdlive one wins over it.
func TestBrandFromEitherTool(t *testing.T) {
	d, err := Read(write(t, "---\ntitle: T\nmdbrand: {brand: acme, style: report}\n---\nbody\n"))
	if err != nil {
		t.Fatal(err)
	}
	if d.Brand != "acme" {
		t.Errorf("brand %q, want acme from mdbrand:", d.Brand)
	}
	if _, ok := d.Meta["mdbrand"]; ok {
		t.Error("mdbrand: reached the page's metadata")
	}
	if string(d.Body) != "body\n" || d.Meta["title"] != "T" {
		t.Errorf("body %q meta %v", d.Body, d.Meta)
	}
	d, err = Read(write(t, "---\nmdbrand: {brand: acme}\nmdlive: {brand: other}\n---\n"))
	if err != nil {
		t.Fatal(err)
	}
	if d.Brand != "other" {
		t.Errorf("brand %q, want mdlive's", d.Brand)
	}
}

func TestNoFrontMatter(t *testing.T) {
	d, err := Read(write(t, "# Heading\n\n---\n\ntext\n"))
	if err != nil {
		t.Fatal(err)
	}
	if string(d.Body) != "# Heading\n\n---\n\ntext\n" || len(d.Meta) != 0 {
		t.Errorf("a rule mid-document was taken for front matter: %q %v", d.Body, d.Meta)
	}
}
