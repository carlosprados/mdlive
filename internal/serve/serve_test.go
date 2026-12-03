package serve

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A log written beside the source on every rebuild rebuilt the page in a
// loop; only what a page can be made of calls for a rebuild.
func TestIgnored(t *testing.T) {
	for path, want := range map[string]bool{
		"/d/report.md":            false,
		"/d/data/sales.csv":       false,
		"/d/logo.svg":             false,
		"/d/brand.yaml":           false,
		"/d/serve.log":            true,
		"/d/report.html":          true,
		"/d/.report.md.swp":       true,
		"/d/report.md~":           true,
		"/d/4913":                 true,
		"/d/chart.vl.json":        false,
		"/d/notes/draft.markdown": false,
	} {
		if got := ignored(path); got != want {
			t.Errorf("ignored(%s) = %v, want %v", path, got, want)
		}
	}
}

// With --share, another machine gets the page and its media, never the
// source, its data or a hidden file beside it.
func TestShown(t *testing.T) {
	for p, ok := range map[string]bool{
		"/": true, "/index.html": true, "/_mdlive/events": true,
		"/page_files/libs/quarto.js": true, "/foto.jpg": true, "/fonts/inter.woff2": true,
		"/charla.md": false, "/data/ventas.csv": false, "/.env": false,
		"/.git/config": false, "/a/.secret/x.png": false, "/notes.yaml": false,
	} {
		if shown(p) != ok {
			t.Errorf("shown(%q) = %v, want %v", p, !ok, ok)
		}
	}
}

// Only the speaker's machine moves the followers' slides.
func TestLeadOnlyFromThisMachine(t *testing.T) {
	s := &Server{clients: map[chan event]bool{}}
	s.Share()
	body := `{"on":true,"slide":3,"step":1}`
	for addr, want := range map[string]int{"127.0.0.1:5000": http.StatusNoContent, "[::1]:5000": http.StatusNoContent, "192.168.1.20:5000": http.StatusForbidden} {
		r := httptest.NewRequest(http.MethodPost, FollowPath, strings.NewReader(body))
		r.RemoteAddr = addr
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("from %s: %d, want %d", addr, w.Code, want)
		}
	}
	if s.follow != `{"on":true,"slide":3,"step":1}` {
		t.Errorf("follow = %q", s.follow)
	}
}
