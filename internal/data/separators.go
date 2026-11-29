package data

import "strings"

// Separators are lang's thousands and decimal marks, as mdbrand prints them,
// so a table reads the same in the PDF and on the page. An unknown language
// gets no thousands mark rather than a wrong one.
func Separators(lang string) (thousands, decimal string) {
	switch strings.ToLower(strings.SplitN(lang, "-", 2)[0]) {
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

// group puts sep between every three digits of an unsigned integer's digits.
func group(digits, sep string) string {
	if sep == "" || len(digits) <= 3 {
		return digits
	}
	var b strings.Builder
	for i, c := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteString(sep)
		}
		b.WriteRune(c)
	}
	return b.String()
}
