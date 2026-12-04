package data

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const machines = `
_base: &base {familia: m5, disco: 50}
m5.xlarge:   {<<: *base, cpu: 4, ram: 16, precio: 0.192}
m5.large:    {<<: *base, cpu: 2, ram: 8,  precio: 0.096}
c6i.2xlarge: {familia: c6i, cpu: 8, ram: 16, disco: 100, precio: 0.34}
`

func TestTableRenders(t *testing.T) {
	s, _ := tree(t, map[string]string{"data/maquinas.yaml": machines})
	got, err := s.Table(`
source: maquinas
where: {familia: m5}
columns:
  id: Tipo
  ram: {label: RAM, unit: GiB}
  precio: {label: "€/h", decimals: 3}
sort: ram
caption: Instancias m5
`, "es")
	if err != nil {
		t.Fatal(err)
	}
	// Sorted by RAM, numbers right-aligned by themselves, the unit bound with a
	// no-break space, the price in Spanish notation; _base is not a machine.
	want := "| Tipo | RAM | €/h |\n" +
		"|:----------|-----:|------:|\n" +
		"| m5.large | 8\u00a0GiB | 0,096 |\n" +
		"| m5.xlarge | 16\u00a0GiB | 0,192 |\n" +
		"\n: Instancias m5\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestTableTranspose(t *testing.T) {
	s, _ := tree(t, map[string]string{"data/maquinas.yaml": machines})
	got, err := s.Table("source: maquinas\nrows: [m5.large, c6i.2xlarge]\ncolumns: {id: Tipo, cpu: vCPU}\ntranspose: true", "es")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"| Tipo | m5.large | c6i.2xlarge |", "| vCPU | 2 | 8 |"} {
		if !strings.Contains(got, want) {
			t.Errorf("lacks %q:\n%s", want, got)
		}
	}
}

func TestTableRefuses(t *testing.T) {
	s, _ := tree(t, map[string]string{
		"data/maquinas.yaml": machines,
		"data/raro.yaml":     "a: {x: 1}\nb: {y: 2}\n",
		"data/texto.yaml":    "a: {precio: consultar}\n",
	})
	for spec, want := range map[string]string{
		"source: maquinas\nrows: [m5.largo]":                  "the ids are m5.xlarge, m5.large, c6i.2xlarge",
		"source: maquinas\nwhere: {famila: m5}":               `no field "famila"`,
		"source: maquinas\nwhere: {familia: t3}":              "the table would be empty",
		"source: maquinas\nrows: [m5.large]\nwhere: {cpu: 2}": "keep one",
		"source: maquinas\nsortt: ram":                        `unknown key "sortt"`,
		"source: maquinas\ncolumns: {ram: {unidad: GiB}}":     `unknown key "unidad"`,
		"source: raro\ncolumns: [x]":                          `no field "x" (write x: ~`,
		"source: texto\ncolumns: {precio: {decimals: 2}}":     `not a number`,
		"source: maquinas[m5.large].cpu":                      "a single value, not a table",
	} {
		_, err := s.Table(spec, "es")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", spec, err, want)
		}
	}
}

// A decimal comma is a number only where the document writes one: accepting it
// everywhere would read an English 1,234 as one point two three four.
func TestParseNumber(t *testing.T) {
	for _, tc := range []struct {
		in, dec string
		ok      bool
	}{
		{"0,085", ",", true},
		{"0,085", ".", false},
		{"1,234", ".", false},
		{"1.234,5", ",", false}, // thousands marks are never data
		{"0.192", ",", true},
		{"1e3", ".", true},
		{"1/3", ".", false},
	} {
		if _, ok := parseNumber(tc.in, tc.dec); ok != tc.ok {
			t.Errorf("parseNumber(%q, %q) = %v, want %v", tc.in, tc.dec, ok, tc.ok)
		}
	}
}

func TestFormatDecimal(t *testing.T) {
	for _, tc := range []struct {
		in, lang, want string
		d              int
	}{
		{"1234.5", "es", "1.234,50", 2},
		{"0.125", "es", "0,13", 2}, // exact half, away from zero: a float says 0.12
		{"0.125", "en", "0.13", 2},
		{"-0.001", "es", "0,00", 2},
		{"1234567", "en", "1,234,567", 0},
	} {
		r, _ := parseNumber(tc.in, ".")
		if got := formatDecimal(r, tc.d, tc.lang); got != tc.want {
			t.Errorf("formatDecimal(%s, %d, %s) = %q, want %q", tc.in, tc.d, tc.lang, got, tc.want)
		}
	}
}

