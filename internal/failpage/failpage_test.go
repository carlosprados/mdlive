package failpage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The line rule is mdbrand's: a line of the Markdown counts, a line inside a
// block does not.
func TestFailedLine(t *testing.T) {
	for msg, want := range map[string]int{
		"x.md line 12: @sec:a refers to a section":              12,
		"x.md: line 9: figure #fig:a has no caption":            9,
		"line 3 of the d2 block: unknown shape":                 0,
		"line 3 of the d2 block, then x.md line 7 names it":     7,
		"slide 2 \"Uno\" does not fit 1280 × 720 even at 18 px": 0,
	} {
		_, n, ok := failedLine("x.md", msg)
		if n != want || ok != (want > 0) {
			t.Errorf("%q: line %d ok %v, want %d", msg, n, ok, want)
		}
	}
}

// A second failure replaces the first banner, keeps the good build's time
// and the good page under it; the source around the line is shown, escaped.
func TestMark(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "x.md")
	lines := make([]string, 20)
	for i := range lines {
		lines[i] = "línea"
	}
	lines[11] = "Ver <@sec:a>"
	os.WriteFile(src, []byte(strings.Join(lines, "\n")), 0o644)
	good := []byte("<html><body class=\"quarto\"><main>Buena</main></body></html>")
	at := time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local)

	once := Mark(src, "x.md line 12: one", good, at, at.Add(time.Hour))
	twice := Mark(src, "x.md line 12: two", once, at.Add(time.Hour), at.Add(2*time.Hour))
	s := string(twice)
	if strings.Count(s, Marker) != 1 || strings.Contains(s, ": one") || !strings.Contains(s, ": two") {
		t.Errorf("banners stacked or not replaced:\n%s", s)
	}
	if !strings.Contains(s, "last good build, of 2026-12-20 10:00:00") {
		t.Errorf("the good build's time was not carried over:\n%s", s)
	}
	if !strings.Contains(s, "<main>Buena</main>") || !strings.Contains(s, "Ver &lt;@sec:a&gt;") {
		t.Errorf("good page or escaped source line missing:\n%s", s)
	}
	if strings.Index(s, Marker) < strings.Index(s, "<body") {
		t.Errorf("banner outside the body")
	}

	alone := string(Mark(src, "boom", nil, time.Time{}, at))
	if !strings.Contains(alone, "no earlier build to show") || strings.Contains(alone, "last good build") {
		t.Errorf("first failure:\n%s", alone)
	}
}
