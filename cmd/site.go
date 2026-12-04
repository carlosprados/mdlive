package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/carlosprados/mdlive/internal/site"
)

func siteCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "site",
		Short: "The shared files of pages built with --site",
		Long: `Pages built with build --site share their libraries in <dir>/_mdlive/.

  mdlive site refs static/live/x/index.html   the files that page uses
  mdlive site gc static/live                  what no page uses any more
  mdlive site gc static/live --apply          and remove it`,
	}
	refs := &cobra.Command{
		Use:   "refs page.html...",
		Short: "List the shared files a page uses, relative to its site directory",
		Long: `List the shared files each page uses, one per line, relative to the site
directory (_mdlive/<name>), the faces its stylesheets name included. A file
a page names that is not there stops with exit 1: the page would load
without it. For a pre-commit that asks for every one to be committed.

  mdlive site refs static/live/x/index.html`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			seen := map[string]bool{}
			for _, p := range args {
				names, err := site.Refs(p)
				if err != nil {
					return err
				}
				for _, n := range names {
					if !seen[n] {
						seen[n] = true
						fmt.Fprintln(cmd.OutOrStdout(), n)
					}
				}
			}
			return nil
		},
	}
	var apply bool
	gc := &cobra.Command{
		Use:   "gc dir",
		Short: "List, or with --apply remove, the shared files no page uses",
		Long: `List the files in <dir>/_mdlive/ that no .html under <dir> uses, whatever
built it; --apply removes them. Without --apply nothing is touched.

  mdlive site gc static/live
  mdlive site gc static/live --apply`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			unused, err := site.Unused(args[0])
			if err != nil {
				return err
			}
			var size int64
			for _, n := range unused {
				p := filepath.Join(args[0], site.Dir, n)
				if fi, err := os.Stat(p); err == nil {
					size += fi.Size()
				}
				if apply {
					if err := os.Remove(p); err != nil {
						return err
					}
					fmt.Fprintln(cmd.OutOrStdout(), "removed", p)
				} else {
					fmt.Fprintln(cmd.OutOrStdout(), "unused", p)
				}
			}
			verb := "unused; --apply removes them"
			if apply {
				verb = "removed"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%d file(s), %.0f KB %s\n", len(unused), float64(size)/1e3, verb)
			return nil
		},
	}
	gc.Flags().BoolVar(&apply, "apply", false, "remove the unused files (default: only list them)")
	c.AddCommand(refs, gc)
	return c
}
