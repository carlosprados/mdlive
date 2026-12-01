package cmd

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Every entry of the catalogue is a directory with its page, and every
// directory is in the catalogue: one added on one side only would be listed
// and fail, or ship and never be listed.
func TestCatalogueMatchesExamples(t *testing.T) {
	ex := os.DirFS("../examples")
	dirs, err := fs.ReadDir(ex, ".")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, d := range dirs {
		if d.IsDir() {
			names = append(names, d.Name())
		}
	}
	if strings.Join(names, ",") != strings.Join(slices.Sorted(slices.Values(exampleNames())), ",") {
		t.Fatalf("examples/ has %v, the catalogue %v", names, exampleNames())
	}
	for _, n := range names {
		if _, err := fs.Stat(ex, n+"/"+n+".md"); err != nil {
			t.Errorf("example %s: %v", n, err)
		}
	}
}

// A clash writes nothing: half an example beside the reader's own files is
// worse than none.
func TestWriteExampleNeverOverwrites(t *testing.T) {
	old := Examples
	Examples = os.DirFS("../examples")
	t.Cleanup(func() { Examples = old })
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "informe.md"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := writeExample("informe", dir); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("want a clash, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "data")); err == nil {
		t.Fatal("the clash wrote data/ anyway")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "informe.md")); string(b) != "mine" {
		t.Fatal("the reader's file was overwritten")
	}
}
