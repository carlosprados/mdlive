package serve

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The hub finds the page in the path whatever its folders are called, and
// never builds a file it does not list (a path climbing out, a hidden one).
func TestHubRoutes(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"a.md", "sub.md/b.md", "sub/c.MD", ".hidden/d.md", "node_modules/e.md", "notes.txt"} {
		p := filepath.Join(dir, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("# x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var opened []string
	h := NewHub(dir, func(src string) (*Server, []string, error) {
		rel, _ := filepath.Rel(dir, src)
		opened = append(opened, filepath.ToSlash(rel))
		return nil, nil, errors.New("not built in the test")
	}, func(string) string { return "" }, func(string, ...any) {})

	if got := strings.Join(h.Sources(), " "); got != "a.md sub.md/b.md sub/c.MD" {
		t.Fatalf("sources: %s", got)
	}
	for _, c := range []struct {
		path, open string
		code       int
	}{
		{"/a.md", "", http.StatusMovedPermanently},
		{"/a.md/", "a.md", http.StatusInternalServerError},
		{"/sub.md/b.md/", "sub.md/b.md", http.StatusInternalServerError}, // sub.md is a folder
		{"/../a.md/", "", http.StatusInternalServerError},                // not listed: never built
		{"/sub/c.MD/pic.png", "sub/c.MD", http.StatusInternalServerError},
		{"/.hidden/d.md/", "", http.StatusInternalServerError},
		{"/node_modules/e.md/", "", http.StatusInternalServerError},
		{"/notes.txt", "", http.StatusNotFound},
	} {
		opened = nil
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", c.path, nil))
		if rec.Code != c.code || strings.Join(opened, " ") != c.open {
			t.Errorf("%s: %d, opened %q; want %d, %q", c.path, rec.Code, opened, c.code, c.open)
		}
	}
}
