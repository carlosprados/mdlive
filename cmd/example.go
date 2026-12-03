package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

// Examples is examples/ from the repository, embedded by main: one directory
// per example, holding <name>.md and whatever it reads beside it.
var Examples fs.FS

// example is one entry of the catalogue: what someone asks for that it
// answers, and what it shows. The order is the order they are listed in.
type example struct {
	name, ask, shows string
}

var catalogue = []example{
	{"informe", "a report page to send as one file or show on a screen",
		"kpi cards, a chart with zoom, a sortable table with a total, a chart with a slider, a d2 diagram"},
	{"datos", "a page quoting numbers kept in YAML, JSON or CSV",
		"{{data…}} in the text and the title, ```table filtered, picked, sorted and totalled, a file linked whole, a chart by name"},
	{"arquitectura", "an architecture page with diagrams",
		"d2 with containers and shapes, a Mermaid sequence and a state diagram, each drawn per theme"},
	{"charla", "a talk to present from the page, same syntax as mdbrand's decks",
		"style: slides, # covers and ## slides, kpi, a chart with a slider, columns, incremental points, a pause, notes, 3D, d2, code stepped line by line"},
	{"superficie", "a 3D figure to rotate",
		"a Plotly surface built from a CSV's rows, a 3D scatter coloured by a column"},
}

func exampleCmd() *cobra.Command {
	var show bool
	c := &cobra.Command{
		Use:   "example [name] [dir]",
		Short: "List the worked examples, or write one out to start from",
		Long: `Worked examples that build as they are, one for each kind of page, carried
inside the binary. Start a page from the nearest one rather than from an empty
file: its front matter is right and commented, and it shows the syntax of
everything it uses.

  mdlive example                    list them, with what each is for
  mdlive example informe            write informe.md and its data/ here
  mdlive example datos ./oferta     write them into ./oferta
  mdlive example superficie --show  print superficie.md without writing anything

Every example says brand: none, so it builds on a machine with no bundle; set
the bundle's name there to brand it. A file that already exists is never
overwritten.`,
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if len(args) == 0 {
				w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
				for _, e := range catalogue {
					fmt.Fprintf(w, "%s\t%s\n\t  %s\n", e.name, e.ask, e.shows)
				}
				if err := w.Flush(); err != nil {
					return err
				}
				fmt.Fprintln(out, "\nmdlive example <name> [dir] writes one out; --show prints it.")
				return nil
			}
			name := args[0]
			if !hasExample(name) {
				return fmt.Errorf("no example %q: the examples are %s", name, strings.Join(exampleNames(), ", "))
			}
			if show {
				raw, err := fs.ReadFile(Examples, path.Join(name, name+".md"))
				if err != nil {
					return err
				}
				_, err = out.Write(raw)
				return err
			}
			dir := "."
			if len(args) == 2 {
				dir = args[1]
			}
			written, err := writeExample(name, dir)
			if err != nil {
				return err
			}
			for _, f := range written {
				fmt.Fprintf(out, "wrote %s\n", f)
			}
			src := filepath.Join(dir, name+".md")
			fmt.Fprintf(out, "  build it with: mdlive build %s\n  or show it:    mdlive serve %s\n", src, src)
			return nil
		},
	}
	c.Flags().BoolVar(&show, "show", false, "print the example's Markdown instead of writing it")
	return c
}

func hasExample(name string) bool {
	for _, e := range catalogue {
		if e.name == name {
			return true
		}
	}
	return false
}

func exampleNames() []string {
	names := make([]string, len(catalogue))
	for i, e := range catalogue {
		names[i] = e.name
	}
	return names
}

// writeExample copies the example's directory into dir. Every target is
// checked before anything is written, so a clash leaves dir as it was.
func writeExample(name, dir string) ([]string, error) {
	var files []string
	err := fs.WalkDir(Examples, name, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, p)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	target := func(p string) string {
		return filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(p, name+"/")))
	}
	for _, p := range files {
		if _, err := os.Stat(target(p)); err == nil {
			return nil, fmt.Errorf("%s already exists: write the example somewhere else (mdlive example %s <dir>)", target(p), name)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	var written []string
	for _, p := range files {
		raw, err := fs.ReadFile(Examples, p)
		if err != nil {
			return written, err
		}
		t := target(p)
		if err := os.MkdirAll(filepath.Dir(t), 0o755); err != nil {
			return written, err
		}
		if err := os.WriteFile(t, raw, 0o644); err != nil {
			return written, err
		}
		written = append(written, t)
	}
	return written, nil
}
