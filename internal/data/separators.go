package data

import (
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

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

// thousandsDotRe is a figure written with a thousands dot: 1 to 3 digits
// not starting with 0, a dot, exactly 3 digits. Shared with mdbrand
// (invariant 13).
var thousandsDotRe = regexp.MustCompile(`^[-+]?[1-9]\d{0,2}\.\d{3}$`)

// DecimalMark writes a number from the data as it is spelled there, with
// lang's decimal mark: 24.0 is 24,0 in Spanish, where 24.0 reads as
// twenty-four thousand. It adds no thousands marks: a figure that is not a
// quantity (a year, a postcode, a serial) must read as written, and a table
// column asks for them with decimals. A figure that already carries a
// thousands dot (1.065 votes, as INE's CSVs write them) is left as written:
// with a comma it would print 1,065, another number. Anything else is
// returned as it is.
func DecimalMark(s, lang string) string {
	_, dec := Separators(lang)
	if dec == "." || strings.Count(s, ".") != 1 || strings.ContainsAny(s, "eE") || !plainNumberRe.MatchString(strings.TrimSpace(s)) || thousandsDotRe.MatchString(strings.TrimSpace(s)) {
		return s
	}
	return strings.Replace(s, ".", dec, 1)
}

// unquoted is a scalar the data did not quote: a number in it is a number.
// A quoted one ("1.10", a version) is text, and prints as written.
func unquoted(n *yaml.Node) bool {
	return n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) == 0 && n.Tag != "!md"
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