func TestTableSortCollates(t *testing.T) {
	s, _ := tree(t, map[string]string{"data/sedes.csv": "ciudad,n\nZamora,1\nÁvila,2\nburgos,3\n"})
	got, err := s.Table("source: sedes\nsort: ciudad\ncolumns: [ciudad]", "es")
	if err != nil {
		t.Fatal(err)
	}
	a, b, z := strings.Index(got, "Ávila"), strings.Index(got, "burgos"), strings.Index(got, "Zamora")
	if !(a < b && b < z) {
		t.Errorf("want Ávila, burgos, Zamora — byte order puts Á after Z:\n%s", got)
	}
}

func TestTablesScanner(t *testing.T) {
	s, _ := tree(t, map[string]string{"data/maquinas.yaml": machines, "data/sedes.csv": "ciudad\nSoria\n"})
	doc := "Intro.\n\n```table\nsource: maquinas\ncolumns: [id]\n```\n\n" +
		"````markdown\n```table\nsource: nada\n```\n````\n\n" +
		"![Sedes](data/sedes.csv)\n"
	got, err := s.Tables(doc, "es")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "| m5.large |") || !strings.Contains(got, "| Soria |") || !strings.Contains(got, ": Sedes") {
		t.Errorf("tables not rendered:\n%s", got)
	}
	if !strings.Contains(got, "```table\nsource: nada\n```") {
		t.Errorf("a table fence shown inside a code block was expanded:\n%s", got)
	}
	if _, err := s.Tables("Ver ![Sedes](data/sedes.csv) aquí.", "es"); err == nil || !strings.Contains(err.Error(), "its own line") {
		t.Errorf("a table link inside a sentence: err = %v", err)
	}
}

func TestTableTotals(t *testing.T) {
	s, _ := tree(t, map[string]string{
		"data/maquinas.yaml": machines,
		"data/sedes.csv":     "sede;coste\nZamora;1250,5\nÁvila;2100\nBurgos;1875,25\n",
		"data/cuotas.yaml":   "a: {n: 0.1}\nb: {n: 0.2}\nc: {n: ~}\n",
	})
	got, err := s.Table("source: maquinas\ncolumns: {id: Tipo, ram: {label: RAM, unit: GiB}, precio: {label: €/h, decimals: 3}}\ntotal: [ram, precio]", "es")
	if err != nil {
		t.Fatal(err)
	}
	// 16+8+16 GiB, and 0.192+0.096+0.34 exactly: a float sum is 0.6280000000000001.
	if !strings.Contains(got, "| **Total** | 40 GiB | 0,628 |") {
		t.Errorf("total row:\n%s", got)
	}
	// No decimals declared: as many places as the longest value, and the
	// data's own decimal comma.
	got, err = s.Table("source: sedes\ntotal: coste", "es")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "| **Total** | 5225,75 |") {
		t.Errorf("total of a Spanish CSV:\n%s", got)
	}
	// Transposed, the total is the last column.
	got, err = s.Table("source: maquinas\ncolumns: {id: Tipo, cpu: vCPU}\ntotal: cpu\ntranspose: true", "es")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "| Tipo | m5.xlarge | m5.large | c6i.2xlarge | **Total** |") || !strings.Contains(got, "| vCPU | 4 | 2 | 8 | 14 |") {
		t.Errorf("transposed total:\n%s", got)
	}
	for spec, want := range map[string]string{
		"source: cuotas\ntotal: n":                                 "has no n, so the total would leave it out",
		"source: maquinas\ncolumns: [id, cpu]\ntotal: ram":         `"ram" is not one of the table's columns`,
		"source: maquinas\ncolumns: [cpu, ram]\ntotal: cpu":        "first column",
		"source: maquinas\ncolumns: [id, familia]\ntotal: familia": `"m5", not a number`,
	} {
		if _, err := s.Table(spec, "es"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", spec, err, want)
		}
	}
}

// A chart reads the same numbers the tables read: the decimal comma of a
// Spanish CSV is a number in a Spanish document and text in an English one.
func TestRecordsTyped(t *testing.T) {
	s, _ := tree(t, map[string]string{"data/sedes.csv": "sede;coste;activa\nZamora;1250,5;true\n"})
	es, err := s.Records("sedes", "es")
	if err != nil {
		t.Fatal(err)
	}
	if es[0]["coste"] != 1250.5 || es[0]["sede"] != "Zamora" {
		t.Errorf("es: %v", es[0])
	}
	en, err := s.Records("sedes", "en")
	if err != nil || en[0]["coste"] != "1250,5" {
		t.Errorf("en: a decimal comma is text, got %#v, %v", en, err)
	}
	// CSV carries no types: "true" stays the string it is.
	if es[0]["activa"] != "true" {
		t.Errorf("activa = %#v", es[0]["activa"])
	}
	// A blank cell stays "", as Vega's own CSV reader has it: a text mark
	// prints nothing for it, where null would print the word null.
	recs, err := FileRecords(writeTemp(t, "e.csv", "partido,etiqueta\nPSOE,121\nBNG,\n"), "es")
	if err != nil || recs[1]["etiqueta"] != "" || recs[0]["etiqueta"] != 121.0 {
		t.Errorf("blank cell: %#v, %v", recs, err)
	}
}

