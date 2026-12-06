package video

import (
	"math"
	"testing"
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
