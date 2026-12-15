package video

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"
)

// A talk of 10 minutes is 10 minutes of video whatever its clicks; each
// slide gets the same share, split between its screens.
func TestTimes(t *testing.T) {
	got := Times([]int{0, 1, 1, 1, 2}, 3) // three slides, 180 s
	want := []float64{60, 20, 20, 20, 60}
	total := 0.0
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Errorf("screen %d: %v, want %v", i, got[i], want[i])
		}
		total += got[i]
	}
	if math.Abs(total-180) > 1e-9 {
		t.Errorf("total %v, want 180", total)
	}
	for _, v := range Times([]int{0, 0, 1}, 0) {
		if v != PerStep {
			t.Errorf("no duration: %v, want %v", v, PerStep)
		}
	}
}

// Subtitles that are cut wrong or timed past their slide fail in silence:
// the video plays, unreadable or out of step.
func TestSubtitles(t *testing.T) {
	long := "Esta es una frase larga que no cabe en una sola línea de subtítulo y hay que partirla bien. Corta."
	for _, c := range chunks(long) {
		for _, l := range strings.Split(wrap(c), "\n") {
			if n := utf8.RuneCountInString(l); n > lineMax {
				t.Errorf("line of %d: %q", n, l)
			}
		}
	}
	if got := chunks("Uno. Dos.\nTres"); len(got) != 1 || got[0] != "Uno. Dos. Tres" {
		t.Errorf("short sentences not joined: %q", got)
	}

	// Slide 0 has two screens of 4 s and notes needing far more; slide 1 none.
	notes := map[int]string{0: strings.Repeat("Palabra larga aquí. ", 12)}
	slides := []int{0, 0, 1}
	times, longer := Readable([]float64{4, 4, 4}, slides, notes)
	need := readTime(notes[0])
	if len(longer) != 1 || longer[0] != 1 || abs(int((times[0]+times[1]-need)*1000)) > 1 || times[2] != 4 {
		t.Errorf("Readable = %v %v, need %.2f", times, longer, need)
	}
	cues := Cues(times, slides, notes)
	if len(cues) == 0 || cues[0].Start != 0 || abs(int((cues[len(cues)-1].End-need)*1000)) > 1 {
		t.Errorf("cues do not span slide 0: %+v", cues)
	}
	for i := 1; i < len(cues); i++ {
		if cues[i].Start != cues[i-1].End {
			t.Errorf("gap or overlap at cue %d", i)
		}
	}
	if s := stamp(3725.5); s != "01:02:05,500" {
		t.Errorf("stamp = %s", s)
	}
}

// Motion keeps its filmed time and takes no share of the talk; a still
// screen after it keeps its own, even where the notes lengthen it.
func TestPaced(t *testing.T) {
	holds := []float64{0, 0.05, 0.05, 0, 0}
	slides := []int{0, 0, 0, 0, 1}
	got, longer := Paced(holds, slides, 0, nil)
	want := []float64{PerStep, 0.05, 0.05, PerStep, PerStep}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Paced = %v, want %v", got, want)
		}
	}
	if len(longer) != 0 {
		t.Errorf("longer = %v", longer)
	}
	long := strings.Repeat("Una frase larga que hay que leer despacio. ", 10)
	got, longer = Paced(holds, slides, 0, map[int]string{0: long})
	if got[1] != 0.05 || got[2] != 0.05 || got[0] <= PerStep || len(longer) != 1 || longer[0] != 1 {
		t.Errorf("with notes: %v, longer %v", got, longer)
	}
}
