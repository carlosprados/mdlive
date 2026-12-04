package blocks

import (
	"regexp"
	"strings"
)

var dateOnlyRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// localDates writes a bare date in a temporal field, 2026-01-01, as local
// midnight, 2026-01-01T00:00. JavaScript reads the bare form as UTC
// midnight, while Vega draws its ticks, labels and tooltips in local time:
// in Madrid January began at 01:00 and its tick fell before the domain, so
// the axis started at February; west of Greenwich every date showed as the
// day before. A chart that asks for UTC (a utc time unit or scale) is left
// as it is, and so is a field the spec parses itself.
func localDates(spec any) {
	fields, parsed := map[string]bool{}, map[string]bool{}
	if !temporalFields(spec, fields, parsed) {
		return
	}
	for f := range parsed {
		delete(fields, f)
	}
	if len(fields) == 0 {
		return
	}
	eachRows(spec, func(rows []any) {
		for f := range fields {
			if !allDates(rows, f) {
				continue
			}
			for _, r := range rows {
				if m, ok := r.(map[string]any); ok {
					if s, ok := m[f].(string); ok {
						m[f] = s + "T00:00"
					}
				}
			}
		}
	})
}

// temporalFields collects the fields the spec reads as time and those it
// parses itself; it reports false when the chart works in UTC.
func temporalFields(v any, fields, parsed map[string]bool) bool {
	switch t := v.(type) {
	case map[string]any:
		if f, ok := t["field"].(string); ok && (t["type"] == "temporal" || t["timeUnit"] != nil) {
			fields[f] = true
		}
		if utc(t["timeUnit"]) {
			return false
		}
		if s, ok := t["scale"].(map[string]any); ok && s["type"] == "utc" {
			return false
		}
		if fm, ok := t["format"].(map[string]any); ok {
			if p, ok := fm["parse"].(map[string]any); ok {
				for f := range p {
					parsed[f] = true
				}
			}
		}
		for k, c := range t {
			if k == "values" || k == "datasets" {
				continue
			}
			if !temporalFields(c, fields, parsed) {
				return false
			}
		}
	case []any:
		for _, c := range t {
			if !temporalFields(c, fields, parsed) {
				return false
			}
		}
	}
	return true
}

func utc(u any) bool {
	switch t := u.(type) {
	case string:
		return strings.HasPrefix(t, "utc")
	case map[string]any:
		unit, _ := t["unit"].(string)
		return t["utc"] == true || strings.HasPrefix(unit, "utc")
	}
	return false
}

// eachRows calls fn with every inline dataset of the spec.
func eachRows(v any, fn func([]any)) {
	switch t := v.(type) {
	case map[string]any:
		for k, c := range t {
			switch k {
			case "values":
				if rows, ok := c.([]any); ok {
					fn(rows)
				}
			case "datasets":
				if m, ok := c.(map[string]any); ok {
					for _, rows := range m {
						if rows, ok := rows.([]any); ok {
							fn(rows)
						}
					}
				}
			default:
				eachRows(c, fn)
			}
		}
	case []any:
		for _, c := range t {
			eachRows(c, fn)
		}
	}
}

// allDates reports whether every value of f in rows is a bare date, and
// there is at least one: a column mixing forms is the author's to fix.
func allDates(rows []any, f string) bool {
	n := 0
	for _, r := range rows {
		m, ok := r.(map[string]any)
		if !ok {
			return false
		}
		v, ok := m[f]
		if !ok || v == nil {
			continue
		}
		s, ok := v.(string)
		if !ok || !dateOnlyRe.MatchString(s) {
			return false
		}
		n++
	}
	return n > 0
}
