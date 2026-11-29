---
name: mdlive
description: Turn Markdown into a branded, interactive HTML page with one command — one self-contained .html that opens from disk offline on any machine (to send or attach), or a live page served on this machine and reloaded on every save (to show on a screen). Dark by default with a switch to light, the colours, logo and faces of an mdbrand brand bundle, the dark palette derived to WCAG contrast. Sibling of mdbrand (which makes the PDF from the same source). Use INSTEAD of hand-writing HTML, CSS or JavaScript pages, calling Quarto or pandoc for HTML, or linking libraries from a CDN. Load when asked for a web page, HTML report, página, informe web, interactive or live document, a page to show on a screen or send as one file, or the screen version of a document mdbrand builds as a PDF.
---

# mdlive — a branded page from Markdown

Never hand-write the HTML, a Quarto project or a `<script src>` to a CDN: an
AI-written page fails in silence (a library missing offline, a chart with no
data, a Spanish number printed `30,000`, words that do not read on their
ground). mdlive takes those decisions once, and a page that would reach its
reader broken stops the build, naming the fix.

**PDF, Word, slides → mdbrand. A page for a screen → mdlive.** One source can
build both: `mdbrand: {brand: x}` in the front matter is read by both tools.

## Commands

```sh
mdlive build report.md                  # report.html beside it: one file, offline
mdlive build report.md -o out/page.html
mdlive build report.md --brand none     # no brand bundle
mdlive serve report.md --browser vivaldi  # live: rebuilt and reloaded on save
mdlive doctor                           # what is missing and how to install it
```

Exit status 0 is a page written; anything else is an error on stderr, with
the fix named. `mdlive <cmd> --help` is the full manual.

## The source

Plain Markdown with an optional front matter:

```markdown
---
title: Informe de facturación
subtitle: Octubre 2026
author: Carlos Prados
lang: es
mdbrand: {brand: amplia}   # or mdlive: {brand: amplia}; mdlive's wins
---

## Resumen

Texto, listas, tablas Markdown, imágenes relativas al fichero, código.
```

- `lang` sets the page's language (hyphenation, and number and date formats
  for the charts that come next). Set it: `es` for Spanish.
- Pictures are found beside the source; keep them in the source's folder.
- The brand: `--brand` > front matter > `~/.config/mdlive/config.yaml`
  (`brand:`), else mdbrand's configuration. Bundles are mdbrand's own, found in
  `--brands-dir`, `MDLIVE_BRANDS_DIR`, mdlive's or mdbrand's `brands_dir`.

## Running serve from an agent

`serve` never exits on its own. Run it in the background, without opening a
browser on the user's desktop unless asked, and read the URL from its output:

```sh
mdlive serve report.md --no-open        # prints the http://127.0.0.1:PORT/ URL
```

It listens on localhost only. `--listen 0.0.0.0:PORT` exposes it to the
network: only when the user asks for that.

## Checking the page

The exit code is not the check. Look at the page, in both themes:

```sh
mdlive build report.md
google-chrome --headless=new --window-size=1100,800 \
  --screenshot=dark.png "file://$PWD/report.html"
```

It opens dark. A headless `file://` cannot store the reader's choice, so to
see the light theme use `serve` and the switch in the page's header.

## Not yet there — do not improvise

Interactive charts (Vega-Lite blocks), D2 and Mermaid diagrams, searchable
tables, KPI cards, 3D plots and the automatic browser check are being built
(see DESIGN.md). Until a block exists, do **not** paste raw HTML or
`<script>` into the source to get one: it bypasses the brand, the dark
theme and the offline guarantee. Say the block is not available yet, or
build the PDF with mdbrand, which already draws D2 and Vega-Lite.

## Install

```sh
mdlive skill install          # this file into ~/.claude/skills/mdlive/
mdlive skill install --force  # after upgrading the binary
```
