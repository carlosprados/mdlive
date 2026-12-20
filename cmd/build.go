package cmd

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/carlosprados/mdlive/internal/check"
	"github.com/carlosprados/mdlive/internal/failpage"
	"github.com/carlosprados/mdlive/internal/pdf"
	"github.com/carlosprados/mdlive/internal/quarto"
	"github.com/carlosprados/mdlive/internal/site"
	"github.com/carlosprados/mdlive/internal/video"
)

func buildCmd() *cobra.Command {
	var out, work, siteDir, base string
	var slidesPDF, videoOut bool
	c := &cobra.Command{
		Use:   "build doc.md",
		Short: "Write one self-contained page, to send",
		Long: `Write doc.html beside doc.md: one file holding every library, datum and font,
that works opened from disk on any machine with no network. Dark by default,
with a switch to light that the reader's browser remembers.

  mdlive build report.md
  mdlive build report.md -o ~/Desktop/report.html
  mdlive build report.md --brand none
  mdlive build charla.md --slides-pdf   # also charla.pdf: a page per screen
  mdlive build charla.md --video        # also charla.mp4: the talk, click by click

For a site, --site writes the page with its libraries, faces and pictures
(the logo, a slide's background) split out into
<dir>/_mdlive/, named by their content, so every page of the site shares
them and a browser caches them for good; --base is where the site serves
that directory. The page must be under <dir>, and is checked as served.

  mdlive build live/x/index.md --site static/live \
    -o static/live/x/index.html --base /live/_mdlive/

--slides-pdf also writes the page presented (P) as a PDF beside it: each
slide with every step shown, a page per screen as the clicker pages it, in
the dark theme, as pictures at twice 1280 × 720. For a talk to send that
reads offline as slides; mdbrand makes the vector deck from the same source.

--video also writes the talk as an MP4 beside it (needs ffmpeg): click by
click, at 1920 × 1080 in the dark theme, no sound. With duration: each slide
stays its share of the talk, split between its clicks; without, 4 s a click.
The speaker's notes become its subtitles: charla.srt beside it (for YouTube or
LinkedIn) and a track inside it in the page's lang; a slide whose notes do not
read in its time at 15 characters a second is held longer, with a warning.
For a screen that loops the talk, or a page that plays it.

--work keeps what Quarto read and wrote, for when a page misbehaves.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := sourceArg(args)
			if err != nil {
				return err
			}
			b, err := pickBrand(d)
			if err != nil {
				return err
			}
			rules, err := guardRules(d, b)
			if err != nil {
				return err
			}
			opt := renderOpt{Rules: rules}
			var shots [][]byte
			if slidesPDF {
				opt.Slides = &shots
			}
			var frames []check.Frame
			if videoOut {
				opt.Frames = &frames
			}
			after := func() error {
				if err := writeSlides(cmd, out, shots); err != nil {
					return err
				}
				lang, _ := d.Meta["lang"].(string)
				return writeVideo(cmd, out, frames, d.Duration, lang)
			}
			if siteDir != "" {
				if out == "" {
					out = filepath.Join(siteDir, strings.TrimSuffix(filepath.Base(d.Path), filepath.Ext(d.Path))+".html")
				}
				if err := under(out, siteDir); err != nil {
					return err
				}
				if !strings.HasPrefix(base, "/") {
					return fmt.Errorf("--base %q is not a path from the site's root. Fix: write it as the site serves %s/, as /live/_mdlive/", base, filepath.Join(siteDir, site.Dir))
				}
				opt.Site = &siteOut{Base: strings.TrimSuffix(base, "/") + "/"}
			} else if cmd.Flags().Changed("base") {
				return fmt.Errorf("--base is where a site serves its libraries. Fix: give --site too, or leave --base out for one self-contained file")
			}
			if _, err := quarto.Version(); err != nil {
				return err
			}
			dir := work
			if dir == "" {
				dir, err = os.MkdirTemp("", "mdlive-")
				if err != nil {
					return err
				}
				defer os.RemoveAll(dir)
			} else if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
			if out == "" {
				out = strings.TrimSuffix(d.Path, filepath.Ext(d.Path)) + ".html"
			}
			page, _, err := render(d, b, quarto.Send, dir, "", opt, func(w string) { fmt.Fprintln(cmd.ErrOrStderr(), "mdlive: warning:", w) })
			if err != nil {
				// A site's page is published as it is written: it keeps the
				// last good build, and the failure only on the console.
				if opt.Site == nil {
					markFailed(cmd, d.Path, out, err)
				}
				return err
			}
			raw, err := os.ReadFile(page)
			if err != nil {
				return err
			}
			if opt.Site != nil {
				n, err := writeShared(siteDir, opt.Site.Files)
				if err != nil {
					return err
				}
				if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
					return err
				}
				if err := os.WriteFile(out, raw, 0o644); err != nil {
					return err
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s  (%.0f KB, brand %s; %d shared file(s) in %s, %d new)\n",
					out, float64(len(raw))/1e3, b.Name, len(opt.Site.Files), filepath.Join(siteDir, site.Dir), n)
				return after()
			}
			if err := os.WriteFile(out, raw, 0o644); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s  (%.1f MB, brand %s)\n", out, float64(len(raw))/1e6, b.Name)
			return after()
		},
	}
	c.Flags().StringVarP(&out, "out", "o", "", "output file (default: beside the source, .html)")
	c.Flags().BoolVar(&slidesPDF, "slides-pdf", false, "also write the page presented as a PDF beside it, a page per screen")
	c.Flags().BoolVar(&videoOut, "video", false, "also write the talk as an MP4 beside it, click by click (needs ffmpeg)")
	c.Flags().StringVar(&work, "work", "", "keep the Quarto project here, for debugging")
	c.Flags().StringVar(&siteDir, "site", "", "build for a site: libraries split out into <dir>/_mdlive/, shared between pages")
	c.Flags().StringVar(&base, "base", "/_mdlive/", "with --site: the path the site serves <dir>/_mdlive/ at")
	return c
}

// under stops a page written outside its site: site gc and site refs find
// the pages under the directory, and would count this one out.
func under(out, dir string) error {
	o, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	d, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if rel, err := filepath.Rel(d, o); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("-o %s is outside --site %s: site gc would not see that the page uses its files and would remove them. Fix: write the page under %s", out, dir, dir)
	}
	return nil
}

// writeShared writes the files a page shares, and returns how many were new.
// A name is its content, so one already there is already right.
func writeShared(dir string, files map[string][]byte) (int, error) {
	d := filepath.Join(dir, site.Dir)
	if err := os.MkdirAll(d, 0o755); err != nil {
		return 0, err
	}
	n := 0
	for name, raw := range files {
		p := filepath.Join(d, name)
		if _, err := os.Stat(p); err == nil {
			continue
		}
		if err := os.WriteFile(p, raw, 0o644); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// writeVideo writes the talk click by click beside the page, as .mp4.
func writeVideo(cmd *cobra.Command, out string, frames []check.Frame, duration float64, lang string) error {
	if frames == nil {
		return nil
	}
	screens := make([][]byte, len(frames))
	slides := make([]int, len(frames))
	notes := map[int]string{}
	holds := make([]float64, len(frames))
	for i, f := range frames {
		screens[i], slides[i], holds[i] = f.JPEG, f.Slide, f.Hold
		if f.Notes != "" {
			notes[f.Slide] = f.Notes
		}
	}
	stem := strings.TrimSuffix(out, filepath.Ext(out))
	p := stem + ".mp4"
	// The speaker's notes are the subtitles of a video that plays without
	// sound; a slide too short to read them is held longer, not left unread.
	srt := ""
	times, longer := video.Paced(holds, slides, duration, notes)
	if len(longer) > 0 {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: slide(s) %s held longer than the talk's pace, so their notes read at %.0f characters a second\n",
			joinInts(longer), video.CPS)
	}
	if len(notes) > 0 {
		srt = video.SRT(video.Cues(times, slides, notes))
		if err := os.WriteFile(stem+".srt", []byte(srt), 0o644); err != nil {
			return err
		}
	}
	if err := video.Write(screens, times, p, srt, lang); err != nil {
		return err
	}
	total := 0.0
	for _, t := range times {
		total += t
	}
	fi, err := os.Stat(p)
	if err != nil {
		return err
	}
	secs := int(math.Round(total))
	fmt.Fprintf(cmd.OutOrStdout(), "%s  (%d screen(s), %d:%02d, %.1f MB)\n", p, len(frames), secs/60, secs%60, float64(fi.Size())/1e6)
	if srt != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "%s  (subtitles from the speaker's notes, also inside the video)\n", stem+".srt")
	}
	return nil
}

func joinInts(a []int) string {
	s := make([]string, len(a))
	for i, n := range a {
		s[i] = strconv.Itoa(n)
	}
	return strings.Join(s, ", ")
}

// writeSlides writes the screens of the page presented beside it, as .pdf:
// 1280 × 720 is 960 × 540 points.
func writeSlides(cmd *cobra.Command, out string, shots [][]byte) error {
	if shots == nil {
		return nil
	}
	raw, err := pdf.Images(shots, 960, 540)
	if err != nil {
		return err
	}
	p := strings.TrimSuffix(out, filepath.Ext(out)) + ".pdf"
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "%s  (%d page(s), %.1f MB)\n", p, len(shots), float64(len(raw))/1e6)
	return nil
}

// markFailed opens the page on the failure, over the last good build below
// it (or alone when there is none), so whoever opens it sees it at once.
// The build still exits non-zero with the same message.
func markFailed(cmd *cobra.Command, src, out string, err error) {
	var page []byte
	var good time.Time
	if st, e := os.Stat(out); e == nil {
		if page, e = os.ReadFile(out); e != nil {
			return
		}
		good = st.ModTime()
	}
	if os.WriteFile(out, failpage.Mark(src, err.Error(), page, good, time.Now()), 0o644) == nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "mdlive: %s now opens on this failure\n", out)
	}
}
