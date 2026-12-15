package video

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	// CPS is the reading speed subtitles are held to, in characters a
	// second: broadcasters' rule for adults is 15 to 17.
	CPS = 15.0
	// lineMax is a subtitle line's length: two of them fill the width a
	// viewer reads without moving the eyes.
	lineMax = 42
	// minCue is the shortest a subtitle stays: under it a short one flashes.
	minCue = 1.5
)

// Cue is one subtitle: two lines at most, on screen from Start to End
// (seconds).
type Cue struct {
	Start, End float64
	Text       string
}

// Readable lengthens each slide whose notes cannot be read in its time at
// CPS, spreading the extra over its screens as they were spread; notes[s] is
// slide s's text. It returns the times and the slides it lengthened (1-based).
func Readable(times []float64, slides []int, notes map[int]string) ([]float64, []int) {
	out := append([]float64(nil), times...)
	have := map[int]float64{}
	for i, s := range slides {
		have[s] += times[i]
	}
	var longer []int
	for s, t := range have {
		need := readTime(notes[s])
		if need <= t {
			continue
		}
		for i := range out {
			if slides[i] == s {
				out[i] *= need / t
			}
		}
		longer = append(longer, s+1)
	}
	slices.Sort(longer)
	return out, longer
}

// readTime is how long a slide's notes take to read, cue by cue.
func readTime(text string) float64 {
	t := 0.0
	for _, c := range chunks(text) {
		t += max(minCue, float64(utf8.RuneCountInString(c))/CPS)
	}
	return t
}

// Cues lays each slide's notes over the time its screens take, each chunk
// for a share of it as long as its text.
func Cues(times []float64, slides []int, notes map[int]string) []Cue {
	var cues []Cue
	at := 0.0
	for i := 0; i < len(slides); {
		s, start := slides[i], at
		for ; i < len(slides) && slides[i] == s; i++ {
			at += times[i]
		}
		parts := chunks(notes[s])
		total := 0
		for _, p := range parts {
			total += utf8.RuneCountInString(p)
		}
		t := start
		for _, p := range parts {
			d := (at - start) * float64(utf8.RuneCountInString(p)) / float64(total)
			cues = append(cues, Cue{t, t + d, wrap(p)})
			t += d
		}
	}
	return cues
}

// SRT writes cues as a SubRip file, the format video sites take.
func SRT(cues []Cue) string {
	var b strings.Builder
	for i, c := range cues {
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", i+1, stamp(c.Start), stamp(c.End), c.Text)
	}
	return b.String()
}

func stamp(sec float64) string {
	ms := int(sec*1000 + 0.5)
	return fmt.Sprintf("%02d:%02d:%02d,%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

var sentenceRe = regexp.MustCompile(`[^.!?…\n]+(?:[.!?…]+["»”)]*|\n|$)`)

// chunks cuts notes into subtitles: sentence by sentence, short sentences
// together and long ones at a word, each two lines at most.
func chunks(text string) []string {
	var out []string
	cur := ""
	flush := func() {
		if cur != "" {
			out = append(out, cur)
			cur = ""
		}
	}
	for _, m := range sentenceRe.FindAllString(text, -1) {
		sent := strings.Join(strings.Fields(m), " ")
		if sent == "" {
			continue
		}
		if cur != "" && utf8.RuneCountInString(cur)+1+utf8.RuneCountInString(sent) <= 2*lineMax {
			cur += " " + sent
			continue
		}
		flush()
		for utf8.RuneCountInString(sent) > 2*lineMax {
			head, tail := cut(sent, 2*lineMax)
			out = append(out, head)
			sent = tail
		}
		cur = sent
	}
	flush()
	return out
}

// cut splits s at the last space that leaves at most n characters first.
func cut(s string, n int) (string, string) {
	r := []rune(s)
	i := n
	for i > 0 && r[i] != ' ' {
		i--
	}
	if i == 0 { // one word longer than the line
		i = n
		return string(r[:i]), strings.TrimSpace(string(r[i:]))
	}
	return string(r[:i]), string(r[i+1:])
}

// wrap breaks a chunk into two lines as even as the words allow.
func wrap(s string) string {
	if utf8.RuneCountInString(s) <= lineMax {
		return s
	}
	words := strings.Fields(s)
	best, bestDiff := 0, 1<<30
	for k := 1; k < len(words); k++ {
		a := utf8.RuneCountInString(strings.Join(words[:k], " "))
		b := utf8.RuneCountInString(strings.Join(words[k:], " "))
		if a > lineMax || b > lineMax {
			continue
		}
		if d := abs(a - b); d < bestDiff {
			best, bestDiff = k, d
		}
	}
	if best == 0 {
		return s
	}
	return strings.Join(words[:best], " ") + "\n" + strings.Join(words[best:], " ")
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Paced is how long each screen stays: holds[i] > 0 is filmed motion, kept
// as filmed; the others are paced by the talk (Times) and held longer where
// their slide's notes need it (Readable). Motion never stretches: it would
// play slower than the talk. It returns the slides it lengthened (1-based).
func Paced(holds []float64, slides []int, duration float64, notes map[int]string) ([]float64, []int) {
	var still []int
	for i, h := range holds {
		if h == 0 {
			still = append(still, slides[i])
		}
	}
	paced := Times(still, duration)
	var longer []int
	if len(notes) > 0 {
		paced, longer = Readable(paced, still, notes)
	}
	out := make([]float64, len(holds))
	for i, n := 0, 0; i < len(holds); i++ {
		if holds[i] > 0 {
			out[i] = holds[i]
			continue
		}
		out[i] = paced[n]
		n++
	}
	return out, longer
}
