package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/carlosprados/mdlive/internal/talknotes"
	"github.com/spf13/cobra"
)

func notesCmd() *cobra.Command {
	var write bool
	c := &cobra.Command{
		Use:   "notes <file.md>",
		Short: "Move the notes jotted during a talk into the source's ::: notes",
		Long: `During a talk under mdlive serve, the speaker's window (S) takes notes: A
or a click in its box, Enter keeps the note. Each goes to x.talknotes.jsonl
beside x.md, never into x.md itself: a change to the source would reload the
room's screen and drop full screen.

After the talk, this moves them into each slide's ::: notes, where the
speaker's window and mdbrand's notes pages show them next time:

  mdlive notes talk.md            show where each note would go; write nothing
  mdlive notes talk.md --write    write them into talk.md, and keep the notes
                                  file as talk.talknotes.merged-<time>.jsonl

A note goes to the slide whose title it was jotted under; a slide renamed
since, or two slides with one title, stops it, naming the fix.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			src := args[0]
			notes, err := talknotes.Read(src)
			if err != nil {
				return err
			}
			if len(notes) == 0 {
				return fmt.Errorf("no notes to move: %s does not exist or is empty. They are jotted in the speaker's window (S) under mdlive serve %s",
					talknotes.Path(src), src)
			}
			raw, err := os.ReadFile(src)
			if err != nil {
				return err
			}
			out, placed, err := talknotes.Merge(raw, notes, filepath.Base(src))
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			for _, p := range placed {
				where := "a new ::: notes"
				if p.Into {
					where = "its ::: notes"
				}
				fmt.Fprintf(w, "slide %d «%s», into %s after line %d:\n", p.Slide, p.Title, where, p.Line)
				for _, n := range p.Notes {
					fmt.Fprintf(w, "  + %s\n", n)
				}
			}
			if !write {
				fmt.Fprintf(w, "\nNothing written. mdlive notes %s --write puts them in %s.\n", src, src)
				return nil
			}
			st, err := os.Stat(src)
			if err != nil {
				return err
			}
			if err := os.WriteFile(src, out, st.Mode().Perm()); err != nil {
				return err
			}
			// Kept, not deleted, and renamed so that a second run does not
			// put the same notes in twice.
			done := talknotes.Path(src)
			kept := done[:len(done)-len(".jsonl")] + ".merged-" + time.Now().Format("20060102-150405") + ".jsonl"
			if err := os.Rename(done, kept); err != nil {
				return errors.Join(fmt.Errorf("the notes are in %s, but %s could not be renamed: rename it before the next talk, or they go in twice", src, done), err)
			}
			fmt.Fprintf(w, "\n%d notes written into %s; the notes file is now %s.\n", len(notes), src, kept)
			return nil
		},
	}
	c.Flags().BoolVar(&write, "write", false, "write the notes into the source (without it, only show where they go)")
	return c
}
