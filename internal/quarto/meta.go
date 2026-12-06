package quarto

import (
	"encoding/base64"
	"fmt"
	"html"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// headMeta is what a page says about itself to search engines and link
// previews: Quarto writes Open Graph, robots and a favicon only for a
// website project, and mdlive renders a single page, so a page published on
// a site came out with no preview on LinkedIn and asked for /favicon.ico.
// The keys are the front matter's own, top level, where mdbrand reads them
// as pandoc metadata and stops on none of them. Quarto itself already
// writes description.
func headMeta(meta map[string]any, dir, generator string) (string, error) {
	str := func(k string) (string, error) {
		v, ok := meta[k]
		if !ok || v == nil {
			return "", nil
		}
		s, ok := v.(string)
		if !ok {
			return "", fmt.Errorf("%s: %v is not text. Fix: write it as a quoted string", k, v)
		}
		return strings.TrimSpace(s), nil
	}
	var b strings.Builder
	tag := func(attr, name, content string) {
		if content != "" {
			fmt.Fprintf(&b, "<meta %s=\"%s\" content=\"%s\">\n", attr, name, html.EscapeString(content))
		}
	}
	if generator != "" {
		tag("name", "generator", "mdlive "+generator)
	}

	title, err := str("title")
	if err != nil {
		return "", err
	}
	desc, err := str("description")
	if err != nil {
		return "", err
	}
	// canonical-url: true is Quarto's website form, which names no address.
	canon := ""
	if s, ok := meta["canonical-url"].(string); ok {
		canon = strings.TrimSpace(s)
		if !absolute(canon) {
			return "", fmt.Errorf("canonical-url: %q is not an address a preview can name. Fix: write it whole, as https://example.org/talks/this/", canon)
		}
	}
	image, err := str("image")
	if err != nil {
		return "", err
	}
	if image != "" && !absolute(image) {
		// A preview fetches the picture from its own servers: a path means
		// nothing there until it is read against the page's address.
		if canon == "" {
			return "", fmt.Errorf("image: %q is a path, and a link preview needs the picture's whole address. Fix: write it as https://…, or set canonical-url so the path is read against it", image)
		}
		base, _ := url.Parse(canon)
		ref, err := url.Parse(image)
		if err != nil {
			return "", fmt.Errorf("image: %q: %w", image, err)
		}
		image = base.ResolveReference(ref).String()
	}
	if title != "" || desc != "" || image != "" || canon != "" {
		tag("property", "og:type", "website")
		tag("property", "og:title", title)
		tag("property", "og:description", desc)
		tag("property", "og:url", canon)
		tag("property", "og:site_name", siteName(canon))
		tag("property", "og:locale", locale(meta["lang"]))
		tag("property", "og:image", image)
		card := "summary"
		if image != "" {
			card = "summary_large_image"
		}
		tag("name", "twitter:card", card)
	}

	robots, err := str("robots")
	if err != nil {
		return "", err
	}
	tag("name", "robots", robots)

	// data-external: embed-resources fetched the address and put the page
	// published there inside this one, as a data: URI.
	if canon != "" {
		fmt.Fprintf(&b, "<link rel=\"canonical\" href=\"%s\" data-external=\"1\">\n", html.EscapeString(canon))
	}

	icon, err := str("favicon")
	if err != nil {
		return "", err
	}
	if icon != "" {
		href, err := favicon(icon, dir)
		if err != nil {
			return "", err
		}
		// data-external: pandoc's embed-resources would read the site's
		// path from this disk and fail the build, saying nothing.
		ext := ""
		if !strings.HasPrefix(href, "data:") {
			ext = ` data-external="1"`
		}
		fmt.Fprintf(&b, "<link rel=\"icon\" href=\"%s\"%s>\n", html.EscapeString(href), ext)
	}
	return b.String(), nil
}

// siteName is the host the page is published on: a preview shows it above
// the title, and the address is the one name that is always the site's (a
// bundle's display_name is its author, its footer often empty).
func siteName(canon string) string {
	u, err := url.Parse(canon)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}

// locale is lang in Open Graph's spelling, es_ES for es-ES.
func locale(v any) string {
	s, _ := v.(string)
	lang, region, ok := strings.Cut(strings.TrimSpace(strings.ReplaceAll(s, "_", "-")), "-")
	if lang == "" {
		return ""
	}
	if !ok {
		return strings.ToLower(lang)
	}
	return strings.ToLower(lang) + "_" + strings.ToUpper(region)
}

func absolute(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

// favicon is the icon's href. A path from the site's root (/favicon.svg) or
// an address is the site's to serve and is written as it is; a file beside
// the source goes inside the page, which must open from disk whole.
func favicon(v, dir string) (string, error) {
	if strings.HasPrefix(v, "/") || absolute(v) {
		return v, nil
	}
	p := v
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return "", fmt.Errorf("favicon: %q is not a file beside the source. Fix: give the icon's path from the source, or /favicon.svg for the site's own", v)
	}
	typ := mime.TypeByExtension(strings.ToLower(filepath.Ext(p)))
	if i := strings.IndexByte(typ, ';'); i >= 0 {
		typ = typ[:i]
	}
	switch typ {
	case "image/svg+xml", "image/png", "image/x-icon", "image/vnd.microsoft.icon":
	default:
		if strings.EqualFold(filepath.Ext(p), ".ico") {
			typ = "image/x-icon"
			break
		}
		return "", fmt.Errorf("favicon: %q is not an icon a browser shows. Fix: use an .svg, .png or .ico", v)
	}
	return "data:" + typ + ";base64," + base64.StdEncoding.EncodeToString(raw), nil
}
