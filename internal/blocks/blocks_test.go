package blocks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// An example of a chart — in a longer fence or a code span — is text the
// author shows, and drawing it would replace the example with a chart.
func TestExamplesStayText(t *testing.T) {
	body := "````markdown\n```vegalite\n{\"mark\": \"bar\"}\n```\n````\n\nSee `![x](a.vl.json)`.\n"
	r, err := Expand([]byte(body), t.TempDir(), "es")
	if err != nil {
		t.Fatal(err)
	}
	if r.Charts != 0 || string(r.Body) != body {
		t.Fatalf("an example was expanded (%d charts):\n%s", r.Charts, r.Body)
	}
}

func TestFenceAndLinkBecomeFigures(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "c/x.vl.json", `{"data": {"url": "../d.csv"}, "mark": "bar"}`)
	write(t, dir, "d.csv", "a,b\nx,1\n")
	body := "# Ventas\n\n```vegalite caption=\"Uno\"\n{\"data\": {\"values\": [{\"a\": 1}]}, \"mark\": \"bar\"}\n```\n\nTexto ![Dos](c/x.vl.json) fin.\n"
	r, err := Expand([]byte(body), dir, "es")
	if err != nil {
		t.Fatal(err)
	}
	out := string(r.Body)
	if r.Charts != 2 || strings.Count(out, `data-mdlive-block="vega-lite"`) != 2 {
		t.Fatalf("want 2 charts, got %d:\n%s", r.Charts, out)
	}
	// The link's file and its data file, relative to the spec's own folder.
	if len(r.Refs) != 2 || !strings.Contains(out, `"values":[{"a":"x","b":1}]`) {
		t.Fatalf("data not inlined from the spec's folder: refs %v\n%s", r.Refs, out)
	}
	if !strings.Contains(out, `"width":"container"`) {
		t.Error("a single view was not fitted to the column")
	}
}

func TestDelimited(t *testing.T) {
	rows, err := readDelimited([]byte("\xef\xbb\xbfmes;importe;código\n2026-01;1250,5;007\n2026-02;;x\n"), "csv")
	if err != nil {
		t.Fatal(err)
	}
	r0, r1 := rows[0].(map[string]any), rows[1].(map[string]any)
	if r0["mes"] != "2026-01" || r0["importe"].(interface{ String() string }).String() != "1250.5" {
		t.Errorf("BOM, separator or decimal comma misread: %v", r0)
	}
	if r1["importe"] != nil || r1["código"] != "x" {
		t.Errorf("empty cell is not null: %v", r1)
	}
}

func TestStops(t *testing.T) {
	for name, c := range map[string]struct{ spec, csv, want string }{
		"remote":  {`{"data": {"url": "https://x.org/d.csv"}, "mark": "bar"}`, "", "remote"},
		"missing": {`{"data": {"url": "nope.csv"}, "mark": "bar"}`, "", "does not exist"},
		"ragged":  {`{"data": {"url": "d.csv"}, "mark": "bar"}`, "a,b\n1,2,3\n", "row 2"},
		"latin1":  {`{"data": {"url": "d.csv"}, "mark": "bar"}`, "a\nEspa\xf1a\n", "UTF-8"},
		"empty":   {`{"data": {"url": "d.csv"}, "mark": "bar"}`, "a,b\n", "no rows"},
		"json":    {`{"mark": "bar",}`, "", "not valid JSON"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if c.csv != "" {
				write(t, dir, "d.csv", c.csv)
			}
			_, err := Expand([]byte("## Sección\n\n```vegalite\n"+c.spec+"\n```\n"), dir, "es")
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), `under "Sección"`) {
				t.Fatalf("want an error naming the block and %q, got %v", c.want, err)
			}
		})
	}
}

// A dated chart in a language with no month names would print English ones
// on the page; one without dates, or in a language with a table, must pass.
func TestTimeless(t *testing.T) {
	dated := "## S\n\n```vegalite\n{\"data\": {\"values\": [{\"d\": \"2026-01-01\"}]}, \"mark\": \"point\", \"encoding\": {\"x\": {\"field\": \"d\", \"type\": \"temporal\"}}}\n```\n"
	plain := "```vegalite\n{\"data\": {\"values\": [{\"n\": 1}]}, \"mark\": \"bar\"}\n```\n"
	for _, c := range []struct {
		body, lang string
		stops      bool
	}{{dated, "gl", true}, {dated, "es", false}, {dated, "fr-FR", false}, {dated, "en", false}, {plain, "gl", false}} {
		_, err := Expand([]byte(c.body), t.TempDir(), c.lang)
		if (err != nil) != c.stops {
			t.Errorf("lang %q: stops=%v, err %v", c.lang, c.stops, err)
		}
	}
}

func TestLocaleConfig(t *testing.T) {
	es := localeConfig("es-ES")["locale"].(map[string]any)
	n := es["number"].(map[string]any)
	if n["thousands"] != "." || n["decimal"] != "," || es["time"] == nil {
		t.Errorf("Spanish locale wrong: %v", es)
	}
	if len(localeConfig("en")) != 0 {
		t.Error("English must keep Vega's own formats")
	}
}
