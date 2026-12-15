package quarto

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/carlosprados/mdlive/internal/mdtext"
)

// mdbrand numbers figures, tables, sections and equations with
// pandoc-crossref, whose labels are {#fig:x} and @fig:x; Quarto numbers its
// own, {#fig-x} and @fig-x, and printed the colon form as written, "@fig:x",
// with no number and exit 0. The same source reads the same in both.
var (
	labelRe = regexp.MustCompile(`\{#(fig|tbl|sec|eq):`)
	refRe   = regexp.MustCompile(`(^|[^\w.@])(-?)@(fig|tbl|sec|eq):([\w-]+)`)
	// Quarto prints a reference to nothing as ?@fig-x, in bold.
	unresolvedRe = regexp.MustCompile(`\?@((?:fig|tbl|sec|eq)-[\w-]+)`)
)

// crossrefs writes pandoc-crossref's labels and references in Quarto's
// form, outside code.
func crossrefs(body string) string {
	code := mdtext.Protected(body)
	var b strings.Builder
	last := 0
	type edit struct {
		at, end int
		to      string
	}
	var edits []edit
	for _, m := range labelRe.FindAllStringSubmatchIndex(body, -1) {
		if !mdtext.Inside(code, m[0]) {
			edits = append(edits, edit{m[0], m[1], "{#" + body[m[2]:m[3]] + "-"})
		}
	}
	for _, m := range refRe.FindAllStringSubmatchIndex(body, -1) {
		if !mdtext.Inside(code, m[0]) {
			edits = append(edits, edit{m[0], m[1], body[m[2]:m[3]] + body[m[4]:m[5]] + "@" + body[m[6]:m[7]] + "-" + body[m[8]:m[9]]})
		}
	}
	slices.SortFunc(edits, func(a, b edit) int { return a.at - b.at })
	for _, e := range edits {
		b.WriteString(body[last:e.at])
		b.WriteString(e.to)
		last = e.end
	}
	b.WriteString(body[last:])
	return b.String()
}

// unresolved names each reference on the page that points at no label, as
// the author wrote it, with the line it is on in body (first is the number
// of body's first line).
func unresolved(page, body string, first int) error {
	var lines []string
	seen := map[string]bool{}
	for _, m := range unresolvedRe.FindAllStringSubmatch(page, -1) {
		id := m[1]
		if seen[id] {
			continue
		}
		seen[id] = true
		kind, name, _ := strings.Cut(id, "-")
		written := "@" + id
		at := strings.Index(body, "@"+kind+":"+name)
		if at >= 0 {
			written = "@" + kind + ":" + name
		} else {
			at = strings.Index(body, written)
		}
		where := ""
		if at >= 0 {
			where = fmt.Sprintf("line %d: ", first+strings.Count(body[:at], "\n"))
		}
		lines = append(lines, fmt.Sprintf("%s%s points at no {#%s}", where, written, strings.TrimPrefix(written, "@")))
	}
	if len(lines) == 0 {
		return nil
	}
	return fmt.Errorf("%d reference(s) would print as ?@…, with no number:\n  %s\nFix: label the figure, table, section or equation it means ({#fig:x} after it), or correct the name",
		len(lines), strings.Join(lines, "\n  "))
}

// refWords are the words mdbrand (pandoc-crossref) writes before a number
// in a sentence, and its captions' word. In a sentence they are lower case,
// as the RAE asks ("como muestra la figura 1"), save German nouns; Quarto
// wrote "la Figura 1", so the PDF and the page of one source read
// differently. Quarto's own captions differ too in places (French "Table",
// Portuguese "Seção"), so the caption word is set as well. The words are
// mdbrand's internal/build/refwords.go; a change there is ported here.
var refWords = map[string]refWord{
	"en":    {"figure", "table", "section", "equation", "Figure", "Table"},
	"es":    {"figura", "tabla", "sección", "ecuación", "Figura", "Tabla"},
	"de":    {"Abbildung", "Tabelle", "Abschnitt", "Gleichung", "Abbildung", "Tabelle"},
	"fr":    {"figure", "tableau", "section", "équation", "Figure", "Tableau"},
	"it":    {"figura", "tabella", "sezione", "equazione", "Figura", "Tabella"},
	"pt":    {"figura", "tabela", "secção", "equação", "Figura", "Tabela"},
	"pt-br": {"figura", "tabela", "seção", "equação", "Figura", "Tabela"},
	"ca":    {"figura", "taula", "secció", "equació", "Figura", "Taula"},
	"nl":    {"figuur", "tabel", "sectie", "vergelijking", "Figuur", "Tabel"},
}

