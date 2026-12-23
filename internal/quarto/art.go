package quarto

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // registers PNG for image.Decode
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// artHTML carries the brand's slides.art into the page, for the slides to
// bleed to the right edge of the title and section slides as mdbrand's
// decks do: a hidden element, so the page as read shows nothing of it, with
// the picture's width over its height for the slides to leave the words
// room, and the brand's own dark (slides.background) that mdbrand puts
// behind it, for the light theme. A PDF is mdbrand's alone: a page cannot draw it, so it stays out.
func artHTML(path, ground string) (string, error) {
	if path == "" {
		return "", nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var mime string
	var aspect float64
	switch strings.ToLower(filepath.Ext(path)) {
	case ".svg":
		mime, aspect = "image/svg+xml", svgAspect(raw)
	case ".png", ".jpg", ".jpeg":
		img, kind, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			return "", fmt.Errorf("slides.art %s: %w", path, err)
		}
		b := img.Bounds()
		aspect = float64(b.Dx()) / float64(b.Dy())
		mime = "image/" + kind
		// A photograph kept as PNG for mdbrand (which takes no JPEG) is
		// ten times its JPEG: 1.6 MB of a cover in every page sent.
		if o, ok := img.(interface{ Opaque() bool }); kind == "png" && ok && o.Opaque() {
			var j bytes.Buffer
			if err := jpeg.Encode(&j, img, &jpeg.Options{Quality: 85}); err == nil && j.Len() < len(raw) {
				raw, mime = j.Bytes(), "image/jpeg"
			}
		}
	default:
		return "", nil
	}
	if aspect <= 0 {
		return "", nil
	}
	return fmt.Sprintf(`<div id="mdlive-art" hidden data-aspect="%.4f" data-ground="%s" data-background-image="data:%s;base64,%s"></div>`+"\n",
		aspect, ground, mime, base64.StdEncoding.EncodeToString(raw)), nil
}

var (
	viewBoxRe = regexp.MustCompile(`viewBox\s*=\s*["']\s*[-\d.]+[\s,]+[-\d.]+[\s,]+([\d.]+)[\s,]+([\d.]+)`)
	svgSizeRe = regexp.MustCompile(`<svg\b[^>]*?\bwidth\s*=\s*["']([\d.]+)[^"']*["'][^>]*?\bheight\s*=\s*["']([\d.]+)`)
)

// svgAspect is an SVG's width over its height, from its viewBox or its size.
func svgAspect(raw []byte) float64 {
	for _, re := range []*regexp.Regexp{viewBoxRe, svgSizeRe} {
		if m := re.FindSubmatch(raw); m != nil {
			w, _ := strconv.ParseFloat(string(m[1]), 64)
			h, _ := strconv.ParseFloat(string(m[2]), 64)
			if w > 0 && h > 0 {
				return w / h
			}
		}
	}
	return 0
}
