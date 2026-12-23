// Package quarto writes what Quarto reads — the page as a .qmd and the brand
// as two brand files, dark and light — and runs it. mdlive owns this side:
// the author writes Markdown, so a Quarto upgrade or a change of engine never
// reaches the document.
package quarto

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/carlosprados/mdlive/internal/assets"
	"github.com/carlosprados/mdlive/internal/brand"
	"github.com/carlosprados/mdlive/internal/doc"
	"github.com/carlosprados/mdlive/internal/fonts"
	"github.com/carlosprados/mdlive/internal/run"
	"github.com/carlosprados/mdlive/internal/theme"
)

// Mode is how the page reaches its reader.
type Mode int

const (
	// Send is one file that works opened from disk, offline.
	Send Mode = iota
	// Serve is a page served by mdlive, with assets beside it.
	Serve
)

// Stem is the name the page is rendered under in the work directory.
const Stem = "page"

// Options are a render's inputs.
type Options struct {
	Doc   *doc.Doc
	Brand brand.Brand
	Mode  Mode
	Work  string // an empty directory, owned by the caller
	// AfterBody is HTML appended to the page, for serve's reload script.
	AfterBody string
	// BeforeBody is HTML at the top of the page, above the logo: a site
	// theme's header.
	BeforeBody string
	// Libraries are vendored scripts the page loads (see package assets),
	// only those its blocks need: the chart stack alone is 830 KB.
	Libraries []string
	// Generator is mdlive's version, said in the page: a committed page
	// tells which mdlive wrote it.
	Generator string
}

// Render writes the project into o.Work and renders it. It returns the path
// of the page.
func Render(o Options) (string, error) {
	light, dark, err := theme.Derive(o.Brand.Colours())
	if err != nil {
		return "", err
	}
	named := Named(o.Brand)
	if err := WordClasses(string(o.Doc.Body), named, o.Doc.BodyLine); err != nil {
		return "", fmt.Errorf("%s: %w", o.Doc.Path, err)
	}
	if err := uncaptionedImages(string(o.Doc.Body), o.Doc.BodyLine); err != nil {
		return "", fmt.Errorf("%s: %w", o.Doc.Path, err)
	}
	if err := unnumberedSections(o.Doc.Meta, string(o.Doc.Body), o.Doc.BodyLine); err != nil {
		return "", fmt.Errorf("%s %w", o.Doc.Path, err)
	}
	if o.Doc.Deck {
		if err := deckEquations(string(o.Doc.Body), o.Doc.BodyLine); err != nil {
			return "", fmt.Errorf("%s: %w", o.Doc.Path, err)
		}
	}
	logo := ""
	if o.Brand.Logo != "" {
		logo = "logo" + filepath.Ext(o.Brand.Logo)
		if err := copyFile(o.Brand.Logo, filepath.Join(o.Work, logo)); err != nil {
			return "", err
		}
	}
	for name, p := range map[string]theme.Palette{"_brand-light.yml": light, "_brand-dark.yml": dark} {
		if err := writeYAML(filepath.Join(o.Work, name), brandFile(o.Brand, p, logo)); err != nil {
			return "", err
		}
	}
	// slides.logo is drawn for the brand's own dark: only on that ground,
	// or on the dark a site theme sets in its place.
	darkLogo := ""
	if o.Brand.Ground != "" && dark.Background == o.Brand.Ground || o.Brand.OwnDark.Ground != "" {
		darkLogo = o.Brand.DarkLogo
	}
	logoTag, err := logoHTML(o.Brand.Logo, darkLogo, dark.Background)
	if err != nil {
		return "", err
	}
	artTag, err := artHTML(o.Brand.Art, o.Brand.Ground)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(o.Work, "before-body.html"), []byte(o.BeforeBody+logoTag+artTag), 0o644); err != nil {
		return "", err
	}
	if o.AfterBody != "" {
		if err := os.WriteFile(filepath.Join(o.Work, "after-body.html"), []byte(o.AfterBody), 0o644); err != nil {
			return "", err
		}
	}
	faces, err := fonts.CSS(pageFaces(o.Brand))
	if err != nil {
		return "", err
	}
	about, err := headMeta(o.Doc.Meta, filepath.Dir(o.Doc.Path), o.Generator)
	if err != nil {
		return "", err
	}
	head := about + "<style>\n" + faces + accents(light, dark) + wordColours(named, light, dark) + ownRules(o.Brand) + "</style>\n"
	if len(o.Libraries) > 0 {
		tags, err := assets.Write(o.Work, o.Libraries)
		if err != nil {
			return "", err
		}
		head += tags
	}
	if err := os.WriteFile(filepath.Join(o.Work, "head.html"), []byte(head), 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(o.Work, "mdlive-pre.lua"), []byte(preFilter), 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(o.Work, "mdlive.lua"), []byte(luaFilter), 0o644); err != nil {
		return "", err
	}
	qmd, err := page(o)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(o.Work, Stem+".qmd"), qmd, 0o644); err != nil {
		return "", err
	}
	if _, err := run.Cmd(o.Work, "quarto", "render", Stem+".qmd", "--to", "html"); err != nil {
		return "", err
	}
	out := filepath.Join(o.Work, Stem+".html")
	if err := finish(out); err != nil {
		return "", err
	}
	rendered, err := os.ReadFile(out)
	if err != nil {
		return "", err
	}
	if err := unresolved(string(rendered), string(o.Doc.Body), o.Doc.BodyLine); err != nil {
		return "", fmt.Errorf("%s: %w", o.Doc.Path, err)
	}
	if o.Mode == Send {
		if err := rebase(out); err != nil {
			return "", err
		}
	}
	return out, nil
}

