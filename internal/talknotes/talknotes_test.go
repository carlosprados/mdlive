package talknotes

import (
	"path/filepath"
	"strings"
	"testing"
)

const talk = `---
title: "A *small* talk"
---

Opening words.

# Part one

## The firewall

Text.

::: notes
- Say why first.
:::

## Numbers

` + "```sh\n## not a slide\n```" + `

Body.

## Numbers

Again.
`

func note(slide int, title, text string) Note { return Note{Slide: slide, Title: title, Text: text} }

func TestMerge(t *testing.T) {
	out, placed, err := Merge([]byte(talk), []Note{
		note(3, "The firewall", "Mention the port."),
		note(1, "A small talk", "Smile."),
		note(5, "Numbers", "Second numbers slide."),
		note(3, "The firewall", "Two lines\nof note."),
	}, "talk.md")
	if err != nil {
		t.Fatal(err)
	}
	want := `---
title: "A *small* talk"
---

Opening words.

::: notes
- Smile.
:::

# Part one

## The firewall

Text.

::: notes
- Say why first.
- Mention the port.
- Two lines
  of note.
:::

## Numbers

` + "```sh\n## not a slide\n```" + `

Body.

## Numbers

Again.

::: notes
- Second numbers slide.
:::
`
	if string(out) != want {
		t.Errorf("merged:\n%s\nwant:\n%s", out, want)
	}
	if len(placed) != 3 || !placed[0].Into || placed[1].Into || placed[0].Slide != 3 || placed[2].Slide != 5 {
		t.Errorf("placed = %+v", placed)
	}
}

func TestMergeStops(t *testing.T) {
	for _, c := range []struct {
		n    Note
		says string
	}{
		{note(9, "Renamed since", "x"), "no slide of talk.md is titled so"},
		{note(9, "Numbers", "x"), "2 slides of talk.md are titled so, and slide 9 is not one of them"},
	} {
		_, _, err := Merge([]byte(talk), []Note{note(3, "The firewall", "fine"), c.n}, "talk.md")
		if err == nil || !strings.Contains(err.Error(), c.says) || strings.Contains(err.Error(), "fine") {
			t.Errorf("%+v: err = %v, want only %q", c.n, err, c.says)
		}
	}
}

func TestMergeCRLF(t *testing.T) {
	src := strings.ReplaceAll("## One\n\nText.\n\n## Two\n\nMore.\n", "\n", "\r\n")
	out, _, err := Merge([]byte(src), []Note{note(1, "One", "n")}, "x.md")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.ReplaceAll("## One\n\nText.\n\n::: notes\n- n\n:::\n\n## Two\n\nMore.\n", "\n", "\r\n")
	if string(out) != want {
		t.Errorf("got %q\nwant %q", out, want)
	}
}

func TestAppendRead(t *testing.T) {
	doc := filepath.Join(t.TempDir(), "talk.md")
	if ns, err := Read(doc); err != nil || ns != nil {
		t.Fatalf("no file: %v %v", ns, err)
	}
	for _, s := range []string{"one", "  two\nlines  "} {
		if err := Append(doc, note(2, "T", s)); err != nil {
			t.Fatal(err)
		}
	}
	if err := Append(doc, note(2, "T", "  ")); err == nil {
		t.Error("an empty note was kept")
	}
	ns, err := Read(doc)
	if err != nil || len(ns) != 2 || ns[1].Text != "two\nlines" || filepath.Base(Path(doc)) != "talk.talknotes.jsonl" {
		t.Errorf("read %+v, %v", ns, err)
	}
}
