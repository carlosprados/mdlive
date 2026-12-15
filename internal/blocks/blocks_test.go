package blocks

import (
	"github.com/carlosprados/mdlive/internal/theme"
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
	body := "````markdown\n```vegalite\n{\"mark\": \"bar\"}\n```\n```d2\na -> b\n```\n```mermaid\nflowchart TD\n a --> b\n```\n````\n\nSee `![x](a.vl.json)` and `![y](b.d2)`.\n"
	r, err := Expand([]byte(body), t.TempDir(), "es", nil, nil, nil, false)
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
	r, err := Expand([]byte(body), dir, "es", nil, nil, nil, false)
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

// An Observable cell stops, with options or without; a bare ```ojs is a
// listing, and one inside a longer fence is an example.
func TestObservable(t *testing.T) {
	for _, cell := range []string{"```{ojs}\nx = 1\n```\n", "```{ojs echo=false}\nx = 1\n```\n", "``` {OJS}\nx = 1\n```\n"} {
		_, err := Expand([]byte("## Control\n\n"+cell), t.TempDir(), "es", nil, nil, nil, false)
		if err == nil || !strings.Contains(err.Error(), `ojs cell 1 under "Control"`) || !strings.Contains(err.Error(), "bind") {
			t.Errorf("%q: want a stop naming the cell and the fix, got %v", cell, err)
		}
	}
	for _, body := range []string{"```ojs\nx = 1\n```\n", "````markdown\n```{ojs}\nx = 1\n```\n````\n"} {
		if r, err := Expand([]byte(body), t.TempDir(), "es", nil, nil, nil, false); err != nil || string(r.Body) != body {
			t.Errorf("%q: want it kept as written, got %v", body, err)
		}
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
			_, err := Expand([]byte("## Sección\n\n```vegalite\n"+c.spec+"\n```\n"), dir, "es", nil, nil, nil, false)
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
		_, err := Expand([]byte(c.body), t.TempDir(), c.lang, nil, nil, nil, false)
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

// Every d2 fill must carry the theme's text at 4.5:1, in both themes: the
// dark theme's queue was grey words on grey.
func TestD2ShadesRead(t *testing.T) {
	light, dark, err := theme.Derive(theme.Brand{Primary: "#F68E1B", Text: "#5D6266", Rule: "#C8CCCE", Link: "#1565C0", Accent: "#B35A00"})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []theme.Palette{light, dark} {
		s := d2Shades(p, p.Link)
		for _, k := range []string{"N5", "N6", "N7", "B4", "B5", "B6", "AA4", "AA5", "AB4", "AB5"} {
			if r := theme.Contrast(p.Foreground, s[k]); r < theme.Text {
				t.Errorf("%s ground: text on %s (%s) is %.2f:1", p.Background, k, s[k], r)
			}
		}
	}
}

// A diagram wider than the column is shrunk with its labels; under the floor
// it must stop, naming the downward layout first when it runs sideways.
func TestLegible(t *testing.T) {
	svg := func(w string) string {
		return `<svg class="d2-1 d2-svg" width="` + w + `" height="300"><text style="font-size:16px">a</text><text style="font-size:28px">b</text>`
	}
	b := block{kind: "diagram", n: 1}
	if err := legible(svg("1000"), "a -> b", b, false); err != nil {
		t.Errorf("16 px shrunk to 12.8 px must pass: %v", err)
	}
	err := legible(svg("1545"), "direction: right\na -> b", b, false)
	if err == nil || !strings.Contains(err.Error(), "8.3 px") || !strings.Contains(err.Error(), "1. lay it out downwards") {
		t.Errorf("want a stop at 8.3 px naming direction: down first, got %v", err)
	}
}

func TestMermaidLegible(t *testing.T) {
	b := block{kind: "diagram", n: 1}
	if err := mermaidLegible(`<svg style="max-width: 900px;">`, b); err != nil {
		t.Errorf("16 px shrunk to 14.2 px must pass: %v", err)
	}
	if err := mermaidLegible(`<svg style="max-width: 1400px;">`, b); err == nil || !strings.Contains(err.Error(), "flowchart TD") {
		t.Errorf("want a stop naming flowchart TD, got %v", err)
	}
}

// A typo'd field draws "undefined" and a number column with a stray word
// loses the word, both silently in Vega.
func TestFields(t *testing.T) {
	for name, c := range map[string]struct{ spec, want string }{
		"typo":  {`{"data": {"values": [{"importe": 1}]}, "mark": "bar", "encoding": {"y": {"field": "imprte", "type": "quantitative"}}}`, `did you mean "importe"`},
		"mixed": {`{"data": {"values": [{"v": 1}, {"v": "n/d"}]}, "mark": "bar", "encoding": {"y": {"field": "v", "type": "quantitative"}}}`, `"n/d"`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Expand([]byte("```vegalite\n"+c.spec+"\n```\n"), t.TempDir(), "es", nil, nil, nil, false)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want %q, got %v", c.want, err)
			}
		})
	}
	// A transform makes fields of its own: no typo to call.
	ok := `{"data": {"values": [{"a": 1}]}, "transform": [{"calculate": "datum.a * 2", "as": "b"}], "mark": "bar", "encoding": {"y": {"field": "b", "type": "quantitative"}}}`
	if _, err := Expand([]byte("```vegalite\n"+ok+"\n```\n"), t.TempDir(), "es", nil, nil, nil, false); err != nil {
		t.Errorf("a derived field was refused: %v", err)
	}
}

// A figure printed in the wrong notation reads as another number: 1.250 is
// one thousand two hundred and fifty in Spanish and one and a quarter in
// English.
func TestFormatNumber(t *testing.T) {
	two := 2
	cases := []struct {
		lang   string
		n      float64
		dec    *int
		signed bool
		want   string
	}{
		{"es", 3125, nil, false, "3.125"}, // as mdbrand prints it in the PDF
		{"es", 31250, nil, false, "31.250"},
		{"es", 1250000.5, nil, false, "1.250.000,5"},
		{"es", -0.8, nil, true, "−0,8"},
		{"es", 12.5, &two, true, "+12,50"},
		{"en", 3125, nil, false, "3,125"},
		{"en", 0, nil, true, "0"},
	}
	for _, c := range cases {
		r := &Result{lang: c.lang}
		if got := r.formatNumber(c.n, c.dec, c.signed); got != c.want {
			t.Errorf("%s %v = %q, want %q", c.lang, c.n, got, c.want)
		}
	}
}

// A card prints a figure with the decimals it was written with, as mdbrand
// does in the PDF: YAML alone reads 13.60 as 13.6.
func TestKPIWrittenDigits(t *testing.T) {
	r := &Result{lang: "es"}
	out, err := r.kpi([]byte("- label: A\n  value: 13.60\n  delta: -2.50\n- label: B\n  value: 3125\n  decimals: 1\n"), block{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{">13,60<", "−2,50", ">3.125,0<"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if _, err := r.kpi([]byte("- label: A\n  value: 1\n  decimals: 2.5\n"), block{}); err == nil || !strings.Contains(err.Error(), "decimals 2.5 is not") {
		t.Errorf("decimals 2.5: %v", err)
	}
}

// The check compares background-checked with the name the author wrote;
// the page itself only has the picture embedded, so a name lost here warns
// on every checked slide, and a wrong one silences the wrong picture.
func TestBackgroundName(t *testing.T) {
	for in, want := range map[string]string{
		`## A {background-image="a b.jpg" background-opacity="0.4"}`: `## A {background-image="a b.jpg" background-opacity="0.4" background-name="a b.jpg"}`,
		`## A {background-image='p.png'}`:                            `## A {background-image='p.png' background-name="p.png"}`,
		`## A {.c background-image=p.png}`:                           `## A {.c background-image=p.png background-name="p.png"}`,
		`## A {background-color="#000"}`:                             `## A {background-color="#000"}`,
		`## No attributes`:                                           `## No attributes`,
	} {
		if got := backgroundName(in); got != want {
			t.Errorf("%s:\n got %s\nwant %s", in, got, want)
		}
	}
}
