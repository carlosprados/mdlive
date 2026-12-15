package blocks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlosprados/mdlive/internal/data"
)

// rows is a Data of fixed records, the way a data file reads.
type rows map[string][]map[string]any

func (r rows) Records(name, _ string) ([]map[string]any, error) {
	if recs, ok := r[name]; ok {
		return recs, nil
	}
	return nil, fmt.Errorf("no data %q", name)
}

func (rows) Lookup(string) (data.Value, error) { return data.Value{}, fmt.Errorf("no lookups") }

// A surface from rows: each axis sorted as numbers (10 after 9, not after 1),
// z laid out as z[y][x], and a blank cell a hole Plotly leaves open.
func TestPlotSurfaceGrid(t *testing.T) {
	var recs []map[string]any
	for _, y := range []float64{20, 0, 10} {
		for _, x := range []float64{10, 9, 1} {
			var z any = x*100 + y
			if x == 9 && y == 10 {
				z = ""
			}
			recs = append(recs, map[string]any{"x": x, "y": y, "z": z})
		}
	}
	r := &Result{data: rows{"malla": recs}, lang: "es"}
	fig, err := r.plot([]byte("data:\n  - {type: surface, source: malla, x: x, y: y, z: z}\n"), true, block{kind: "3D plot", n: 1})
	if err != nil {
		t.Fatal(err)
	}
	js := fig[strings.Index(fig, `{"config"`):strings.LastIndex(fig, "</script>")]
	var spec struct {
		Data []struct {
			X, Y []float64
			Z    [][]*float64
		}
	}
	if err := json.Unmarshal([]byte(js), &spec); err != nil {
		t.Fatal(err)
	}
	tr := spec.Data[0]
	if fmt.Sprint(tr.X) != "[1 9 10]" || fmt.Sprint(tr.Y) != "[0 10 20]" {
		t.Errorf("axes x=%v y=%v", tr.X, tr.Y)
	}
	if *tr.Z[2][0] != 120 || *tr.Z[0][2] != 1000 || tr.Z[1][1] != nil {
		t.Errorf("z misplaced: %v", tr.Z)
	}
}

func TestPlotStops(t *testing.T) {
	d := rows{
		"malla":    {{"x": 1.0, "y": 1.0, "z": 3.0}, {"x": 2.0, "y": 1.0, "z": 4.0}, {"x": 1.0, "y": 2.0, "z": 5.0}},
		"sensores": {{"x": 1.0, "y": 2.0, "z": 3.0, "t": "alto"}, {"x": 2.0, "y": 3.0, "z": 4.0, "t": 1.0}},
	}
	for src, want := range map[string]string{
		"data:\n  - {type: bar, x: [a], y: [1]}":                                                       `"bar" is not 3D`,
		"data:\n  - {x: [1], y: [1], z: [1]}":                                                          "has no type",
		"data:\n  - {type: surface, source: malla, x: x, y: y, z: zz}":                                 `did you mean "z"`,
		"data:\n  - {type: surface, source: malla, x: x, y: y, z: z}":                                  "no row for x=2, y=2",
		"data:\n  - {type: scatter3d, source: sensores, x: x, y: y, z: t}":                             "must be numbers",
		"data:\n  - {type: scatter3d, x: [1, 2], y: [1, 2], z: [1]}":                                   "z has 1 values",
		"data:\n  - {type: scatter3d, x: x, y: y, z: z}":                                               "needs source:",
		"data:\n  - {type: surface, z: [[1, 2], [3]]}":                                                 "row 2 has 1 values",
		"data:\n  - {type: scatter3d, x: [1], y: [1], z: [1]}\nframes: []":                             `unknown key "frames"`,
		"data:\n  - {type: scatter3d, source: nada, x: x, y: y, z: z}":                                 `no data "nada"`,
		"data:\n  - {type: scatter3d, x: [~, ~], y: [~, ~], z: [~, ~]}":                                "has no values",
		"data:\n  - {type: surface, x: [1, 2, 3], z: [[1, 2], [3, 4]]}":                                "x has 3 values and z is 2×2",
		"data:\n  - {type: scatter3d, x: [1, a], y: [1, 2], z: [1, 2]}":                                "mixes numbers and text",
		"data:\n  - {type: scatter3d, x: [1], y: [1], z: [1]}\nconfig: {showSendToCloud: true}":        "uploads its data",
		"data:\n  - {type: scatter3d, x: [1], y: [1], z: [1]}\nconfig: {plotlyServerURL: 'https://x'}": "where plotly uploads",
	} {
		r := &Result{data: d, lang: "es"}
		_, err := r.plot([]byte(src), true, block{kind: "3D plot", n: 1})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s:\n  err = %v\n  want %q", src, err, want)
		}
	}
	// A colour for every point is a colour, not a column.
	r := &Result{data: d, lang: "es"}
	if _, err := r.plot([]byte("data:\n  - {type: scatter3d, source: sensores, x: x, y: y, z: z, marker: {color: red}}"), true, block{n: 1}); err != nil {
		t.Errorf("marker.color: red: %v", err)
	}
	// plotly.js 4 uploads a figure to its cloud from a toolbar button it
	// shows by default: every plot goes out with it off.
	html, err := r.plot([]byte("data:\n  - {type: scatter3d, x: [1], y: [1], z: [1]}"), true, block{n: 1})
	if err != nil || !strings.Contains(html, `"showSendToCloud":false`) || !strings.Contains(html, `"plotlyServerURL":""`) {
		t.Errorf("cloud upload not off: %v\n%s", err, html)
	}
}

// A fence by either name and a linked file become plots; a link shown as an
// example in a code span stays text.
func TestPlotFenceAndLink(t *testing.T) {
	dir := t.TempDir()
	fig := `{"data": [{"type": "scatter3d", "x": [1, 2], "y": [1, 2], "z": [1, 2]}]}`
	if err := os.WriteFile(filepath.Join(dir, "p.plotly.json"), []byte(fig), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "```plot3d\n" + fig + "\n```\n\n![Sensores](p.plotly.json)\n\nVer `![x](p.plotly.json)`.\n"
	r, err := Expand([]byte(src), dir, "es", nil, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	body := string(r.Body)
	if r.Plots != 2 || strings.Count(body, `data-mdlive-block="plotly"`) != 2 || !strings.Contains(body, "<figcaption>Sensores</figcaption>") {
		t.Errorf("plots = %d:\n%s", r.Plots, body)
	}
	if !strings.Contains(body, "`![x](p.plotly.json)`") {
		t.Errorf("the example in a code span was expanded:\n%s", body)
	}
}
