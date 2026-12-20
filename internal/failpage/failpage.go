// Package failpage shows a failed build in the page itself. Claude Code
// runs the build after an edit; the build failed, the last good page stayed
// where it was, and the reader found out hours later: the error was in a
// terminal or in an agent's transcript. The build still exits non-zero with
// the same message; the page now opens on it. mdbrand does the same to the
// PDF (its internal/build/failpage.go): the words and the line rule are
// shared, and a change to either is told to the other.
package failpage

import (
	"bytes"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Marker opens the banner; a second failure finds it and replaces the
// banner rather than stacking another.
const Marker = "MDLIVE BUILD FAILED"

const (
	openTag  = "<!-- mdlive-build-failed -->"
	closeTag = "<!-- /mdlive-build-failed -->"
	// Lines either side of the one named, as mdbrand.
	excerpt = 4
	stamp   = "2006-01-02 15:04:05"
)

var (
	goodTimeRe = regexp.MustCompile(`last good build, of (\d{4}-\d\d-\d\d \d\d:\d\d:\d\d)`)
	// sourceLineRe finds the line an error names: "x.md line 12", "line 12:".
	// "line 3 of the d2 block" counts inside a block, not in the Markdown,
	// and is left out.
	sourceLineRe = regexp.MustCompile(`(?:(\S+\.(?:md|markdown|qmd))[:,]? )?line (\d+)( of)?`)
	bodyRe       = regexp.MustCompile(`(?i)<body[^>]*>`)
)

// failedLine is the file and line an error points at, the document itself
// when it names no file; ok is false when it names no line in a source.
func failedLine(input, msg string) (file string, line int, ok bool) {
	for _, m := range sourceLineRe.FindAllStringSubmatch(msg, -1) {
		if m[3] != "" {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		file = input
		if m[1] != "" {
			file = m[1]
			if _, err := os.Stat(file); err != nil {
				file = filepath.Join(filepath.Dir(input), filepath.Base(m[1]))
			}
		}
		return file, n, n > 0
	}
	return "", 0, false
}

// Banner is the failure drawn as HTML with its own colours, which read on
// either theme: the file and time, the message with its fix, and the source
// around the line it names. goodAt is when the page under it was built, ""
// when there is none.
func Banner(input, msg string, now time.Time, goodAt string) string {
	var b strings.Builder
	b.WriteString(openTag)
	b.WriteString(`<div id="mdlive-build-failed" role="alert" style="all:initial;display:block;box-sizing:border-box;` +
		`background:#FFFFFF;color:#1C1B1F;border-bottom:6px solid #B3261E;font:15px/1.45 system-ui,sans-serif;position:relative;z-index:99999">`)
	fmt.Fprintf(&b, `<div style="background:#B3261E;color:#FFFFFF;padding:.9rem 1.2rem"><strong style="font-size:1.35rem;letter-spacing:.04em">%s</strong><br>%s — %s</div>`,
		Marker, html.EscapeString(filepath.Base(input)), now.Format(stamp))
	b.WriteString(`<div style="padding:1rem 1.2rem">`)
	fmt.Fprintf(&b, `<pre style="margin:0 0 1rem;white-space:pre-wrap;font:13px/1.45 ui-monospace,monospace;color:#1C1B1F">%s</pre>`, html.EscapeString(msg))
	if file, n, ok := failedLine(input, msg); ok {
		if src, err := os.ReadFile(file); err == nil {
			lines := strings.Split(string(src), "\n")
			if n <= len(lines) {
				fmt.Fprintf(&b, `<div style="font-weight:600;margin-bottom:.3rem">%s</div><pre style="margin:0 0 1rem;font:13px/1.45 ui-monospace,monospace;background:#F6F6F6;color:#1C1B1F;padding:.5rem 0;overflow-x:auto">`,
					html.EscapeString(filepath.Base(file)))
				for i := max(1, n-excerpt); i <= min(len(lines), n+excerpt); i++ {
					style := "display:block;padding:0 .8rem"
					if i == n {
						style += ";background:#FCE8E6;font-weight:700"
					}
					fmt.Fprintf(&b, `<span style="%s">%4d  %s</span>`, style, i, html.EscapeString(lines[i-1]))
				}
				b.WriteString(`</pre>`)
			}
		}
	}
	note := "There is no earlier build to show: this page is the whole file."
	if goodAt != "" {
		note = "The page below this is the last good build, of " + goodAt + ", not this source."
	}
	fmt.Fprintf(&b, `<div style="font-weight:600">%s</div></div></div>`, note)
	b.WriteString(closeTag)
	return b.String()
}

// Mark puts a failure on top of a page: the last good one, or an earlier
// failure's, whose banner it replaces and whose good build's time it keeps.
// page nil (no earlier build) gives a page that is the banner alone.
func Mark(input, msg string, page []byte, good time.Time, now time.Time) []byte {
	goodAt := ""
	if page != nil {
		goodAt = good.Format(stamp)
	}
	if i := bytes.Index(page, []byte(openTag)); i >= 0 {
		if j := bytes.Index(page[i:], []byte(closeTag)); j >= 0 {
			old := page[i : i+j]
			goodAt = ""
			if m := goodTimeRe.FindSubmatch(old); m != nil {
				goodAt = string(m[1])
			}
			page = append(append([]byte{}, page[:i]...), page[i+j+len(closeTag):]...)
		}
	}
	banner := Banner(input, msg, now, goodAt)
	if page == nil {
		return []byte("<!DOCTYPE html><html><head><meta charset=\"utf-8\"><title>" + Marker + "</title></head><body style=\"margin:0\">" + banner + "</body></html>\n")
	}
	if loc := bodyRe.FindIndex(page); loc != nil {
		return append(append(append([]byte{}, page[:loc[1]]...), banner...), page[loc[1]:]...)
	}
	return append([]byte(banner), page...)
}