// page is the .qmd: the author's metadata, then what mdlive decides.
func page(o Options) ([]byte, error) {
	if err := codeSteps(o.Doc.Body); err != nil {
		return nil, fmt.Errorf("%s: %w", o.Doc.Path, err)
	}
	meta := map[string]any{}
	for k, v := range o.Doc.Meta {
		meta[k] = v
	}
	// Quarto takes the default theme from the order of these keys: dark
	// first makes the page open dark, with the switch to light. A yaml map
	// would sort them, so the brand is written by hand below.
	delete(meta, "brand")
	html := map[string]any{
		"embed-resources": o.Mode == Send,
		// Pictures the author links are beside the source, not here.
		"resource-path": []string{".", filepath.Dir(absPath(o.Doc.Path))},
		// Highlighting with a light and a dark variant, both held to
		// contrast: the default drew pale tokens on the dark theme's code.
		"highlight-style": "a11y",
		// Formulas as MathML, which the browser draws itself: Quarto's
		// default loads MathJax from a CDN as the page opens, so offline
		// a formula was its TeX source, and KaTeX would put 600 KB of
		// script and faces in every page that has one.
		"html-math-method": "mathml",
		// The faces, once, whatever the theme (see package fonts), and the
		// libraries the blocks need.
		"include-in-header": "head.html",
		// The logo, above the title: see logo.go.
		"include-before-body": "before-body.html",
	}
	if o.AfterBody != "" {
		html["include-after-body"] = "after-body.html"
	}
	if f, ok := meta["format"].(map[string]any); ok {
		if h, ok := f["html"].(map[string]any); ok {
			for k, v := range h {
				if _, set := html[k]; !set {
					html[k] = v
				}
			}
		}
	}
	meta["format"] = map[string]any{"html": html}
	// mdbrand's documents say numbersections, pandoc's name; Quarto reads
	// only number-sections, and the page came out unnumbered.
	if v, ok := meta["numbersections"]; ok {
		if _, set := meta["number-sections"]; !set {
			meta["number-sections"] = v
		}
		delete(meta, "numbersections")
	}
	// Quarto writes canonical-url as a <link> that embed-resources fetches:
	// the published page (809 KB of the last version of itself) came back
	// inside the new one, and the build needed the network. headMeta writes
	// it, marked external.
	if _, ok := meta["canonical-url"].(string); ok {
		delete(meta, "canonical-url")
	}
	// Quarto parses date and prints "Invalid Date" for anything that is not
	// a date it knows ("29 de noviembre de 2026 (rev. 3)"), exit 0. Such a
	// date is kept aside and put back by a filter that runs after Quarto's.
	if d, ok := meta["date"].(string); ok && !quartoDate(d) {
		meta["mdlive-date"] = d
		delete(meta, "date")
	}
	if p := refPrefixes(meta); p != nil {
		meta["crossref"] = p
	}
	meta["filters"] = append(append([]any{"mdlive-pre.lua"}, filters(meta)...), "mdlive.lua")
	front, err := yaml.Marshal(meta)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("brand:\n  dark: _brand-dark.yml\n  light: _brand-light.yml\n")
	b.Write(front)
	b.WriteString("---\n\n")
	b.WriteString(crossrefs(string(o.Doc.Body)))
	return []byte(b.String()), nil
}

