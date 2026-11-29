package blocks

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// A field the chart plots that its data does not have draws one bar labelled
// "undefined", or no bars at all; a field mixing numbers and text loses the
// text in silence. Both exit 0 in Vega. These are checked on the spec once
// its data is inlined, where every column is known. Ported from mdbrand.

// dataColumns is every column of every dataset the spec carries as values,
// and whether that is all of its data.
func dataColumns(v any) (cols map[string]bool, complete bool) {
	cols, complete = map[string]bool{}, true
	var walk func(any)
	walk = func(v any) {
		switch t := v.(type) {
		case map[string]any:
			for k, c := range t {
				if k == "data" {
					complete = addColumns(c, cols) && complete
				}
				if k == "datasets" {
					if m, ok := c.(map[string]any); ok {
						for _, rows := range m {
							complete = addRows(rows, cols) && complete
						}
					}
					continue
				}
				walk(c)
			}
		case []any:
			for _, c := range t {
				walk(c)
			}
		}
	}
	walk(v)
	return cols, complete
}

func addColumns(data any, cols map[string]bool) bool {
	m, ok := data.(map[string]any)
	if !ok {
		return false
	}
	if vals, ok := m["values"]; ok {
		return addRows(vals, cols)
	}
	_, named := m["name"]
	return named && len(m) == 1
}

func addRows(rows any, cols map[string]bool) bool {
	list, ok := rows.([]any)
	if !ok {
		return false
	}
	for _, r := range list {
		m, ok := r.(map[string]any)
		if !ok {
			return false // values that are not records: [1, 2, 3]
		}
		for k := range m {
			cols[k] = true
		}
	}
	return true
}

// derives reports whether the spec makes fields of its own, so that a field
// outside the data is no typo.
func derives(v any) bool {
	switch t := v.(type) {
	case map[string]any:
		for k, c := range t {
			if k == "values" || k == "datasets" {
				continue
			}
			if k == "transform" || k == "marks" || k == "signals" || derives(c) {
				return true
			}
		}
	case []any:
		for _, c := range t {
			if derives(c) {
				return true
			}
		}
	}
	return false
}

func usedFields(v any, used map[string]bool) {
	switch t := v.(type) {
	case map[string]any:
		for k, c := range t {
			switch {
			case k == "values" || k == "datasets":
			case k == "field":
				if f, ok := c.(string); ok {
					used[f] = true
				}
			default:
				usedFields(c, used)
			}
		}
	case []any:
		for _, c := range t {
			usedFields(c, used)
		}
	}
}

// fieldRoot is a nested field's first step: "a.b" reads column a. An escaped
// dot is part of the name.
func fieldRoot(f string) string {
	var b strings.Builder
	for i := 0; i < len(f); i++ {
		switch {
		case f[i] == '\\' && i+1 < len(f):
			i++
			b.WriteByte(f[i])
		case f[i] == '.' || f[i] == '[':
			return b.String()
		default:
			b.WriteByte(f[i])
		}
	}
	return b.String()
}

// unknownFields is the message for the fields the chart plots that its data
// does not have, or "". Checked only where every column is known and the spec
// derives none of its own.
func unknownFields(spec any) string {
	cols, complete := dataColumns(spec)
	if !complete || len(cols) == 0 || derives(spec) {
		return ""
	}
	used := map[string]bool{}
	usedFields(spec, used)
	var missing []string
	for f := range used {
		if !cols[f] && !cols[fieldRoot(f)] {
			missing = append(missing, f)
		}
	}
	if len(missing) == 0 {
		return ""
	}
	sort.Strings(missing)
	known := sortedKeys(cols)
	var lines []string
	for _, f := range missing {
		line := strconv.Quote(f)
		if near := closest(f, known); near != "" {
			line += fmt.Sprintf(" — did you mean %q?", near)
		}
		lines = append(lines, line)
	}
	return fmt.Sprintf("plots field(s) its data does not have, and would draw them empty or as one bar labelled undefined:\n    %s\n  The data's fields: %s",
		strings.Join(lines, "\n    "), strings.Join(known, ", "))
}

// mixedFields is the message for a field the chart plots that holds numbers
// and text at once, or "": Vega drops what it cannot read as a number and
// draws the rest.
func mixedFields(spec any) string {
	used := map[string]bool{}
	usedFields(spec, used)
	rows := allRows(spec)
	var mixed []string
	for _, field := range sortedKeys(used) {
		nums := 0
		var texts []string
		for _, r := range rows {
			switch t := r[field].(type) {
			case json.Number, float64, int:
				nums++
			case string:
				// A blank cell is no value, not text.
				if strings.TrimSpace(t) != "" && len(texts) < 3 {
					texts = append(texts, strconv.Quote(t))
				}
			}
		}
		if nums > 0 && len(texts) > 0 {
			mixed = append(mixed, fmt.Sprintf("%s: %d number(s) and %s", field, nums, strings.Join(texts, ", ")))
		}
	}
	if len(mixed) == 0 {
		return ""
	}
	return fmt.Sprintf("mixes numbers and text in a field it plots, and Vega would silently drop the text:\n    %s\n  Fix the data: a decimal comma reads as a number only in a file separated by \";\"",
		strings.Join(mixed, "\n    "))
}

func allRows(v any) []map[string]any {
	var out []map[string]any
	var walk func(any)
	walk = func(v any) {
		switch t := v.(type) {
		case map[string]any:
			for k, c := range t {
				if k == "values" {
					if list, ok := c.([]any); ok {
						for _, r := range list {
							if m, ok := r.(map[string]any); ok {
								out = append(out, m)
							}
						}
					}
					continue
				}
				walk(c)
			}
		case []any:
			for _, c := range t {
				walk(c)
			}
		}
	}
	walk(v)
	return out
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// closest is the candidate within two edits of k, if exactly one is nearest.
func closest(k string, known []string) string {
	best, bestD, tie := "", 3, false
	for _, c := range known {
		switch d := distance(k, c); {
		case d < bestD:
			best, bestD, tie = c, d, false
		case d == bestD:
			tie = true
		}
	}
	if tie {
		return ""
	}
	return best
}

func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}
