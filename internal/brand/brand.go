// Package brand reads the part of an mdbrand bundle a page needs: colours,
// logo and the faces a reader can have. It is tolerant on purpose. A bundle
// is shared with mdbrand, which reads page:, slides:, thesis: and the rest,
// and stops on a key it does not know — so mdlive adds none and ignores
// what it does not use. The keys it does read are checked strictly.
package brand

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/carlosprados/mdlive/internal/theme"
)

// Brand is what a page takes from a bundle. Colours are "#RRGGBB".
type Brand struct {
	Name        string
	DisplayName string
	Dir         string // the bundle's directory, absolute; "" for the built-in
	Logo        string // absolute path, or ""
	Primary     string
	Text        string
	Rule        string
	Link        string
	Accent      string
	Named       map[string]string
	// Series is figures.palette: one colour per chart series, in order.
	Series []string
	// Faces from fonts.office: a page, like a .docx, is set on the reader's
	// machine, and those are the bundle's faces a reader can have. A desktop
	// licence (Gotham's) does not cover a web page.
	Body, Display, Mono string
	// Ground is slides.background: the brand's own dark, which mdbrand's
	// decks put behind their cover and sections. The dark page takes it
	// when it is dark (see theme.Derive). "" is none.
	Ground string
	// DarkLogo is slides.logo, absolute: the mark made for Ground.
	DarkLogo string
	// Art is slides.art, absolute: the picture mdbrand bleeds to the right
	// edge of the title and section slides, and the slides here too.
	Art string
	// OwnLight and OwnDark are a site theme's colours (package sitetheme),
	// never the bundle's: a bundle is mdbrand's and has no such key.
	OwnLight, OwnDark theme.Own
}

// Colours is what the palettes are derived from.
func (b Brand) Colours() theme.Brand {
	return theme.Brand{Primary: b.Primary, Text: b.Text, Rule: b.Rule, Link: b.Link, Accent: b.Accent, Ground: b.Ground,
		OwnLight: b.OwnLight, OwnDark: b.OwnDark}
}

// None is the built-in brand, for a page with no bundle.
func None() Brand {
	return Brand{
		Name: "none", Primary: "#2F6DB5", Text: "#2E3338", Rule: "#C8CCCE",
		Link: "#1F5FA8", Accent: "#2F6DB5",
		Body: "Inter", Display: "Inter", Mono: "Roboto Mono",
	}
}

type file struct {
	Name        string `yaml:"name"`
	DisplayName string `yaml:"display_name"`
	Logo        string `yaml:"logo"`
	Colors      struct {
		Primary string            `yaml:"primary"`
		Text    string            `yaml:"text"`
		Rule    string            `yaml:"rule"`
		Link    string            `yaml:"link"`
		Accent  string            `yaml:"accent"`
		Named   map[string]string `yaml:"named"`
	} `yaml:"colors"`
	Figures struct {
		Palette []string `yaml:"palette"`
	} `yaml:"figures"`
	Slides struct {
		Background string `yaml:"background"`
		Logo       string `yaml:"logo"`
		Art        string `yaml:"art"`
	} `yaml:"slides"`
	Fonts struct {
		Office struct {
			Body    string `yaml:"body"`
			Display string `yaml:"display"`
			Mono    string `yaml:"mono"`
		} `yaml:"office"`
	} `yaml:"fonts"`
}

// Load reads the bundle called name under dir, or the bundle at name when it
// is a path to a directory. "" and "none" are the built-in brand.
func Load(dir, name string) (Brand, error) {
	if name == "" || name == "none" {
		return None(), nil
	}
	bdir := name
	if !strings.ContainsRune(name, os.PathSeparator) {
		if dir == "" {
			return Brand{}, fmt.Errorf("brand %q: no brands directory; pass --brands-dir or set brands_dir", name)
		}
		bdir = filepath.Join(dir, name)
	}
	bdir, err := filepath.Abs(bdir)
	if err != nil {
		return Brand{}, err
	}
	raw, err := os.ReadFile(filepath.Join(bdir, "brand.yaml"))
	if errors.Is(err, os.ErrNotExist) {
		return Brand{}, fmt.Errorf("brand %q: no brand.yaml in %s", name, bdir)
	}
	if err != nil {
		return Brand{}, err
	}
	return parse(raw, bdir)
}

