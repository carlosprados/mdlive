// Package cmd is mdlive's command line; each command's help is its manual.
package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/carlosprados/mdlive/internal/brand"
	"github.com/carlosprados/mdlive/internal/doc"
)

// Version is stamped at build time; an unstamped build is "dev".
var Version = "dev"

type global struct {
	brandsDir string
	brand     string
}

var g global

// Execute runs the command line.
func Execute() {
	if err := root().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "mdlive:", err)
		os.Exit(1)
	}
}

func root() *cobra.Command {
	c := &cobra.Command{
		Use:   "mdlive",
		Short: "Markdown to a branded, interactive HTML page",
		Long: `mdlive turns Markdown into a branded, interactive page: dark by default with
a switch to light, the brand of an mdbrand bundle, and one file that works
opened from disk with no network.

  mdlive build report.md            report.html, self-contained, to send
  mdlive serve report.md            served on this machine, rebuilt on save
  mdlive serve report.md --browser vivaldi
  mdlive example                    worked examples to start a page from
  mdlive doctor                     what it needs, and how to install it
  mdlive skill install              teach an AI agent to drive mdlive

The brand comes from --brand, else the front matter (mdlive: {brand: x}, or
mdbrand: {brand: x}, so one source builds both a PDF and a page), else the
configuration. Bundles are mdbrand's: mdlive reads their colours, logo and
fonts.office, and ignores the keys only mdbrand uses.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       Version,
	}
	c.PersistentFlags().StringVar(&g.brandsDir, "brands-dir", "", "directory holding brand bundles (env MDLIVE_BRANDS_DIR; default: mdlive's, else mdbrand's configuration)")
	c.PersistentFlags().StringVar(&g.brand, "brand", "", "brand bundle, or none; overrides the front matter")
	c.AddCommand(buildCmd(), serveCmd(), exampleCmd(), doctorCmd(), skillCmd())
	return c
}

// config is ~/.config/mdlive/config.yaml.
type config struct {
	BrandsDir string `yaml:"brands_dir"`
	Brand     string `yaml:"brand"`
	Browser   string `yaml:"browser"`
}

func readConfig(path string) config {
	var c config
	if raw, err := os.ReadFile(path); err == nil {
		_ = yaml.Unmarshal(raw, &c)
	}
	return c
}

func configHome() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return d
}

func mdliveConfig() config {
	if h := configHome(); h != "" {
		return readConfig(filepath.Join(h, "mdlive", "config.yaml"))
	}
	return config{}
}

// brandsDir: flag > env > mdlive's configuration > mdbrand's, since the
// bundles are mdbrand's and an owner of both keeps them in one place.
func brandsDir() string {
	for _, d := range []string{g.brandsDir, os.Getenv("MDLIVE_BRANDS_DIR"), mdliveConfig().BrandsDir} {
		if d != "" {
			return expand(d)
		}
	}
	if h := configHome(); h != "" {
		if d := readConfig(filepath.Join(h, "mdbrand", "config.yaml")).BrandsDir; d != "" {
			return expand(d)
		}
		return filepath.Join(h, "mdbrand", "brands")
	}
	return ""
}

// pickBrand: flag > front matter > configuration (mdlive's, else mdbrand's).
func pickBrand(d *doc.Doc) (brand.Brand, error) {
	name := g.brand
	if name == "" {
		name = d.Brand
	}
	if name == "" {
		name = mdliveConfig().Brand
	}
	if name == "" {
		if h := configHome(); h != "" {
			name = readConfig(filepath.Join(h, "mdbrand", "config.yaml")).Brand
		}
	}
	return brand.Load(brandsDir(), expand(name))
}

func expand(p string) string {
	p = os.ExpandEnv(p)
	if strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(h, p[2:])
		}
	}
	return p
}

func sourceArg(args []string) (*doc.Doc, error) {
	if len(args) != 1 {
		return nil, errors.New("give one Markdown file")
	}
	return doc.Read(args[0])
}
