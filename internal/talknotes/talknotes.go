// Package talknotes keeps what the speaker jots down during a talk and
// moves it, after the talk, into the source's ::: notes.
//
// During the talk a note goes to a file beside the source, never into the
// source itself: a change to the source rebuilds the page and reloads it on
// the room's screen, which drops full screen and the slide's clicks.
package talknotes

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"gopkg.in/yaml.v3"
)

// Note is one thing jotted down on a slide.
type Note struct {
	At    time.Time `json:"at"`
	Slide int       `json:"slide"` // 1-based, as the page counts
	Title string    `json:"title"` // the slide's title as the page shows it
	Step  int       `json:"step"`
	Text  string    `json:"text"`
}

// Path is the notes file of a source: x.md keeps them in x.talknotes.jsonl.
// Its extension is not one serve watches, so a note does not rebuild.
func Path(doc string) string {
	return strings.TrimSuffix(doc, filepath.Ext(doc)) + ".talknotes.jsonl"
}

var mu sync.Mutex

// Append adds n to doc's notes file, one JSON line per note.
func Append(doc string, n Note) error {
	n.Text = strings.TrimSpace(n.Text)
	if n.Text == "" {
		return errors.New("an empty note")
	}
	b, err := json.Marshal(n)
	if err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	f, err := os.OpenFile(Path(doc), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Read is doc's notes, oldest first; none when there is no file.
func Read(doc string) ([]Note, error) {
	f, err := os.Open(Path(doc))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Note
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for line := 1; sc.Scan(); line++ {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var n Note
		if err := json.Unmarshal(sc.Bytes(), &n); err != nil {
			return nil, fmt.Errorf("%s line %d is not a note: %v", Path(doc), line, err)
		}
		out = append(out, n)
	}
	return out, sc.Err()
}

// Placed says where a slide's notes go in the source.
type Placed struct {
	Slide int
	Title string
	Line  int  // 1-based line of the source they go after
	Into  bool // into the slide's own ::: notes, not a new one
	Notes []string
}

// slide is one slide of the source: its title and its lines [from, to).
type slide struct {
	title    string
	from, to int
}

var (
	heading = regexp.MustCompile(`^(#{1,2})[ \t]+(.*?)[ \t]*(\{[^}]*\})?[ \t]*#*[ \t]*$`)
	fence   = regexp.MustCompile("^[ \t]{0,3}(`{3,}|~{3,})")
	divOpen = regexp.MustCompile(`^:{3,}[ \t]*\S`)
	divEnd  = regexp.MustCompile(`^:{3,}[ \t]*$`)
	notesIn = regexp.MustCompile(`^:{3,}[ \t]*(notes|\{[^}]*\.notes\b[^}]*\})[ \t]*$`)
	link    = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
)

// slides cuts a source into the page's slides, as present.js does on the
// page: the title block first, then a cover per # and a slide per ##.
// body is the first line after the front matter.
func slides(lines []string, body int, title string) []slide {
	var out []slide
	inCode := ""
	first := -1
	for i := body; i < len(lines); i++ {
		l := lines[i]
		if m := fence.FindStringSubmatch(l); m != nil {
			if inCode == "" {
				inCode = m[1][:1]
			} else if strings.HasPrefix(strings.TrimSpace(l), strings.Repeat(inCode, 3)) {
				inCode = ""
			}
			continue
		}
		if inCode != "" {
			continue
		}
		if m := heading.FindStringSubmatch(l); m != nil {
			if first < 0 {
				first = i
			}
			if n := len(out); n > 0 {
				out[n-1].to = i
			}
			out = append(out, slide{title: m[2], from: i + 1, to: len(lines)})
		}
	}
	if first < 0 {
		first = len(lines)
	}
	lead := false
	for _, l := range lines[body:first] {
		lead = lead || strings.TrimSpace(l) != ""
	}
	if title != "" || lead {
		out = append([]slide{{title: title, from: body, to: first}}, out...)
	}
	return out
}

// key is a title as both sides can agree on it: the page shows "“a” b" for
// the source's `"a" *b*`, so only letters and digits count.
func key(s string) string {
	s = link.ReplaceAllString(s, "$1")
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// front returns the line the body starts at and the front matter's title.
func front(lines []string) (int, string) {
	if len(lines) == 0 || strings.TrimRight(strings.TrimPrefix(lines[0], "\ufeff"), " \t") != "---" {
		return 0, ""
	}
	for i := 1; i < len(lines); i++ {
		if t := strings.TrimRight(lines[i], " \t"); t == "---" || t == "..." {
			var m struct {
				Title any `yaml:"title"`
			}
			_ = yaml.Unmarshal([]byte(strings.Join(lines[1:i], "\n")), &m)
			title := ""
			if s, ok := m.Title.(string); ok {
				title = s
			}
			return i + 1, title
		}
	}
	return 0, ""
}

// Merge puts notes into src's ::: notes, each slide's into its own, and
// returns the new source and where each slide's went. A note whose slide
// it cannot tell for sure stops the merge, naming the fix: a note in the
// wrong slide is a note the speaker reads at the wrong moment.
func Merge(src []byte, notes []Note, file string) ([]byte, []Placed, error) {
	crlf := bytes.Contains(src, []byte("\r\n"))
	text := strings.ReplaceAll(string(src), "\r\n", "\n")
	trail := strings.HasSuffix(text, "\n")
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	body, title := front(lines)
	ss := slides(lines, body, title)

	// Each note to its slide: by title, and by its number when two slides
	// share one.
	at := map[int][]string{}
	var order []int
	var errs []string
	for _, n := range notes {
		var hits []int
		for i, s := range ss {
			if key(s.title) == key(n.Title) {
				hits = append(hits, i)
			}
		}
		pick := -1
		switch {
		case len(hits) == 1:
			pick = hits[0]
		case len(hits) > 1:
			for _, h := range hits {
				if h == n.Slide-1 {
					pick = h
				}
			}
		}
		if pick < 0 {
			why := "no slide of " + file + " is titled so"
			if len(hits) > 1 {
				why = fmt.Sprintf("%d slides of %s are titled so, and slide %d is not one of them", len(hits), file, n.Slide)
			}
			errs = append(errs, fmt.Sprintf("the note %q, jotted on slide %d «%s»: %s. Fix: write that slide's title as the source has it in the note's \"title\" in %s",
				n.Text, n.Slide, n.Title, why, filepath.Base(Path(file))))
			continue
		}
		if _, ok := at[pick]; !ok {
			order = append(order, pick)
		}
		at[pick] = append(at[pick], n.Text)
	}
	if len(errs) > 0 {
		return nil, nil, errors.New(strings.Join(errs, "\n"))
	}

	// Insert from the bottom up, so the line numbers above stay right.
	type insert struct {
		after int // insert after this many lines
		lines []string
	}
	var ins []insert
	var placed []Placed
	for _, i := range order {
		s := ss[i]
		items := bullets(at[i])
		p := Placed{Slide: i + 1, Title: s.title, Notes: at[i]}
		if open, end := ownNotes(lines, s); open >= 0 {
			last := end - 1
			for last > open && strings.TrimSpace(lines[last]) == "" {
				last--
			}
			add := items
			if last > open && !isItem(lines[last]) {
				add = append([]string{""}, items...)
			}
			ins = append(ins, insert{last + 1, add})
			p.Line, p.Into = last+1, true
		} else {
			last := s.to - 1
			for last >= s.from && strings.TrimSpace(lines[last]) == "" {
				last--
			}
			add := append([]string{"", "::: notes"}, items...)
			add = append(add, ":::")
			if last+1 < len(lines) {
				add = append(add, "")
			}
			if last+1 >= 0 && last+1 < len(lines) && strings.TrimSpace(lines[last+1]) == "" {
				// keep the blank line already there as the one after
				add = add[:len(add)-1]
			}
			ins = append(ins, insert{last + 1, add})
			p.Line = last + 1
		}
		placed = append(placed, p)
	}
	// order follows the notes, not the source
	sort.Slice(ins, func(a, b int) bool { return ins[a].after < ins[b].after })
	for k := len(ins) - 1; k >= 0; k-- {
		in := ins[k]
		lines = append(lines[:in.after], append(append([]string{}, in.lines...), lines[in.after:]...)...)
	}
	out := strings.Join(lines, "\n")
	if trail {
		out += "\n"
	}
	if crlf {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	return []byte(out), placed, nil
}

// ownNotes finds the slide's ::: notes at its top level: the line that
// opens it and the one that closes it, or -1.
func ownNotes(lines []string, s slide) (int, int) {
	depth, open := 0, -1
	for i := s.from; i < s.to; i++ {
		l := lines[i]
		switch {
		case divEnd.MatchString(l):
			depth--
			if depth == 0 && open >= 0 {
				return open, i
			}
		case divOpen.MatchString(l):
			if depth == 0 && notesIn.MatchString(l) {
				open = i
			}
			depth++
		}
	}
	return -1, -1
}

func isItem(l string) bool {
	t := strings.TrimLeft(l, " ")
	return strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") || strings.HasPrefix(t, "+ ") || t == "-"
}

// bullets writes notes as a list; a note of several lines keeps them,
// indented under its item.
func bullets(notes []string) []string {
	var out []string
	for _, n := range notes {
		for i, l := range strings.Split(strings.TrimSpace(n), "\n") {
			l = strings.TrimRight(l, " \t\r")
			if i == 0 {
				out = append(out, "- "+l)
			} else if l == "" {
				out = append(out, "")
			} else {
				out = append(out, "  "+l)
			}
		}
	}
	return out
}
