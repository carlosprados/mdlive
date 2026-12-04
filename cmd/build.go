package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/carlosprados/mdlive/internal/quarto"
	"github.com/carlosprados/mdlive/internal/site"
)

func buildCmd() *cobra.Command {
	var out, work, siteDir, base string
	c := &cobra.Command{
		Use:   "build doc.md",
		Short: "Write one self-contained page, to send",
		Long: `Write doc.html beside doc.md: one file holding every library, datum and font,
that works opened from disk on any machine with no network. Dark by default,
with a switch to light that the reader's browser remembers.

  mdlive build report.md
  mdlive build report.md -o ~/Desktop/report.html
  mdlive build report.md --brand none

For a site, --site writes the page with its libraries split out into
<dir>/_mdlive/, named by their content, so every page of the site shares
them and a browser caches them for good; --base is where the site serves
that directory. The page must be under <dir>, and is checked as served.

  mdlive build live/x/index.md --site static/live \
    -o static/live/x/index.html --base /live/_mdlive/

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
			page, _, err := render(d, b, quarto.Send, dir, "", opt, func(w string) { fmt.Fprintln(cmd.ErrOrStderr(), "mdlive: warning:", w) })
			if err != nil {
				return err
			}
			if out == "" {
				out = strings.TrimSuffix(d.Path, filepath.Ext(d.Path)) + ".html"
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
				return nil
			}
			if err := os.WriteFile(out, raw, 0o644); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s  (%.1f MB, brand %s)\n", out, float64(len(raw))/1e6, b.Name)
			return nil
		},
	}
	c.Flags().StringVarP(&out, "out", "o", "", "output file (default: beside the source, .html)")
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
