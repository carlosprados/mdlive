// Package assets holds the JavaScript libraries a page may need, vendored at
// pinned versions. A page never fetches a CDN: a library that loads from one
// is blank offline and exits 0. They are written beside the .qmd and linked by
// relative path, so embed-resources inlines them in build and the server
// serves them in serve.
//
// The versions are mdbrand's own (vega-cli 6.4.0, vega-lite 6.4.3), so one
// spec draws the same in the PDF and on the page. To change one: `just
// vendor`, which fetches the npm tarballs and rewrites SHA256SUMS.
package assets

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed vendor
var files embed.FS

// Dir is where the libraries go, relative to the .qmd.
const Dir = "vendor"

// Vega is the chart stack, in load order: vega-lite reads the vega global
// and vega-embed reads both.
var Vega = []string{
	"vega-6.4.0.min.js",
	"vega-lite-6.4.3.min.js",
	"vega-embed-7.4.0.min.js",
}

// Van is VanJS, wrapped as a classic script that sets window.van (it ships
// only as an ES module): the table component is written in it.
const Van = "van-1.6.2.js"

// Plotly draws the 3D blocks: the gl3d bundle, a third of the full one, as
// 2D charts are Vega's.
const Plotly = "plotly-gl3d-4.3.0.min.js"

// Mermaid draws diagrams at build time, in headless Chrome: it is never
// written into a page, which gets the SVG.
const Mermaid = "mermaid-12.3.0.min.js"

// Read returns a vendored library's source.
func Read(name string) ([]byte, error) {
	return files.ReadFile(Dir + "/" + name)
}

// Write copies the named libraries into work/Dir and returns the <script>
// tags that load them, in the order given.
func Write(work string, names []string) (string, error) {
	if err := os.MkdirAll(filepath.Join(work, Dir), 0o755); err != nil {
		return "", err
	}
	var tags strings.Builder
	for _, n := range names {
		b, err := files.ReadFile(Dir + "/" + n)
		if err != nil {
			return "", fmt.Errorf("assets: %s is not vendored", n)
		}
		if err := os.WriteFile(filepath.Join(work, Dir, n), b, 0o644); err != nil {
			return "", err
		}
		fmt.Fprintf(&tags, "<script src=\"%s/%s\"></script>\n", Dir, n)
	}
	return tags.String(), nil
}
