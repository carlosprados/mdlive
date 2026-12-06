package site

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	refRe    = regexp.MustCompile(`(?i)\b(?:src|href|data-background-image)\s*=\s*["']([^"']+)["']`)
	cssURLRe = regexp.MustCompile(`url\(\s*["']?([^"')]+)["']?\s*\)`)
)

// Root is the site directory holding the page at p: the nearest directory
// above it with a _mdlive inside.
func Root(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	for d := filepath.Dir(abs); ; d = filepath.Dir(d) {
		if fi, err := os.Stat(filepath.Join(d, Dir)); err == nil && fi.IsDir() {
			return d, nil
		}
		if d == filepath.Dir(d) {
			return "", fmt.Errorf("%s is under no site: no %s/ in any directory above it. Fix: build it with --site", p, Dir)
		}
	}
}

// Refs is every shared file the page at p uses, relative to its site
// directory (_mdlive/name), faces named by its stylesheets included. A file
// it names that is not there is an error: the page would load without it.
func Refs(p string) ([]string, error) {
	root, err := Root(p)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	names, err := refs(root, raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = Dir + "/" + n
	}
	return out, nil
}

func refs(root string, page []byte) ([]string, error) {
	seen := map[string]bool{}
	var missing []string
	add := func(n string) []byte {
		if seen[n] {
			return nil
		}
		raw, err := os.ReadFile(filepath.Join(root, Dir, n))
		if errors.Is(err, fs.ErrNotExist) {
			missing = append(missing, n)
			return nil
		}
		seen[n] = true
		return raw
	}
	for _, m := range refRe.FindAllSubmatch(page, -1) {
		n := path.Base(string(m[1]))
		if !Shared(n) {
			continue
		}
		css := add(n)
		if strings.HasSuffix(n, ".css") {
			for _, u := range cssURLRe.FindAllSubmatch(css, -1) {
				if f := path.Base(string(u[1])); Shared(f) {
					add(f)
				}
			}
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, fmt.Errorf("names %s, not in %s. Fix: build the page again with --site into this directory", strings.Join(missing, ", "), filepath.Join(root, Dir))
	}
	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, nil
}

// Unused is every shared file in dir/_mdlive that no .html under dir uses.
func Unused(dir string) ([]string, error) {
	used := map[string]bool{}
	err := filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() || !strings.EqualFold(filepath.Ext(p), ".html") {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		names, err := refs(dir, raw)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		for _, n := range names {
			used[n] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	all, err := os.ReadDir(filepath.Join(dir, Dir))
	if err != nil {
		return nil, err
	}
	var unused []string
	for _, e := range all {
		if !e.IsDir() && Shared(e.Name()) && !used[e.Name()] {
			unused = append(unused, e.Name())
		}
	}
	return unused, nil
}