func writeTemp(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// A chart spec's link is a chart, not a table: in mdlive the tables run
// before the charts, and a .vl.json read as data stopped the build.
func TestTablesLeaveChartLinks(t *testing.T) {
	s, _ := tree(t, map[string]string{"data/maquinas.yaml": machines})
	md := "![Latencia](charts/latencia.vl.json)\n\n![Coste](charts/coste.VL.yaml)\n"
	got, err := s.Tables(md, "es")
	if err != nil {
		t.Fatal(err)
	}
	if got != md {
		t.Errorf("chart links changed:\n%s", got)
	}
}

// A number from the data prints with the page's decimal mark wherever it
// lands, as spelled (24.0 is 24,0), with no thousands marks unless a column
// asks: a year or a postcode must read as written. A quoted value is text.
func TestDecimalMarkThousandsDot(t *testing.T) {
	// The same cases as mdbrand's (invariant 13).
	for in, want := range map[string]string{"1.065": "1.065", "-12.500": "-12.500", "0.192": "0,192", "24.0": "24,0", "1065.5": "1065,5", "1.0650": "1,0650"} {
		if got := DecimalMark(in, "es"); got != want {
			t.Errorf("DecimalMark(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDecimalMark(t *testing.T) {
	s, _ := tree(t, map[string]string{
		"data/g.yaml":   "- {id: A, w: 24.0, n: 3125, cp: 28001, v: \"1.10\"}\n- {id: B, w: 11.75, n: 860, cp: 50001, v: \"2.0\"}\n",
		"data/s.csv":    "id,w\nA,12.5\nB,6.1\n",
		"data/one.yaml": "w: 24.0\ny: 2025\nv: \"1.10\"\n",
	})
	s.Lang = "es"
	got, err := s.Table("source: g\ntotal: w", "es")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"| A | 24,0 | 3125 | 28001 | 1.10 |", "| B | 11,75 | 860 | 50001 | 2.0 |", "| **Total** | 35,75 |"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if got, _ := s.Table("source: s", "es"); !strings.Contains(got, "| A | 12,5 |") {
		t.Errorf("a CSV's number keeps its point:\n%s", got)
	}
	if got, _ := s.Table("source: s", "en"); !strings.Contains(got, "| A | 12.5 |") {
		t.Errorf("an English page changed the point:\n%s", got)
	}
	got, err = s.Fill("{{data.one.w}} W en {{data.one.y}}, versión {{data.one.v}}")
	if err != nil {
		t.Fatal(err)
	}
	if got != "24,0 W en 2025, versión 1.10" {
		t.Errorf("prose = %q", got)
	}
}

// A column that writes 1.333.535 or 1,90 says its dots are thousands marks,
// so 1.065 in it is 1065: the total is right and the cells print as written.
// A column that does not say stops a total, a rounding or a sort rather than
// read 1.065 as one point something. A YAML number is YAML's: 1.065 is a
// decimal there. The same cases as mdbrand's TestColumnNotation.
func TestColumnNotation(t *testing.T) {
	s, _ := tree(t, map[string]string{
		"data/ine.csv":  "id;votos;pct\nAlava;1.065;1,90\nBizkaia;1.333.535;12,40\n",
		"data/amb.csv":  "id;votos\nA;1.065\nB;2.100\n",
		"data/yml.yaml": "a: {v: 1.065}\nb: {v: 2.1}\n",
	})
	got, err := s.Table("source: ine\ntotal: [votos, pct]", "es")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"1.065", "1.333.535", "1.334.600", "14,30"} {
		if !strings.Contains(got, w) {
			t.Errorf("grouped column: missing %q in\n%s", w, got)
		}
	}
	for _, spec := range []string{"total: [votos]", "columns: {id: Id, votos: {decimals: 0}}", "sort: votos"} {
		_, err := s.Table("source: amb\n"+spec, "es")
		if err == nil || !strings.Contains(err.Error(), `write it 1065 or 1,065`) {
			t.Errorf("%s over an ambiguous column: got %v", spec, err)
		}
	}
	if _, err := s.Table("source: amb", "es"); err != nil {
		t.Errorf("printing an ambiguous column stopped: %v", err)
	}
	if _, err := s.Table("source: amb\ntotal: [votos]", "en"); err != nil {
		t.Errorf("English reads the dot as decimal and must not stop: %v", err)
	}
	got, err = s.Table("source: yml\ntotal: [v]", "es")
	if err != nil || !strings.Contains(got, "3,165") {
		t.Errorf("a YAML float is a decimal: %v\n%s", err, got)
	}
	recs, err := s.Records("ine", "es")
	if err != nil || recs[0]["votos"] != float64(1065) || recs[1]["votos"] != float64(1333535) {
		t.Errorf("chart rows: %v %v", recs, err)
	}
}
