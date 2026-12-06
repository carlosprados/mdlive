// Package video turns a talk's screens into an MP4: each screen held for its
// time, no sound, for a screen that loops a talk or a page that plays it.
package video

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/carlosprados/mdlive/internal/run"
)

// PerStep is how long a click stays on screen when the talk names no
// duration: long enough to read a slide's new lines.
const PerStep = 4.0

// Times is how long each screen stays: a talk with a duration (minutes)
// gives each slide its share, as the speaker's pace does, split between its
// screens; without one, PerStep each. slides[i] is the slide of screen i.
func Times(slides []int, duration float64) []float64 {
	out := make([]float64, len(slides))
	if duration <= 0 {
		for i := range out {
			out[i] = PerStep
		}
		return out
	}
	count := map[int]int{}
	for _, s := range slides {
		count[s]++
	}
	share := duration * 60 / float64(len(count))
	for i, s := range slides {
		out[i] = share / float64(count[s])
	}
	return out
}

// Write encodes the screens (JPEG), each held for its time, into out with
// ffmpeg. The input is a finite list and the length is capped with -t too:
// an ffmpeg input left open never ends.
func Write(screens [][]byte, times []float64, out string) error {
	if len(screens) == 0 || len(screens) != len(times) {
		return errors.New("video: no screens")
	}
	if run.Look("ffmpeg") == "" {
		return errors.New("--video encodes with ffmpeg, which is not installed. Fix: install it (apt install ffmpeg, brew install ffmpeg)")
	}
	abs, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "mdlive-video-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	var list strings.Builder
	total := 0.0
	for i, raw := range screens {
		name := fmt.Sprintf("s%05d.jpg", i)
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o644); err != nil {
			return err
		}
		fmt.Fprintf(&list, "file '%s'\nduration %s\n", name, strconv.FormatFloat(times[i], 'f', 3, 64))
		total += times[i]
	}
	// The concat demuxer drops the last duration unless the file comes again.
	fmt.Fprintf(&list, "file 's%05d.jpg'\n", len(screens)-1)
	if err := os.WriteFile(filepath.Join(dir, "list.txt"), []byte(list.String()), 0o644); err != nil {
		return err
	}
	_, err = run.Cmd(dir, "ffmpeg", "-y", "-loglevel", "error",
		"-f", "concat", "-safe", "0", "-i", "list.txt",
		"-t", strconv.FormatFloat(total, 'f', 3, 64),
		"-vf", "fps=30,scale=1920:1080:force_original_aspect_ratio=decrease,pad=1920:1080:(ow-iw)/2:(oh-ih)/2,format=yuv420p",
		"-c:v", "libx264", "-preset", "medium", "-crf", "20", "-movflags", "+faststart", abs)
	return err
}
