package quarto

import (
	"strings"
	"testing"
)

// The colon form printed as written, with no number: every place it can
// appear must be rewritten, and nothing else.
func TestCrossrefs(t *testing.T) {
	in := "Ver @fig:caja, [@tbl:datos; @sec:intro] y -@eq:masa.\n\n![Caja](c.svg){#fig:caja width=50%}\n\n: Datos {#tbl:datos}\n\n" +
		"Escribe a ana@fig:x.com o cita @smith2020.\n\n```md\n![x](y.png){#fig:dentro} y @fig:dentro\n```\n\nY `@fig:codigo`.\n"
	want := "Ver @fig-caja, [@tbl-datos; @sec-intro] y -@eq-masa.\n\n![Caja](c.svg){#fig-caja width=50%}\n\n: Datos {#tbl-datos}\n\n" +
		"Escribe a ana@fig:x.com o cita @smith2020.\n\n```md\n![x](y.png){#fig:dentro} y @fig:dentro\n```\n\nY `@fig:codigo`.\n"
	if got := crossrefs(in); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestUnresolved(t *testing.T) {
	body := "Uno.\n\nVer @fig:nada y @tbl-otra.\n"
	err := unresolved(`<p>Ver <strong>?@fig-nada</strong> y <strong>?@tbl-otra</strong></p>`, body, 7)
	if err == nil || !strings.Contains(err.Error(), "line 9: @fig:nada points at no {#fig:nada}") ||
		!strings.Contains(err.Error(), "line 9: @tbl-otra points at no {#tbl-otra}") {
		t.Errorf("err = %v", err)
	}
	if unresolved(`<p>Figura 1</p>`, body, 1) != nil {
		t.Errorf("a resolved page stopped")
	}
}

// "la Figura 1" on the page and "la figura 1" in the PDF of one source.
func TestRefPrefixes(t *testing.T) {
	p := refPrefixes(map[string]any{"lang": "es-ES"})
	if p["fig-prefix"] != "figura" || p["sec-prefix"] != "sección" {
		t.Errorf("es: %v", p)
	}
	p = refPrefixes(map[string]any{"lang": "es", "crossref": map[string]any{"fig-prefix": "Fig."}})
	if p["fig-prefix"] != "Fig." || p["tbl-prefix"] != "tabla" {
		t.Errorf("author's own: %v", p)
	}
	// The exact tag first, then the base, as mdbrand looks them up.
	if p = refPrefixes(map[string]any{"lang": "pt_BR"}); p["sec-prefix"] != "seção" {
		t.Errorf("pt-BR: %v", p)
	}
	if p = refPrefixes(map[string]any{"lang": "pt-PT"}); p["sec-prefix"] != "secção" {
		t.Errorf("pt-PT: %v", p)
	}
	// Quarto's French caption says "Table"; mdbrand's, "Tableau".
	if p = refPrefixes(map[string]any{"lang": "fr-CA"}); p["tbl-title"] != "Tableau" || p["tbl-prefix"] != "tableau" {
		t.Errorf("fr: %v", p)
	}
	if refPrefixes(map[string]any{"lang": "ja"}) != nil {
		t.Errorf("ja got words mdbrand has none for")
	}
}

// A deck's {#eq:x} builds as a page and stops as a PDF: mdlive stops too,
// by line, and leaves code and the other labels alone.
func TestDeckEquations(t *testing.T) {
	body := "## Uno\n\n$$E = mc^2$$ {#eq:energia}\n\n![x](y.png){#fig:x}\n\n```md\n$$a$$ {#eq:ejemplo}\n```\n"
	err := deckEquations(body, 5)
	if err == nil || !strings.Contains(err.Error(), "line 7: {#eq:energia} labels an equation") || strings.Contains(err.Error(), "ejemplo") {
		t.Errorf("err = %v", err)
	}
	if deckEquations("![x](y.png){#fig:x}\n\n: T {#tbl:t}\n", 1) != nil {
		t.Errorf("figure or table label stopped a deck")
	}
}

// A labelled picture with empty brackets built as a page and stopped as a
// PDF: it stops here by its line; a captioned one and one in code pass.
func TestUncaptionedImages(t *testing.T) {
	body := "Texto.\n\n![Flujo](a.png){#fig:a}\n\n```md\n![](b.png){#fig:b}\n```\n\n![ ](c.png){#fig:c width=50%}\n"
	err := uncaptionedImages(body, 3)
	if err == nil || !strings.Contains(err.Error(), "line 11: figure #fig:c has no caption") {
		t.Errorf("err = %v", err)
	}
	if uncaptionedImages("![Flujo](a.png){#fig:a}\n", 1) != nil {
		t.Errorf("a captioned figure stopped")
	}
}

// «sección 1» where no heading shows a 1: mdbrand stops it, so mdlive does.
func TestUnnumberedSections(t *testing.T) {
	body := "## Intro {#sec:intro}\n\n## Anexo {#sec:anexo .unnumbered}\n\nVer @sec:intro.\n\n`@sec:codigo`\n"
	err := unnumberedSections(map[string]any{}, body, 3)
	if err == nil || !strings.Contains(err.Error(), "line 7: @sec:intro refers to a section, and this document's sections are not numbered") {
		t.Errorf("unnumbered document: %v", err)
	}
	if err := unnumberedSections(map[string]any{"numbersections": true}, body, 3); err != nil {
		t.Errorf("numbered document stopped: %v", err)
	}
	err = unnumberedSections(map[string]any{"number-sections": true}, body+"Y @sec-anexo.\n", 3)
	if err == nil || !strings.Contains(err.Error(), "line 10: @sec:anexo") || !strings.Contains(err.Error(), "kept out of the numbering") {
		t.Errorf("unnumbered heading: %v", err)
	}
	if err := unnumberedSections(map[string]any{"mdbrand": map[string]any{"style": "thesis"}}, body, 3); err != nil {
		t.Errorf("a thesis stopped: %v", err)
	}
}