type refWord struct{ fig, tbl, sec, eq, figTitle, tblTitle string }

// langWords finds a lang's words as mdbrand does: lower case, "_" as "-",
// the exact tag first (pt-BR), then its base (de-AT → de).
func langWords(lang string) (refWord, bool) {
	tag := strings.ReplaceAll(strings.ToLower(lang), "_", "-")
	if w, ok := refWords[tag]; ok {
		return w, true
	}
	w, ok := refWords[strings.SplitN(tag, "-", 2)[0]]
	return w, ok
}

// refPrefixes is the crossref block that gives Quarto those words, merged
// under the author's own crossref: settings; nil where there is nothing to
// set. A language mdbrand has no words for keeps Quarto's own.
func refPrefixes(meta map[string]any) map[string]any {
	lang, _ := meta["lang"].(string)
	w, ok := langWords(lang)
	if !ok {
		return nil
	}
	out := map[string]any{"fig-prefix": w.fig, "tbl-prefix": w.tbl, "sec-prefix": w.sec, "eq-prefix": w.eq,
		"fig-title": w.figTitle, "tbl-title": w.tblTitle}
	if own, ok := meta["crossref"].(map[string]any); ok {
		for k, v := range own {
			out[k] = v
		}
	}
	return out
}

var eqLabelRe = regexp.MustCompile(`\{#eq[:-]([\w-]+)`)

// deckEquations stops an equation label in a talk: mdbrand numbers nothing
// in a deck, and stops {#eq:x} there, so the same source built as a page and
// not as a PDF. Figure, table and section labels pass, as in mdbrand.
func deckEquations(body string, first int) error {
	code := mdtext.Protected(body)
	var lines []string
	for _, m := range eqLabelRe.FindAllStringSubmatchIndex(body, -1) {
		if mdtext.Inside(code, m[0]) {
			continue
		}
		lines = append(lines, fmt.Sprintf("line %d: {#eq:%s}", first+strings.Count(body[:m[0]], "\n"), body[m[2]:m[3]]))
	}
	if len(lines) == 0 {
		return nil
	}
	return fmt.Errorf("%s labels an equation, and a deck numbers none: it would print beside the formula as written in the PDF. Fix: take the label out and write the formula's reference out (\"the energy equation\"), or build it as a report or note",
		strings.Join(lines, ", "))
}

var bareImageRe = regexp.MustCompile(`!\[\s*\]\([^)]*\)\{#fig[:-]([\w-]+)`)

// uncaptionedImages stops a labelled picture with nothing between its
// brackets. Quarto numbers it all the same, with an empty caption, so the
// page built while mdbrand, whose pandoc-crossref numbers only a captioned
// figure, stopped on the same source. The words are mdbrand's.
func uncaptionedImages(body string, first int) error {
	code := mdtext.Protected(body)
	for _, m := range bareImageRe.FindAllStringSubmatchIndex(body, -1) {
		if mdtext.Inside(code, m[0]) {
			continue
		}
		return fmt.Errorf("line %d: figure #fig:%s has no caption, and only a captioned figure is numbered, so a reference to it leads nowhere. Fix: give it a caption between its brackets, ![Caption](…)",
			first+strings.Count(body[:m[0]], "\n"), body[m[2]:m[3]])
	}
	return nil
}
