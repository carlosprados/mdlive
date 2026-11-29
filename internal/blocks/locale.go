package blocks

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
)

// A chart on a Spanish page printed 2,000 and February: Vega formats in
// English unless the view is given a locale. In the browser config.locale
// reaches it, so the locale travels with each theme's config. The tables
// are mdbrand's (its invariant 20), so a chart reads the same in the PDF.

// separators are the thousands and decimal marks of lang; an unknown
// language gets no thousands mark rather than a wrong one.
func separators(lang string) (thousands, decimal string) {
	switch base(lang) {
	case "en":
		return ",", "."
	case "es", "ca", "gl", "eu", "pt", "it", "de", "nl", "da":
		return ".", ","
	case "fr":
		// A no-break space, as d3's fr-FR has it: a plain one would let a
		// line break inside 10 000.
		return " ", ","
	}
	return "", "."
}

func base(lang string) string {
	return strings.ToLower(strings.SplitN(lang, "-", 2)[0])
}

// numberLocale is the d3-format locale for lang, or nil where Vega's own
// English is right.
func numberLocale(lang string) map[string]any {
	thousands, decimal := separators(lang)
	if base(lang) == "en" || base(lang) == "" {
		return nil
	}
	currency := []string{"", " €"}
	if base(lang) == "da" {
		currency = []string{"", " kr."}
	}
	return map[string]any{"decimal": decimal, "thousands": thousands, "grouping": []int{3}, "currency": currency}
}

//go:embed timelocale/*.json
var timeLocales embed.FS

var spanishTime = map[string]any{
	"dateTime": "%A, %e de %B de %Y, %X", "date": "%d/%m/%Y", "time": "%H:%M:%S",
	"periods":     []string{"AM", "PM"},
	"days":        []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"},
	"shortDays":   []string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"},
	"months":      []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"},
	"shortMonths": []string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"},
}

// timeLocale is the d3-time-format locale for lang, or nil. Month names
// nobody has checked are worse than English ones, so a language without a
// table has none, and a chart of dates in it stops (see timeless).
func timeLocale(lang string) map[string]any {
	if base(lang) == "es" {
		return spanishTime
	}
	raw, err := timeLocales.ReadFile("timelocale/" + base(lang) + ".json")
	if err != nil {
		return nil
	}
	var v map[string]any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	return v
}

// localeConfig is what a theme's config adds for lang.
func localeConfig(lang string) map[string]any {
	c := map[string]any{}
	loc := map[string]any{}
	if n := numberLocale(lang); n != nil {
		loc["number"] = n
	}
	if t := timeLocale(lang); t != nil {
		loc["time"] = t
		// Vega-Lite's default, "%b %d, %Y", is English word order.
		c["timeFormat"] = "%e %b %Y"
		if base(lang) == "de" {
			c["timeFormat"] = "%e. %b %Y"
		}
	}
	if len(loc) > 0 {
		c["locale"] = loc
	}
	return c
}

// timeless refuses a chart of dates in a language with no month names here:
// Vega would print Jan and Monday on a page in Galician, exit 0.
func timeless(spec any, lang string, b block) error {
	if base(lang) == "" || base(lang) == "en" || timeLocale(lang) != nil || !usesTime(spec) {
		return nil
	}
	return fmt.Errorf(`%s has dates, and mdlive has no month or day names in %q: Vega would
  print them in English. Write the axis yourself (labelExpr, or a nominal
  field holding the names), or ask for the language at
  https://github.com/carlosprados/mdlive/issues`, b, lang)
}

// usesTime reports whether a spec has a temporal field or a time unit.
func usesTime(v any) bool {
	switch t := v.(type) {
	case map[string]any:
		for k, c := range t {
			if k == "values" || k == "datasets" {
				continue
			}
			if k == "timeUnit" || k == "type" && c == "temporal" || usesTime(c) {
				return true
			}
		}
	case []any:
		for _, c := range t {
			if usesTime(c) {
				return true
			}
		}
	}
	return false
}
