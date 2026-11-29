package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/carlosprados/mdlive/internal/quarto"
)

func buildCmd() *cobra.Command {
	var out, work string
	c := &cobra.Command{
		Use:   "build doc.md",
		Short: "Write one self-contained page, to send",
		Long: `Write doc.html beside doc.md: one file holding every library, datum and font,
that works opened from disk on any machine with no network. Dark by default,
with a switch to light that the reader's browser remembers.

  mdlive build report.md
  mdlive build report.md -o ~/Desktop/report.html
  mdlive build report.md --brand none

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
			page, _, err := render(d, b, quarto.Send, dir, "", func(w string) { fmt.Fprintln(cmd.ErrOrStderr(), "mdlive: warning:", w) })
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
			if err := os.WriteFile(out, raw, 0o644); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s  (%.1f MB, brand %s)\n", out, float64(len(raw))/1e6, b.Name)
			return nil
		},
	}
	c.Flags().StringVarP(&out, "out", "o", "", "output file (default: beside the source, .html)")
	c.Flags().StringVar(&work, "work", "", "keep the Quarto project here, for debugging")
	return c
}
