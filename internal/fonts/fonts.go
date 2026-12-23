// Package fonts puts a page's faces inside it. Left to Quarto, a Google face
// came with every weight and every script, URL-encoded, once per theme: 10 of
// a 15 MB page. mdlive fetches the weights the page sets in the Latin and
// Latin Extended subsets — Spanish, French, German and the euro sign all sit
// there — caches them, and writes one @font-face per file, with its
// unicode-range so the browser loads only what the text uses.
package fonts

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Face is one family and the weights a page sets in it.
type Face struct {
	Family  string
	Weights []int
	Italic  bool
}

// Subsets kept from Google's CSS.
var Subsets = []string{"latin", "latin-ext"}

// A browser's user agent, so Google answers with woff2. Generic on purpose.
const userAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36"

var client = &http.Client{Timeout: 30 * time.Second}

// CSS returns the @font-face rules for faces, each file as a data URI.
func CSS(faces []Face) (string, error) {
	cache, err := cacheDir()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, f := range faces {
		css, err := fetchCached(cache, googleURL(f), ".css")
		one := false
		if err != nil && len(f.Weights) > 0 {
			// A family of one weight (Bebas Neue is 400 only) refuses any
			// other: its one face, then, declared for every weight, so the
			// browser sets the headings in it instead of a faked bold.
			if c, e := fetchCached(cache, googleURL(Face{Family: f.Family}), ".css"); e == nil {
				css, err, one = c, nil, true
			}
		}
		if err != nil {
			return "", fmt.Errorf("font %s: %w", f.Family, err)
		}
		rules, err := parse(string(css))
		if err != nil {
			return "", fmt.Errorf("font %s: %w", f.Family, err)
		}
		if len(rules) == 0 {
			return "", fmt.Errorf("font %s: Google Fonts has no %s subset of it", f.Family, strings.Join(Subsets, " or "))
		}
		for _, r := range merge(rules) {
			if one {
				r.weight = "100 900"
			}
			woff, err := fetchCached(cache, r.src, ".woff2")
			if err != nil {
				return "", fmt.Errorf("font %s: %w", f.Family, err)
			}
			fmt.Fprintf(&b, "@font-face{font-family:'%s';font-style:%s;font-weight:%s;font-display:swap;"+
				"src:url(data:font/woff2;base64,%s) format('woff2');unicode-range:%s}\n",
				f.Family, r.style, r.weight, base64.StdEncoding.EncodeToString(woff), r.unicodeRange)
		}
	}
	return b.String(), nil
}

func googleURL(f Face) string {
	ws := append([]int(nil), f.Weights...)
	sort.Ints(ws)
	var axes []string
	if f.Italic {
		for _, it := range []int{0, 1} {
			for _, w := range ws {
				axes = append(axes, fmt.Sprintf("%d,%d", it, w))
			}
		}
		return "https://fonts.googleapis.com/css2?family=" + url.QueryEscape(f.Family) + ":ital,wght@" + strings.Join(axes, ";") + "&display=swap"
	}
	for _, w := range ws {
		axes = append(axes, fmt.Sprint(w))
	}
	if len(axes) == 0 {
		return "https://fonts.googleapis.com/css2?family=" + url.QueryEscape(f.Family) + "&display=swap"
	}
	return "https://fonts.googleapis.com/css2?family=" + url.QueryEscape(f.Family) + ":wght@" + strings.Join(axes, ";") + "&display=swap"
}

type rule struct{ style, weight, src, unicodeRange string }

var (
	blockRe = regexp.MustCompile(`(?s)/\*\s*([a-z-]+)\s*\*/\s*@font-face\s*\{(.*?)\}`)
	propRe  = regexp.MustCompile(`([a-z-]+)\s*:\s*([^;]+);`)
	srcRe   = regexp.MustCompile(`url\(([^)]+)\)`)
)

// parse keeps Google's blocks for the kept subsets.
func parse(css string) ([]rule, error) {
	keep := map[string]bool{}
	for _, s := range Subsets {
		keep[s] = true
	}
	var out []rule
	for _, m := range blockRe.FindAllStringSubmatch(css, -1) {
		if !keep[m[1]] {
			continue
		}
		var r rule
		for _, p := range propRe.FindAllStringSubmatch(m[2], -1) {
			v := strings.TrimSpace(p[2])
			switch p[1] {
			case "font-style":
				r.style = v
			case "font-weight":
				r.weight = v
			case "unicode-range":
				r.unicodeRange = v
			case "src":
				if s := srcRe.FindStringSubmatch(v); s != nil {
					r.src = strings.Trim(s[1], `'"`)
				}
			}
		}
		if r.src == "" || r.weight == "" {
			return nil, errors.New("Google's CSS changed shape: a @font-face without src or weight")
		}
		out = append(out, r)
	}
	return out, nil
}

// merge folds the rules that share a file into one. A variable face (Inter,
// Montserrat) is one file for every weight, and Google lists it once per
// weight asked for: embedded per rule, the page carried it three times.
func merge(rules []rule) []rule {
	var out []rule
	at := map[string]int{}
	for _, r := range rules {
		k := r.style + "\x00" + r.src
		i, ok := at[k]
		if !ok {
			at[k] = len(out)
			out = append(out, r)
			continue
		}
		lo, hi := weightRange(out[i].weight)
		w, _ := weightRange(r.weight)
		lo, hi = min(lo, w), max(hi, w)
		out[i].weight = fmt.Sprintf("%d %d", lo, hi)
	}
	return out
}

func weightRange(s string) (lo, hi int) {
	if n, _ := fmt.Sscanf(s, "%d %d", &lo, &hi); n == 2 {
		return lo, hi
	}
	_, _ = fmt.Sscanf(s, "%d", &lo)
	return lo, lo
}

func cacheDir() (string, error) {
	d, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("no cache directory for fonts: %w", err)
	}
	d = filepath.Join(d, "mdlive", "fonts")
	return d, os.MkdirAll(d, 0o755)
}

// fetchCached returns the body at u, from the cache when it is there: a page
// builds offline once its faces have been fetched.
func fetchCached(cache, u, ext string) ([]byte, error) {
	sum := sha256.Sum256([]byte(u))
	p := filepath.Join(cache, hex.EncodeToString(sum[:12])+ext)
	if b, err := os.ReadFile(p); err == nil {
		return b, nil
	}
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching it needs the network once, then it is cached in %s: %w", cache, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s (is the family's name as Google Fonts spells it?)", u, resp.Status)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return nil, err
	}
	return b, os.Rename(tmp, p)
}
