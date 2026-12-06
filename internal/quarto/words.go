package quarto

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/carlosprados/mdlive/internal/brand"
	"github.com/carlosprados/mdlive/internal/mdtext"
	"github.com/carlosprados/mdlive/internal/near"
	"github.com/carlosprados/mdlive/internal/theme"
)

// defaultNamed are mdbrand's named colours, which every bundle has: the same
// source colours the same words in the PDF and on the screen.
var defaultNamed = map[string]string{"ok": "#2E7D32", "ko": "#C62828", "muted": "#6B6B6B"}

// Named is every colour a page may print words in by name: mdbrand's three,
// then the bundle's colors.named, which may redefine them.
func Named(b brand.Brand) map[string]string {
	out := maps.Clone(defaultNamed)
	maps.Copy(out, b.Named)
	return out
}

// wordColours colours [words]{.accent} and [words]{.ok}: the span reached
// the page with its class and no rule for it, and printed in the text's
// colour, exit 0. Each colour is moved, in its own hue, until it reads on
// the scheme's ground: a bundle's green for white paper sinks into a dark
// ground.
func wordColours(named map[string]string, light, dark theme.Palette) string {
	names := slices.Sorted(maps.Keys(named))
	vars := func(p theme.Palette) string {
		var b strings.Builder
		fmt.Fprintf(&b, "--mdlive-word-accent: %s;", theme.Reach(p.Accent, p.Background, theme.Text))
		for _, n := range names {
			fmt.Fprintf(&b, " --mdlive-word-%s: %s;", n, theme.Reach(named[n], p.Background, theme.Text))
		}
		return b.String()
	}
	var b strings.Builder
	fmt.Fprintf(&b, ":root, body.quarto-light { %s }\nbody.quarto-dark { %s }\n", vars(light), vars(dark))
	for _, n := range append([]string{"accent"}, names...) {
		fmt.Fprintf(&b, "span.%s { color: var(--mdlive-word-%s); }\n", n, n)
	}
	return b.String()
}

var (
	// spanAttrRe is a span's attributes, [words]{.ok}; divAttrRe a div's
	// fence, ::: {.ok} or ::: ok.
	spanAttrRe = regexp.MustCompile(`\]\{([^{}\n]*)\}`)
	divAttrRe  = regexp.MustCompile(`(?m)^[ \t]*:{3,}[ \t]*(?:\{([^{}\n]*)\}|([A-Za-z][\w-]*))[ \t]*$`)
	classRe    = regexp.MustCompile(`(?:^|\s)\.([A-Za-z][\w-]*)`)
)

// WordClasses stops what would leave coloured words black: a class one slip
// from a colour's name ([Rojo]{.kO}), and a colour on a block (::: {.ok}),
// which colours words, not paragraphs, in the PDF as on the page. A class
// far from every colour is left alone: Quarto and the author's CSS read
// classes of their own. first is the number of body's first line.
func WordClasses(body string, named map[string]string, first int) error {
	colours := append([]string{"accent"}, slices.Sorted(maps.Keys(named))...)
	code := mdtext.Protected(body)
	line := func(at int) int { return first + strings.Count(body[:at], "\n") }
	var lines []string
	seen := map[string]bool{}
	for _, m := range spanAttrRe.FindAllStringSubmatchIndex(body, -1) {
		if mdtext.Inside(code, m[0]) {
			continue
		}
		for _, c := range classRe.FindAllStringSubmatch(body[m[2]:m[3]], -1) {
			if seen[c[1]] {
				continue
			}
			seen[c[1]] = true
			if n := nearColour(c[1], colours); n != "" {
				lines = append(lines, fmt.Sprintf("line %d: .%s — did you mean .%s?", line(m[0]), c[1], n))
			}
		}
	}
	for _, m := range divAttrRe.FindAllStringSubmatchIndex(body, -1) {
		if mdtext.Inside(code, m[0]) {
			continue
		}
		var classes []string
		if m[2] >= 0 {
			for _, c := range classRe.FindAllStringSubmatch(body[m[2]:m[3]], -1) {
				classes = append(classes, c[1])
			}
		} else {
			classes = []string{body[m[4]:m[5]]}
		}
		for _, c := range classes {
			if slices.Contains(colours, c) || nearColour(c, colours) != "" {
				lines = append(lines, fmt.Sprintf("line %d: ::: {.%s} colours a block; a colour is for words. Fix: [words]{.%s} around the phrase", line(m[0]), c, strings.ToLower(c)))
			}
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return fmt.Errorf("%d coloured word(s) would print in the text's colour:\n  %s\nThe colours are .%s; a bundle adds its own under colors.named",
		len(lines), strings.Join(lines, "\n  "), strings.Join(colours, ", ."))
}

// nearColour is the colour a class probably meant. Two edits turn any
// two-letter class into ok or ko, so a short name takes one, and a case
// slip always counts. The same rule as mdbrand's, so a page and its PDF
// stop on the same slips.
func nearColour(class string, colours []string) string {
	if slices.Contains(colours, class) {
		return ""
	}
	lower := strings.ToLower(class)
	if slices.Contains(colours, lower) {
		return lower
	}
	n := near.Closest(lower, colours)
	if n == "" || near.Distance(lower, n) > 1 && utf8.RuneCountInString(n) < 5 {
		return ""
	}
	return n
}
