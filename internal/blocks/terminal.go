package blocks

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

// A terminal is a session replayed click by click: each command is typed on
// its click and its output follows, with nothing run and nothing recorded. A
// demo that cannot fail in front of the room. A line that starts with the
// prompt ("$ " unless prompt="…" says otherwise) is a command; the lines
// under it, its output. On the page it shows whole, with a button to replay
// it; mdbrand prints it as the listing it is.

type termEntry struct {
	Cmd string   `json:"cmd"`
	Out []string `json:"out"`
}

func terminal(raw []byte, attrs map[string]string, b block) (string, error) {
	prompt := "$ "
	if p, ok := attrs["prompt"]; ok {
		prompt = p
		if !strings.HasSuffix(prompt, " ") {
			prompt += " "
		}
	}
	speed := 0.0
	if v, ok := attrs["speed"]; ok {
		var err error
		if speed, err = speedOf(v); err != nil {
			return "", fmt.Errorf("%s: %w", b, err)
		}
	}
	var entries []termEntry
	head := []string{} // output before the first command: a banner
	for _, line := range strings.Split(strings.TrimRight(string(raw), "\n"), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, prompt) || line == strings.TrimSpace(prompt) {
			entries = append(entries, termEntry{Cmd: strings.TrimPrefix(line, prompt), Out: []string{}})
			continue
		}
		if len(entries) == 0 {
			head = append(head, line)
			continue
		}
		e := &entries[len(entries)-1]
		e.Out = append(e.Out, line)
	}
	if len(entries) == 0 {
		return "", fmt.Errorf("%s has no command: a line that starts with %q is one, and the lines under it its output (another prompt: ```terminal prompt=\"PS>\")", b, prompt)
	}
	title := attrs["title"]
	js, err := json.Marshal(map[string]any{"prompt": prompt, "head": head, "entries": entries, "speed": speed})
	if err != nil {
		return "", err
	}
	var f strings.Builder
	f.WriteString("\n```{=html}\n")
	fmt.Fprintf(&f, "<figure class=\"mdlive-terminal\" data-mdlive-name=\"%s\" data-mdlive-steps=\"%d\" data-mdlive-start=\"end\">\n", esc(b.String()), len(entries))
	fmt.Fprintf(&f, "<div class=\"mdlive-terminal-bar\"><span></span><span></span><span></span><b>%s</b></div>\n", esc(title))
	// The whole session as text, for a reader without scripts and for the
	// page's search; scene.js replays it in place.
	f.WriteString("<pre class=\"mdlive-terminal-screen\">")
	for _, l := range head {
		f.WriteString(esc(l) + "\n")
	}
	for _, e := range entries {
		fmt.Fprintf(&f, "<span class=\"mdlive-terminal-prompt\">%s</span>%s\n", esc(prompt), esc(e.Cmd))
		for _, l := range e.Out {
			f.WriteString(esc(l) + "\n")
		}
	}
	f.WriteString("</pre>\n")
	if b.caption != "" {
		fmt.Fprintf(&f, "<figcaption>%s</figcaption>\n", esc(b.caption))
	}
	fmt.Fprintf(&f, "<script type=\"application/json\">%s</script>\n</figure>\n```\n\n", strings.NewReplacer("</", `<\/`, "`", `\u0060`).Replace(string(js)))
	return f.String(), nil
}

// esc is HTML-escaped text with no backtick: a line of output starting ```
// would close the raw block the figure sits in.
func esc(s string) string { return strings.ReplaceAll(html.EscapeString(s), "`", "&#96;") }
