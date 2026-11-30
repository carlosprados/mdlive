package blocks

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var schemeRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

// inline replaces every "data": {"url": …} in the spec, at any depth (a
// layer or a lookup has its own), with the file's rows as "values". Vega
// would fetch the url when the page opens: from file:// a browser refuses,
// and the chart is blank with no error the reader sees.
func (r *Result) inline(v any, dir string, b block) error {
	switch t := v.(type) {
	case map[string]any:
		for k, child := range t {
			if d, ok := child.(map[string]any); ok && (k == "data" || k == "from") {
				if err := r.inlineData(d, dir, b); err != nil {
					return err
				}
			}
			if err := r.inline(child, dir, b); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range t {
			if err := r.inline(child, dir, b); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *Result) inlineData(d map[string]any, dir string, b block) error {
	if d["data"] != nil { // a lookup's "from" wraps its own "data"
		return nil
	}
	u, ok := d["url"].(string)
	if !ok {
		return r.inlineNamed(d, b)
	}
	if schemeRe.MatchString(u) && !strings.HasPrefix(u, "file:") || strings.HasPrefix(u, "//") {
		return fmt.Errorf("%s: data url %q is remote: the page must open offline, so download it into data/ and point the url at the file", b, u)
	}
	p := strings.TrimPrefix(u, "file://")
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	raw, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s: data file %s does not exist (looked for %s)", b, u, p)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", b, err)
	}
	r.Refs = append(r.Refs, p)
	format, _ := d["format"].(map[string]any)
	kind, _ := format["type"].(string)
	if kind == "" {
		kind = strings.TrimPrefix(strings.ToLower(filepath.Ext(p)), ".")
	}
	var rows []any
	switch kind {
	case "csv", "tsv", "dsv":
		rows, err = readDelimited(raw, kind)
	case "json":
		rows, err = readJSON(raw, format)
	default:
		return fmt.Errorf("%s: data file %s: mdlive reads csv, tsv and json, not %q", b, u, kind)
	}
	if err != nil {
		return fmt.Errorf("%s: data file %s: %w", b, u, err)
	}
	if len(rows) == 0 {
		return fmt.Errorf("%s: data file %s has no rows: the chart would be empty", b, u)
	}
	delete(d, "url")
	d["values"] = rows
	if format != nil {
		// The rows are read already; only a parse hint still applies.
		delete(format, "type")
		delete(format, "property")
		delete(format, "delimiter")
		if len(format) == 0 {
			delete(d, "format")
		}
	}
	return nil
}

func clean(raw []byte) ([]byte, error) {
	raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(raw) {
		return nil, errors.New("is not UTF-8 (Latin-1 from Excel?): save it as \"CSV UTF-8\", or iconv -f latin1 -t utf-8")
	}
	return raw, nil
}

// readDelimited reads a CSV whose separator is guessed from the header: a
// Spanish Excel writes ";", and a comma-split of such a file is one column.
func readDelimited(raw []byte, kind string) ([]any, error) {
	raw, err := clean(raw)
	if err != nil {
		return nil, err
	}
	header, _, _ := strings.Cut(string(raw), "\n")
	sep := ','
	if kind == "tsv" {
		sep = '\t'
	} else {
		best := strings.Count(header, ",")
		for _, c := range []rune{';', '\t'} {
			if n := strings.Count(header, string(c)); n > best {
				sep, best = c, n
			}
		}
	}
	cr := csv.NewReader(bytes.NewReader(raw))
	cr.Comma = sep
	recs, err := cr.ReadAll()
	if err != nil {
		var pe *csv.ParseError
		if errors.As(err, &pe) && errors.Is(pe.Err, csv.ErrFieldCount) {
			return nil, fmt.Errorf("row %d has a different number of fields than the header: a missing or extra %q", pe.Line, sep)
		}
		return nil, err
	}
	if len(recs) < 1 {
		return nil, nil
	}
	cols := recs[0]
	for i, c := range cols {
		cols[i] = strings.TrimSpace(c)
		if cols[i] == "" {
			return nil, fmt.Errorf("column %d has no name in the header", i+1)
		}
	}
	rows := make([]any, 0, len(recs)-1)
	for _, rec := range recs[1:] {
		row := make(map[string]any, len(cols))
		for i, c := range cols {
			row[c] = cell(rec[i], sep == ';')
		}
		rows = append(rows, row)
	}
	return rows, nil
}

var decimalCommaRe = regexp.MustCompile(`^-?\d+,\d+$`)

// cell is a number when it reads as one, so a quantitative axis gets numbers
// and not strings it would plot as NaN; an empty cell is null.
func cell(s string, decimalComma bool) any {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	n := s
	if decimalComma && decimalCommaRe.MatchString(n) {
		n = strings.Replace(n, ",", ".", 1)
	}
	if f, err := strconv.ParseFloat(n, 64); err == nil && !strings.ContainsAny(n, "xXpPiInN_") {
		return json.Number(strconv.FormatFloat(f, 'f', -1, 64))
	}
	return s
}

func readJSON(raw []byte, format map[string]any) ([]any, error) {
	raw, err := clean(raw)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("not valid JSON: %w", err)
	}
	if p, ok := format["property"].(string); ok && p != "" {
		for _, k := range strings.Split(p, ".") {
			m, ok := v.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("format.property %q: %q is not an object", p, k)
			}
			v = m[k]
		}
	}
	rows, ok := v.([]any)
	if !ok {
		return nil, errors.New("is not an array of rows: point format.property at the array")
	}
	return rows, nil
}

// inlineNamed fills a Vega-Lite "data": {"name": …} from the source's data
// files, the rows a ```table of the same name shows: mdbrand's syntax. Left
// as it is, Vega waits for data nobody supplies and draws empty axes. A name
// the spec declares in "datasets" is its own.
func (r *Result) inlineNamed(d map[string]any, b block) error {
	n, ok := d["name"].(string)
	if !ok || r.own[n] {
		return nil
	}
	for _, k := range []string{"values", "sequence", "graticule", "sphere"} {
		if _, ok := d[k]; ok {
			return nil
		}
	}
	if r.data == nil {
		return fmt.Errorf("%s names its data %q, which only the source's data files can supply", b, n)
	}
	recs, err := r.data.Records(n, r.lang)
	if err != nil {
		return fmt.Errorf("%s: %w", b, err)
	}
	if len(recs) == 0 {
		return fmt.Errorf("%s: data %q has no rows: the chart would be empty", b, n)
	}
	rows := make([]any, len(recs))
	for i, rec := range recs {
		rows[i] = rec
	}
	delete(d, "name")
	d["values"] = rows
	return nil
}
