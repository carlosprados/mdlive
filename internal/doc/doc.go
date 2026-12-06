// Package doc splits a Markdown source into its front matter and body, and
// reads the settings mdlive takes from it.
package doc

import (
	"bytes"
	"fmt"
	"os"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/carlosprados/mdlive/internal/data"
)

// Doc is a source file, read.
type Doc struct {
	Path  string
	Meta  map[string]any // the front matter, mdlive's own keys removed
	Body  []byte
	Brand string // mdlive.brand, else mdbrand.brand: one source, both tools
	// Data is mdlive.data, else mdbrand.data: the data roots that replace
	// data/ beside the source.
	Data []data.Root
	// Deck is style: slides under mdlive or mdbrand: the source is a talk,
	// and every slide must fit the screen.
	Deck bool
	// Duration is mdlive.duration, the talk's length in minutes: the
	// speaker's window paces the slides against it. 0 is none. Only under
	// mdlive: mdbrand does not know the key.
	Duration float64
	// Forbid is mdlive.forbid as written: what this page must not name
	// (see internal/forbid). ForbidPDF is mdbrand.forbid: what the PDF of
	// the same source must not name cannot reach its page either.
	Forbid, ForbidPDF any
	// BodyLine is the number of the body's first line in the file.
	BodyLine int
}

// Read loads path.
func Read(path string) (*Doc, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	d := &Doc{Path: path, Meta: map[string]any{}}
	front, body, ok := split(raw)
	d.Body = body
	d.BodyLine = 1 + bytes.Count(raw[:len(raw)-len(body)], []byte("\n"))
	if !ok {
		return d, nil
	}
	if err := yaml.Unmarshal(front, &d.Meta); err != nil {
		return nil, fmt.Errorf("%s: front matter: %w", path, err)
	}
	if d.Meta == nil {
		d.Meta = map[string]any{}
	}
	for _, key := range []string{"mdbrand", "mdlive"} { // mdlive's wins
		if m, ok := d.Meta[key].(map[string]any); ok {
			if b, ok := m["brand"].(string); ok && b != "" {
				d.Brand = b
			}
			if s, ok := m["style"].(string); ok && s != "" {
				d.Deck = s == "slides"
			}
			if v, ok := m["duration"]; ok && key == "mdlive" {
				min, err := minutes(v)
				if err != nil {
					return nil, fmt.Errorf("%s: mdlive.duration: %w", path, err)
				}
				d.Duration = min
			}
			if v, ok := m["forbid"]; ok {
				if key == "mdlive" {
					d.Forbid = v
				} else {
					d.ForbidPDF = v
				}
			}
			if v, ok := m["data"]; ok {
				roots, err := dataRoots(v)
				if err != nil {
					return nil, fmt.Errorf("%s: %s.data: %w", path, key, err)
				}
				d.Data = roots
			}
		}
		delete(d.Meta, key)
	}
	return d, nil
}

// minutes reads a talk's length: a number of minutes, more than none.
func minutes(v any) (float64, error) {
	var f float64
	switch x := v.(type) {
	case int:
		f = float64(x)
	case float64:
		f = x
	default:
		return 0, fmt.Errorf("%v is not a number of minutes. Fix: write the talk's length in minutes, as duration: 20", v)
	}
	if f <= 0 {
		return 0, fmt.Errorf("%v minutes is no talk. Fix: write the talk's length in minutes, as duration: 20", v)
	}
	return f, nil
}

// split separates a leading "---" YAML block from the rest.
func split(raw []byte) (front, body []byte, ok bool) {
	raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	if !bytes.HasPrefix(raw, []byte("---\n")) && !bytes.HasPrefix(raw, []byte("---\r\n")) {
		return nil, raw, false
	}
	rest := raw[bytes.IndexByte(raw, '\n')+1:]
	for i := 0; i < len(rest); {
		j := bytes.IndexByte(rest[i:], '\n')
		line := rest[i:]
		if j >= 0 {
			line = rest[i : i+j]
		}
		if t := bytes.TrimRight(line, "\r \t"); string(t) == "---" || string(t) == "..." {
			end := len(rest)
			if j >= 0 {
				end = i + j + 1
			}
			return rest[:i], rest[end:], true
		}
		if j < 0 {
			break
		}
		i += j + 1
	}
	return nil, raw, false
}

// dataRoots reads mdbrand's data key: a path, or a list whose entries are a
// path or a mapping of names to paths. A named root's namespaces sit under
// its name, so another project's data/ is data.<name>.… without colliding.
func dataRoots(v any) ([]data.Root, error) {
	items, ok := v.([]any)
	if !ok {
		items = []any{v}
	}
	var out []data.Root
	for _, it := range items {
		switch t := it.(type) {
		case string:
			if t != "" {
				out = append(out, data.Root{Path: t})
			}
		case map[string]any:
			names := make([]string, 0, len(t))
			for k := range t {
				names = append(names, k)
			}
			sort.Strings(names) // a map loses YAML's order; roots are found by name anyway
			for _, k := range names {
				p, ok := t[k].(string)
				if !ok {
					return nil, fmt.Errorf("data root %s: expected a path", k)
				}
				out = append(out, data.Root{Name: k, Path: p})
			}
		default:
			return nil, fmt.Errorf("expected a path, or a mapping of a name to a path")
		}
	}
	return out, nil
}
