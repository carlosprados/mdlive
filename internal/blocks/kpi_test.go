package blocks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlosprados/mdlive/internal/data"
)

// A value quoted in the data is text, printed as written: a year "2021"
// came out as 2,021. Unquoted, it is a figure with the language's marks.
func TestKPIQuotedData(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "data", "facts.yaml"), []byte("since: \"2021\"\nnodes: 3125\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := data.Open(filepath.Join(dir, "page.md"), nil)
	if err != nil {
		t.Fatal(err)
	}
	body := "## Cifras\n\n```kpi\n- label: Since\n  value: data.facts.since\n- label: Nodes\n  value: data.facts.nodes\n```\n"
	r, err := Expand([]byte(body), dir, "en", nil, nil, store, false)
	if err != nil {
		t.Fatal(err)
	}
	out := string(r.Body)
	if !strings.Contains(out, ">2021<") || !strings.Contains(out, ">3,125<") {
		t.Errorf("want 2021 as written and 3,125 grouped:\n%s", out)
	}
}
