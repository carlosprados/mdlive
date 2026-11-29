package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/carlosprados/mdlive/internal/quarto"
	"github.com/carlosprados/mdlive/internal/run"
)

func doctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check what mdlive needs, and say how to install what is missing",
		RunE: func(cmd *cobra.Command, _ []string) error {
			w := cmd.OutOrStdout()
			missing := 0
			if v, err := quarto.Version(); err != nil {
				missing++
				fmt.Fprintf(w, "  ✗ quarto   %v\n", err)
			} else {
				fmt.Fprintf(w, "  ✓ quarto   %s\n", v)
			}
			// Needed by d2 blocks, and later by the browser check.
			for _, t := range []struct{ name, why, how string }{
				{"d2", "D2 diagrams", "https://d2lang.com/tour/install"},
			} {
				if p := run.Look(t.name); p != "" {
					fmt.Fprintf(w, "  ✓ %-8s %s\n", t.name, p)
				} else {
					fmt.Fprintf(w, "  - %-8s not installed; needed for %s: %s\n", t.name, t.why, t.how)
				}
			}
			chrome := ""
			for _, b := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"} {
				if p := run.Look(b); p != "" {
					chrome = p
					break
				}
			}
			if chrome != "" {
				fmt.Fprintf(w, "  ✓ chrome   %s\n", chrome)
			} else {
				fmt.Fprintf(w, "  - chrome   not installed; needed for Mermaid diagrams and to check pages: https://www.google.com/chrome/\n")
			}
			fmt.Fprintf(w, "  brands     %s\n", brandsDir())
			if missing > 0 {
				return fmt.Errorf("%d required tool(s) missing", missing)
			}
			return nil
		},
	}
}