func parse(raw []byte, bdir string) (Brand, error) {
	var f file
	if err := yaml.Unmarshal(raw, &f); err != nil {
		return Brand{}, fmt.Errorf("%s: %w", filepath.Join(bdir, "brand.yaml"), err)
	}
	b := None()
	b.Name, b.DisplayName, b.Dir = f.Name, f.DisplayName, bdir
	set := func(dst *string, key, v string) error {
		if v == "" {
			return nil
		}
		c, err := hex(v)
		if err != nil {
			return fmt.Errorf("brand %s: colors.%s: %w", f.Name, key, err)
		}
		*dst = c
		return nil
	}
	for _, c := range []struct {
		dst *string
		key string
		v   string
	}{
		{&b.Primary, "primary", f.Colors.Primary},
		{&b.Text, "text", f.Colors.Text},
		{&b.Rule, "rule", f.Colors.Rule},
		{&b.Link, "link", f.Colors.Link},
	} {
		if err := set(c.dst, c.key, c.v); err != nil {
			return Brand{}, err
		}
	}
	// mdbrand's accent defaults to the primary.
	b.Accent = b.Primary
	if err := set(&b.Accent, "accent", f.Colors.Accent); err != nil {
		return Brand{}, err
	}
	if f.Colors.Link == "" {
		b.Link = b.Primary
	}
	if len(f.Colors.Named) > 0 {
		b.Named = map[string]string{}
		for n, v := range f.Colors.Named {
			c, err := hex(v)
			if err != nil {
				return Brand{}, fmt.Errorf("brand %s: colors.named.%s: %w", f.Name, n, err)
			}
			b.Named[n] = c
		}
	}
	if v := f.Slides.Background; v != "" {
		c, err := hex(v)
		if err != nil {
			return Brand{}, fmt.Errorf("brand %s: slides.background: %w", f.Name, err)
		}
		b.Ground = c
	}
	for i, v := range f.Figures.Palette {
		c, err := hex(v)
		if err != nil {
			return Brand{}, fmt.Errorf("brand %s: figures.palette[%d]: %w", f.Name, i, err)
		}
		b.Series = append(b.Series, c)
	}
	for _, l := range []struct {
		dst      *string
		key, rel string
	}{{&b.Logo, "logo", f.Logo}, {&b.DarkLogo, "slides.logo", f.Slides.Logo}, {&b.Art, "slides.art", f.Slides.Art}} {
		if l.rel == "" {
			continue
		}
		p := l.rel
		if !filepath.IsAbs(p) {
			p = filepath.Join(bdir, p)
		}
		if _, err := os.Stat(p); err != nil {
			return Brand{}, fmt.Errorf("brand %s: %s %s: %w", f.Name, l.key, l.rel, err)
		}
		*l.dst = p
	}
	o := f.Fonts.Office
	if o.Body != "" {
		b.Body, b.Display = o.Body, o.Body
	}
	if o.Display != "" {
		b.Display = o.Display
	}
	if o.Mono != "" {
		b.Mono = o.Mono
	}
	return b, nil
}

// hex accepts mdbrand's RRGGBB, with or without "#".
func hex(v string) (string, error) {
	s := strings.TrimPrefix(strings.TrimSpace(v), "#")
	if len(s) != 6 || strings.Trim(strings.ToUpper(s), "0123456789ABCDEF") != "" {
		return "", fmt.Errorf("%q is not a colour as RRGGBB", v)
	}
	return "#" + strings.ToUpper(s), nil
}
