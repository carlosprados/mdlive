// Package doc splits a Markdown source into its front matter and body, and
// reads the settings mdlive takes from it.
package doc

import (
	"bytes"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Doc is a source file, read.
type Doc struct {
	Path  string
	Meta  map[string]any // the front matter, mdlive's own keys removed
	Body  []byte
	Brand string // mdlive.brand, else mdbrand.brand: one source, both tools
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
		}
		delete(d.Meta, key)
	}
	return d, nil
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