func brandFile(b brand.Brand, p theme.Palette, logo string) map[string]any {
	palette := map[string]any{"rule": p.Rule, "accent": p.Accent}
	for n, c := range b.Named {
		palette[n] = theme.Reach(c, p.Background, theme.Text)
	}
	// The faces are mdlive's own @font-face rules (fonts.html): to the brand
	// they are system faces, so Quarto neither fetches nor embeds them.
	var faces []map[string]any
	seen := map[string]bool{}
	for _, f := range []string{b.Body, b.Display, b.Mono} {
		if f != "" && !seen[f] {
			seen[f] = true
			faces = append(faces, map[string]any{"family": f, "source": "system"})
		}
	}
	out := map[string]any{
		"meta": map[string]any{"name": first(b.DisplayName, b.Name)},
		"color": map[string]any{
			"palette":    palette,
			"foreground": p.Foreground,
			"background": p.Background,
			"primary":    p.Primary,
		},
		"typography": map[string]any{
			"fonts":     faces,
			"base":      b.Body,
			"headings":  map[string]any{"family": b.Display, "weight": 500, "color": p.Heading},
			"monospace": b.Mono,
			"link":      map[string]any{"color": p.Link},
			// Quarto's inline code took a light box in the dark theme too.
			"monospace-inline": map[string]any{
				"color":            p.Code,
				"background-color": p.Surface,
			},
			// And code blocks a light grey box under pale words: 1.6:1.
			"monospace-block": map[string]any{
				"color":            theme.Reach(p.Foreground, p.Surface, theme.Text),
				"background-color": p.Surface,
			},
		},
	}
	if logo != "" {
		out["logo"] = map[string]any{"medium": logo}
	}
	return out
}

// accents puts the brand on the page itself. Quarto colours only links
// from the brand, so a page read as the link colour — Amplía's blue, chosen
// for links on paper — and the orange appeared in the figures alone. The
// marks a reader scans for (section numbers, the title, captions, the
// active entry of the contents, the rule under a section) take the brand's
// word colour: the primary where it reads at 4.5:1 on that theme's ground,
// else the accent, already held to 4.5:1.
func accents(light, dark theme.Palette) string {
	vars := func(p theme.Palette) string {
		words := p.Accent
		if theme.Contrast(p.Primary, p.Background) >= theme.Text {
			words = p.Primary
		}
		// The custom properties a site theme's site.css may use: they hold
		// the colour of the scheme on screen.
		return fmt.Sprintf("--mdlive-brand: %s; --mdlive-brand-rule: %s; --mdlive-muted: %s; --mdlive-quote: %s; "+
			"--mdlive-ground: %s; --mdlive-text: %s; --mdlive-heading: %s; --mdlive-link: %s; --mdlive-accent: %s; "+
			"--mdlive-code: %s; --mdlive-surface: %s; --mdlive-rule: %s;",
			words, theme.Reach(p.Primary, p.Background, theme.Graphics), p.Muted, p.Quote,
			p.Background, p.Foreground, p.Heading, p.Link, p.Accent, p.Code, p.Surface, p.PageRule)
	}
	return fmt.Sprintf(`:root, body.quarto-light { %s color-scheme: light; }
body.quarto-dark { %s color-scheme: dark; }
.header-section-number, #title-block-header .title, caption, figcaption,
.figure-caption, .table-caption { color: var(--mdlive-brand); }
/* A wide formula scrolls on its own on a phone, as a listing does,
   instead of the whole page sideways. */
math[display="block"] { max-width: 100%%; overflow-x: auto; overflow-y: hidden; padding: .4em 0 .8em; }
/* A numbered figure's caption sits centred under it, as a block's own did. */
.quarto-float-caption-bottom { text-align: center; }
#TOC .nav-link.active, nav[role=doc-toc] a.active, #TOC a.active,
.sidebar nav[role=doc-toc] ul > li > a.active,
.sidebar nav[role=doc-toc] ul > li > ul > li > a.active {
  /* Quarto sets the link colour here with !important. */
  color: var(--mdlive-brand) !important; border-left-color: var(--mdlive-brand);
  transition: none;
}
main h2, #title-block-header { border-bottom-color: var(--mdlive-brand-rule); }
/* Quarto also fades these with opacity, under the colour, and eases the
   contents' colour over a switch of theme, so it lagged a theme behind. */
#TOC a, nav[role=doc-toc] a, #toc-title { color: var(--mdlive-muted); transition: none; }
body #title-block-header.quarto-title-block.default .quarto-title-meta-heading { color: var(--mdlive-muted); opacity: 1; }
/* Quarto greys a quote from its own secondary colour, blind to the brand's
   ground: on carlos-blog's dark it read at 3.6:1, beside a bar near white. */
.blockquote, blockquote { color: var(--mdlive-quote); border-left-color: var(--mdlive-brand-rule); }
.mdlive-table { overflow-x: auto; }
`, vars(light), vars(dark))
}

