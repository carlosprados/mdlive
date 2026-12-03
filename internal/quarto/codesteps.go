package quarto

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	// A fence that steps its code line by line on a slide: reveal's
	// code-line-numbers="1-3|5|7-9".
	codeStepsRe = regexp.MustCompile("^\\s*(?:```+|~~~+)\\s*\\{[^}]*code-line-numbers=\"([^\"]*)\"")
	lineRangeRe = regexp.MustCompile(`^\s*(\d+\s*(-\s*\d+\s*)?)?$`)
)

// codeSteps stops on a step that is not a line or a range of them. Quarto
// would render it with every line lit, exit 0, and a filter's error inside
// quarto render does not stop it either, so it is caught here.
func codeSteps(body []byte) error {
	for _, line := range strings.Split(string(body), "\n") {
		m := codeStepsRe.FindStringSubmatch(line)
		if m == nil || m[1] == "true" || m[1] == "false" {
			continue
		}
		for _, g := range strings.Split(m[1], "|") {
			for _, r := range strings.Split(g, ",") {
				if !lineRangeRe.MatchString(r) {
					return fmt.Errorf("a code block's code-line-numbers=%q: %q is not a line or a range. Fix: write the steps as line groups, as 1-3|5|7-9", m[1], r)
				}
			}
		}
	}
	return nil
}
