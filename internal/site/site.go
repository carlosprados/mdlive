// Package site splits a self-contained page into the page and the libraries
// it shares with the other pages of a site, and keeps that directory.
//
// A page to send carries its scripts, styles, faces and pictures inside,
// 2–3 MB each.
// On a site every page would download the same Vega and the same faces
// again; split out under names taken from their content, they are fetched
// once and cached for good, and pages built by different versions of mdlive
// live side by side without overwriting each other's files.
package site

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// Dir is where the shared files live under the site directory.
const Dir = "_mdlive"

// minInline is the size from which an inline script or style is shared: the
// small ones are the page's own (a chart's bootstrap, its config).
const minInline = 4096

var (
	tagRe = regexp.MustCompile(`(?is)<!--.*?-->|<script\b([^>]*)>(.*?)</script\s*>|<style\b([^>]*)>(.*?)</style\s*>|<link\b([^>]*)>|<svg\b[^>]*>|</svg\s*>|<(?:img|section|div|h[1-6])\b([^>]*\bdata:image/[^>]*)>`)
	// attrRe reads one attribute; pandoc quotes every value.
	tagNameRe = regexp.MustCompile(`^<[A-Za-z][A-Za-z0-9]*`)
	attrRe    = regexp.MustCompile(`(?is)([a-z][a-z0-9:-]*)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'>]+)))?`)
	fontRe    = regexp.MustCompile(`(?i)url\(\s*(["']?)(data:(?:font/[a-z0-9.+-]+|application/(?:font-woff2?|x-font-[a-z]+|font-sfnt|vnd\.ms-fontobject))[^"')]*)(["']?)\s*\)`)
	sharedRe  = regexp.MustCompile(`^[0-9a-f]{16}\.(?:js|css|woff2|woff|ttf|otf|eot|jpg|png|gif|webp|avif|svg)$`)
	// pictureExt names a picture by its type; one of another type (a TIFF
	// no browser shows) stays inside.
	pictureExt = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/gif": ".gif",
		"image/webp": ".webp", "image/avif": ".avif", "image/svg+xml": ".svg"}
)

// Split returns page with its libraries taken out, referenced at base (a path
// from the site's root, ending in /), and the files by name.
func Split(page []byte, base string) ([]byte, map[string][]byte, error) {
	files := map[string][]byte{}
	put := func(raw []byte, ext string) string {
		sum := sha256.Sum256(raw)
		name := hex.EncodeToString(sum[:8]) + ext
		files[name] = raw
		return name
	}
	var failed error
	// A <style> inside an inline <svg> stays: a <link> there is an SVG
	// element, never loaded as a stylesheet, and the diagram goes blank.
	inSVG := 0
	out := tagRe.ReplaceAllFunc(page, func(tag []byte) []byte {
		if failed != nil || bytes.HasPrefix(tag, []byte("<!--")) {
			return tag
		}
		switch low := bytes.ToLower(tag); {
		case bytes.HasPrefix(low, []byte("<svg")):
			inSVG++
			return tag
		case bytes.HasPrefix(low, []byte("</svg")):
			inSVG = max(inSVG-1, 0)
			return tag
		}
		m := tagRe.FindSubmatch(tag)
		switch {
		case m[1] != nil || bytes.HasPrefix(bytes.ToLower(tag), []byte("<script")):
			attrs, body := attributes(string(m[1])), m[2]
			if !javascript(attrs) {
				return tag
			}
			if src := attrs.get("src"); strings.HasPrefix(src, "data:") {
				raw, err := decode(src)
				if err != nil {
					failed = fmt.Errorf("a script's data: URI: %w", err)
					return tag
				}
				attrs.set("src", base+put(raw, ".js"))
				return []byte("<script" + attrs.String() + "></script>")
			}
			if attrs.get("src") != "" || len(bytes.TrimSpace(body)) < minInline {
				return tag
			}
			attrs.set("src", base+put(body, ".js"))
			return []byte("<script" + attrs.String() + "></script>")
		case m[6] != nil:
			// A picture, the logo or a slide's background (300 KB of JPEG
			// in base64, twice: on the section and on its heading). Inside
			// an inline SVG it stays: it belongs to the drawing.
			if inSVG > 0 {
				return tag
			}
			attrs := attributes(string(m[6]))
			for _, n := range []string{"src", "data-background-image"} {
				v := attrs.get(n)
				if !strings.HasPrefix(v, "data:image/") {
					continue
				}
				mime := strings.ToLower(strings.SplitN(strings.SplitN(strings.TrimPrefix(v, "data:"), ";", 2)[0], ",", 2)[0])
				ext, ok := pictureExt[mime]
				if !ok {
					continue
				}
				raw, err := decode(v)
				if err != nil {
					failed = fmt.Errorf("a picture's data: URI: %w", err)
					return tag
				}
				attrs.set(n, base+put(raw, ext))
			}
			name := strings.ToLower(string(tagNameRe.Find(tag)))
			return []byte(name + attrs.String() + ">")
		case bytes.HasPrefix(bytes.ToLower(tag), []byte("<style")):
			attrs, body := attributes(string(m[3])), m[4]
			if inSVG > 0 || len(bytes.TrimSpace(body)) < minInline {
				return tag
			}
			css := fonts(body, put)
			attrs.del("type")
			attrs.set("rel", "stylesheet")
			attrs.set("href", base+put(css, ".css"))
			return []byte("<link" + attrs.String() + ">")
		default: // <link>
			attrs := attributes(string(m[5]))
			href := attrs.get("href")
			if !strings.Contains(" "+strings.ToLower(attrs.get("rel"))+" ", " stylesheet ") || !strings.HasPrefix(href, "data:") {
				return tag
			}
			raw, err := decode(href)
			if err != nil {
				failed = fmt.Errorf("a stylesheet's data: URI: %w", err)
				return tag
			}
			attrs.set("href", base+put(fonts(raw, put), ".css"))
			return []byte("<link" + attrs.String() + ">")
		}
	})
	if failed != nil {
		return nil, nil, failed
	}
	return out, files, nil
}