// ownRules draws the page's lines in a site theme's rule, in the schemes
// where it sets one; elsewhere they stay Quarto's, a quieter grey than the
// brand's rule at full. A theme's heading colours the title too: without a
// theme the title is the brand's mark, but a site sets its titles as it
// sets its headings.
func ownRules(b brand.Brand) string {
	var out string
	for _, s := range []struct {
		body string
		own  theme.Own
	}{{"body.quarto-light", b.OwnLight}, {"body.quarto-dark", b.OwnDark}} {
		if s.own.Rule != "" {
			out += fmt.Sprintf("%[1]s hr { border-color: %[2]s; opacity: 1; }\n%[1]s .table > :not(caption) > * > * { border-bottom-color: %[2]s; }\n", s.body, s.own.Rule)
		}
		if s.own.Heading != "" {
			out += fmt.Sprintf("%s #title-block-header .title { color: %s; }\n", s.body, s.own.Heading)
		}
	}
	return out
}

// pageFaces are the weights the page sets: body regular and semibold with
// italics, headings medium and semibold, code regular.
func pageFaces(b brand.Brand) []fonts.Face {
	faces := map[string]*fonts.Face{}
	var order []string
	add := func(family string, italic bool, weights ...int) {
		if family == "" {
			return
		}
		f, ok := faces[family]
		if !ok {
			f = &fonts.Face{Family: family}
			faces[family] = f
			order = append(order, family)
		}
		f.Italic = f.Italic || italic
		for _, w := range weights {
			if !slices.Contains(f.Weights, w) {
				f.Weights = append(f.Weights, w)
			}
		}
	}
	add(b.Body, true, 400, 600)
	add(b.Display, false, 500, 600)
	add(b.Mono, false, 400)
	out := make([]fonts.Face, 0, len(order))
	for _, n := range order {
		out = append(out, *faces[n])
	}
	return out
}

var cssURIRe = regexp.MustCompile(`href="data:text/css,([^"]*)"`)

// rebase rewrites the page's stylesheets from percent-encoded data URIs,
// which embed-resources writes at half again the CSS's size, to base64 at a
// third: the two Bootstrap themes alone were 1.3 MB of a 2.4 MB page. They
// stay <link>s: Quarto's theme switch finds them by that tag.
func rebase(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var bad error
	out := cssURIRe.ReplaceAllFunc(raw, func(m []byte) []byte {
		css, err := url.PathUnescape(string(cssURIRe.FindSubmatch(m)[1]))
		if err != nil {
			bad = err
			return m
		}
		return []byte(`href="data:text/css;base64,` + base64.StdEncoding.EncodeToString([]byte(css)) + `"`)
	})
	if bad != nil {
		return nil // leave the page as Quarto wrote it: larger, still whole
	}
	return os.WriteFile(path, out, 0o644)
}

var isoDateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([T ][0-9:.]+(Z|[+-]\d{2}:?\d{2})?)?$`)

// quartoDate reports whether Quarto parses d as a date.
func quartoDate(d string) bool {
	d = strings.TrimSpace(d)
	return d == "today" || d == "now" || d == "last-modified" || isoDateRe.MatchString(d)
}

// filters is the document's filter list with Quarto's own first, so that a
// filter mdlive adds runs after it.
func filters(meta map[string]any) []any {
	var out []any
	if l, ok := meta["filters"].([]any); ok {
		out = l
	}
	for _, f := range out {
		if f == "quarto" {
			return out
		}
	}
	return append(out, "quarto")
}

// rootScheme carries a link from the site's root across Quarto.
const rootScheme = "mdlive-root:"

// preFilter runs before Quarto's own filters, for what they would drop.
// Code stepped line by line on a slide, reveal's code-line-numbers="1-3|5":
// Quarto keeps only "number the lines" and loses the steps, exit 0. They
// are kept on a box around the block, which the slides step through (a
// step that is not lines stopped before, in codeSteps).
const preFilter = `-- A link from the site's root (/posts/x/) is the site's, never a file
-- here: Quarto read it against its project and wrote ./posts/x/, which from
-- /live/<slug>/ is a 404 (and //host/a lost a slash). It crosses Quarto
-- behind a scheme Quarto leaves alone, and Render puts the slash back.
function Link(l)
  if l.target:sub(1, 1) == "/" then
    l.target = "` + rootScheme + `" .. l.target
    return l
  end
end

function CodeBlock(c)
  local v = c.attributes["code-line-numbers"]
  if v and v ~= "true" and v ~= "false" then
    c.attributes["code-line-numbers"] = nil
    c.classes:insert("number-lines")
    return pandoc.Div({c}, pandoc.Attr("", {"mdlive-lines"}, {{"lines", v}}))
  end
end
`

// luaFilter runs after Quarto's own filters. Meta puts back the date Quarto
// could not parse. Table wraps each table in a box that scrolls sideways: a
// table of four text columns was wider than a phone, and the whole page
// scrolled sideways with it. It also drops the column widths pandoc derives
// from a pipe table's dashes once a row is long: they split the width evenly,
// and a column of codes or dates that cannot wrap overflowed its share.
const luaFilter = `function Meta(m)
  if m["mdlive-date"] then m.date = m["mdlive-date"] end
  return m
end

-- A pause (. . . on its own line, mdbrand's syntax for a deck) printed as
-- three dots on the page; it becomes a mark the slides step through.
function Para(p)
  if pandoc.utils.stringify(p) == ". . ." then
    return pandoc.Div({}, pandoc.Attr("", {"mdlive-pause"}))
  end
end

function Table(t)
  for i, cs in ipairs(t.colspecs) do
    t.colspecs[i] = {cs[1], pandoc.ColWidthDefault}
  end
  return pandoc.Div({t}, pandoc.Attr("", {"mdlive-table"}))
end
`

// finish mends the page Quarto wrote: it puts back the links preFilter
// carried across Quarto, and takes the role pandoc gives a picture off an
// element that only wears one as a background.
func finish(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fixed := strings.ReplaceAll(string(raw), `href="`+rootScheme, `href="`)
	fixed = backgroundRoles(fixed)
	if fixed == string(raw) {
		return nil
	}
	return os.WriteFile(path, []byte(fixed), 0o644)
}

var (
	backgroundTagRe  = regexp.MustCompile(`(?i)<(?:section|div|h[1-6])\b[^>]*\sdata-background-image=[^>]*>`)
	backgroundAttrRe = regexp.MustCompile(`\s+data-background-[a-z-]+="[^"]*"`)
)

// backgroundRoles mends a slide's background. Embedding it, pandoc marks the
// element role="img", and a screen reader read the slide's heading as a
// picture with no name, its words gone. And the heading carries a copy of
// the section's background that nothing reads (the slides and the check
// read the section's): in a page to send, the picture went in twice, 300 KB
// of base64 more.
func backgroundRoles(page string) string {
	return backgroundTagRe.ReplaceAllStringFunc(page, func(tag string) string {
		tag = strings.Replace(tag, ` role="img"`, "", 1)
		if len(tag) > 2 && (tag[1] == 'h' || tag[1] == 'H') {
			tag = backgroundAttrRe.ReplaceAllString(tag, "")
		}
		return tag
	})
}

var quartoVersionRe = regexp.MustCompile(`^(\d+)\.(\d+)`)

// Version is the installed Quarto's version, or an error naming how to
// install it.
func Version() (string, error) {
	if run.Look("quarto") == "" {
		return "", fmt.Errorf("quarto is not installed: https://quarto.org/docs/get-started/")
	}
	out, err := run.Cmd("", "quarto", "--version")
	if err != nil {
		return "", err
	}
	v := strings.TrimSpace(out)
	m := quartoVersionRe.FindStringSubmatch(v)
	if m == nil {
		return v, fmt.Errorf("quarto --version printed %q, not a version", v)
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	if major < 1 || (major == 1 && minor < 7) {
		return v, fmt.Errorf("quarto %s is too old: mdlive needs 1.7 or later, for a brand with a dark theme", v)
	}
	return v, nil
}

func writeYAML(path string, v any) error {
	b, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

func absPath(p string) string {
	a, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return a
}

func first(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}
