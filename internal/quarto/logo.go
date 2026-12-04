package quarto

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/carlosprados/mdlive/internal/theme"
)

// Quarto shows a brand's logo only in a navbar or a sidebar, which a
// document has neither of: the logo was copied, declared, and never drawn.
// mdlive puts it above the title itself, once per theme.

// LogoPx is the logo's height on the page: about mdbrand's 16 mm header.
const LogoPx = 44

var hexRe = regexp.MustCompile(`#([0-9a-fA-F]{6}|[0-9a-fA-F]{3})\b`)

// darkSVG is the logo for the dark ground: every colour that does not reach
// 3:1 on ground is lightened in its own hue. The light theme keeps the logo as
// the brand prints it on paper.
func darkSVG(svg, ground string) string {
	return hexRe.ReplaceAllStringFunc(svg, func(c string) string {
		if len(c) == 4 {
			c = "#" + strings.Repeat(c[1:2], 2) + strings.Repeat(c[2:3], 2) + strings.Repeat(c[3:4], 2)
		}
		return theme.Reach(c, ground, theme.Graphics)
	})
}

// logoHTML is the logo in both themes, or "" when the brand has none.
// darkPath is the brand's mark made for the dark ground, or "".
func logoHTML(path, darkPath, ground string) (string, error) {
	if path == "" {
		return "", nil
	}
	read := func(p string) ([]byte, string, string, error) {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, "", "", err
		}
		ext := strings.ToLower(filepath.Ext(p))
		mime := map[string]string{".svg": "image/svg+xml", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".webp": "image/webp"}[ext]
		if mime == "" {
			return nil, "", "", fmt.Errorf("logo %s: mdlive shows svg, png, jpg and webp logos", p)
		}
		return raw, ext, mime, nil
	}
	uri := func(mime string, b []byte) string {
		return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)
	}
	raw, ext, mime, err := read(path)
	if err != nil {
		return "", err
	}
	light, dark, plate := uri(mime, raw), uri(mime, raw), ""
	if darkPath != "" {
		// Drawn for this ground by the brand: a picture needs no plate, and
		// an SVG is still held to 3:1, which leaves colours that reach it.
		draw, dext, dmime, err := read(darkPath)
		if err != nil {
			return "", err
		}
		if dext == ".svg" {
			draw = []byte(darkSVG(string(draw), ground))
		}
		dark = uri(dmime, draw)
	} else if ext == ".svg" {
		dark = uri(mime, []byte(darkSVG(string(raw), ground)))
	} else {
		// A picture cannot be recoloured: on the dark ground it sits on a
		// light plate, as a printed logo would.
		plate = " mdlive-logo-plate"
	}
	return fmt.Sprintf(`<div class="mdlive-logo">
<img class="mdlive-light" src="%s" alt="">
<img class="mdlive-dark%s" src="%s" alt="">
</div>
<style>
.mdlive-logo { margin: 0 0 1rem; }
.mdlive-logo img { height: %dpx; width: auto; }
.mdlive-logo .mdlive-dark, body.quarto-dark .mdlive-logo .mdlive-light { display: none; }
body.quarto-dark .mdlive-logo .mdlive-dark { display: inline-block; }
.mdlive-logo-plate { background: #FFFFFF; padding: 6px 10px; border-radius: 6px; box-sizing: content-box; }
</style>
`, light, plate, dark, LogoPx), nil
}