// fonts takes the faces out of a stylesheet. The url is relative: a
// stylesheet's urls are read against its own address, beside the faces.
func fonts(css []byte, put func([]byte, string) string) []byte {
	return fontRe.ReplaceAllFunc(css, func(u []byte) []byte {
		m := fontRe.FindSubmatch(u)
		raw, err := decode(string(m[2]))
		if err != nil {
			return u // left inside: it still loads
		}
		return []byte("url(" + put(raw, fontExt(string(m[2]))) + ")")
	})
}

func fontExt(uri string) string {
	mime := strings.ToLower(strings.SplitN(strings.TrimPrefix(uri, "data:"), ";", 2)[0])
	mime = strings.SplitN(mime, ",", 2)[0]
	switch {
	case strings.Contains(mime, "woff2"):
		return ".woff2"
	case strings.Contains(mime, "woff"):
		return ".woff"
	case strings.Contains(mime, "otf") || strings.Contains(mime, "opentype"):
		return ".otf"
	case strings.Contains(mime, "fontobject"):
		return ".eot"
	}
	return ".ttf"
}

// decode reads a data: URI's bytes, base64 or percent-encoded.
func decode(uri string) ([]byte, error) {
	head, payload, ok := strings.Cut(strings.TrimPrefix(uri, "data:"), ",")
	if !ok {
		return nil, fmt.Errorf("no comma in %.40s…", uri)
	}
	if strings.HasSuffix(strings.ToLower(head), ";base64") {
		return base64.StdEncoding.DecodeString(payload)
	}
	s, err := url.PathUnescape(payload)
	return []byte(s), err
}

func javascript(a attrs) bool {
	t := strings.ToLower(strings.TrimSpace(a.get("type")))
	return t == "" || t == "text/javascript" || t == "application/javascript" || t == "module"
}

// Shared reports whether name is one of the files Split makes.
func Shared(name string) bool { return sharedRe.MatchString(name) }

type attr struct{ name, value string }

type attrs []attr

func attributes(s string) attrs {
	var a attrs
	for _, m := range attrRe.FindAllStringSubmatch(s, -1) {
		if m[1] == "/" {
			continue
		}
		a = append(a, attr{strings.ToLower(m[1]), m[2] + m[3] + m[4]})
	}
	return a
}

func (a attrs) get(n string) string {
	for _, x := range a {
		if x.name == n {
			return x.value
		}
	}
	return ""
}

func (a *attrs) set(n, v string) {
	for i, x := range *a {
		if x.name == n {
			(*a)[i].value = v
			return
		}
	}
	*a = append(*a, attr{n, v})
}

func (a *attrs) del(n string) {
	for i, x := range *a {
		if x.name == n {
			*a = append((*a)[:i], (*a)[i+1:]...)
			return
		}
	}
}

func (a attrs) String() string {
	var b strings.Builder
	for _, x := range a {
		b.WriteString(" " + x.name)
		if x.value != "" || x.name == "src" || x.name == "href" {
			b.WriteString(`="` + strings.ReplaceAll(x.value, `"`, "&quot;") + `"`)
		}
	}
	return b.String()
}
