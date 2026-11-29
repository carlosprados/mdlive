package serve

import "testing"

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
