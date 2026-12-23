---
name: mdlive
description: Turn Markdown into a branded, interactive HTML page with one command — one self-contained .html that opens from disk offline on any machine (to send or attach), or a live page served on this machine and reloaded on every save (to show on a screen). Dark by default with a switch to light, the colours, logo and faces of an mdbrand brand bundle, sortable and searchable tables, KPI cards, 3D plots to rotate and {{data…}} values from YAML/JSON/CSV files, the dark palette derived to WCAG contrast. Sibling of mdbrand (which makes the PDF from the same source). Use INSTEAD of hand-writing HTML, CSS or JavaScript pages, calling Quarto or pandoc for HTML, or linking libraries from a CDN. Load when asked for a web page, HTML report, página, informe web, interactive or live document, a page to show on a screen or send as one file, or the screen version of a document mdbrand builds as a PDF.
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
mdlive build charla.md --slides-pdf     # also charla.pdf: the slides, a page per screen
mdlive build charla.md --video          # also charla.mp4: the talk click by click (ffmpeg)
mdlive build post.md --theme ../theme   # dressed in a site theme: colours, CSS, header, footer
mdlive serve report.md --browser vivaldi  # live: rebuilt and reloaded on save
mdlive serve charla.md --share            # a talk the room follows on its phones
mdlive serve informes/                    # every .md under it, from one index
mdlive serve charla.md --present          # a clean app window, already presenting
mdlive example                          # worked pages: informe, datos, arquitectura, superficie
mdlive example informe ./out            # write one and its data/ to start from
mdlive doctor                           # what is missing and how to install it
```

Start a new page from the nearest example rather than from an empty file:
its front matter is right and it shows the syntax of what it uses.

Exit status 0 is a page written; anything else is an error on stderr, with
the fix named. `mdlive <cmd> --help` is the full manual.

A build that stops also says so in the page, so whoever opens it sees it at
once. `build` writes the page with a red banner on top ("MDLIVE BUILD
FAILED", the file and time, the message, and the source lines around a line
it names), and the last good build below, said as such. With no earlier
page, the banner is the whole page. `serve` shows the same banner over the
last good page. The next good build removes it. A `--site` page keeps the
last good build, untouched, because it is published as written.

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
  on charts). Set it: `es` for Spanish.
- `toc: true`, `toc-depth`, and `number-sections: true` (or mdbrand's
  `numbersections: true`) at the top level. Keys inside `mdbrand:` other
  than `brand` (style, reference, confidential…) are mdbrand's and ignored.
- `date`: an ISO date (`2026-11-29`) is printed in `lang`
  ("29 de noviembre de 2026"); free text ("29 de noviembre de 2026 (rev. 3)")
  is printed as written.
- `: Caption` under a table captions it; `::: {.keep}` and other mdbrand page
  controls are accepted and do nothing on a page.
- Pictures are found beside the source; keep them in the source's folder.
- The brand's logo goes above the title, in both themes: an SVG keeps its
  colours where they read on dark and has the others lightened; a PNG or JPG
  sits on a light plate in the dark theme.
- The brand: `--brand` > front matter > `~/.config/mdlive/config.yaml`
  (`brand:`), else mdbrand's configuration. Bundles are mdbrand's own, found in
  `--brands-dir`, `MDLIVE_BRANDS_DIR`, mdlive's or mdbrand's `brands_dir`.
- The dark ground is the brand's `slides.background` when it is dark
  (12:1 or more from white), with `slides.logo` as the logo there; else
  #15181B. Every colour is derived against it and the check measures both
  themes, so a brand's dark needs no other setting.
- The brand's `slides.art` (mdbrand's key: the picture its decks bleed to
  the right edge of the title and section slides) does the same on the
  slides here: full height on the right, at most 45% of the slide, the
  words beside it. In the light theme those slides keep the brand's
  `slides.background`, the dark the art was made to fade into. The page as
  read does not show it. An opaque PNG (mdbrand takes no JPEG) goes in as
  JPEG; a PDF art is mdbrand's alone and stays out. A photo's credit goes
  inside the picture, so it travels with it.
- A display face of one weight (Bebas Neue) is fetched whole and set for
  every weight, so headings are never a faked bold.
- A page published on a site says what it is to search engines and link
  previews (LinkedIn, Slack, X) from top-level keys, which mdbrand reads as
  pandoc metadata and ignores:

  ```yaml
  title: La flota en noviembre
  description: Cifras del mes y lo que viene      # meta description, og:description
  canonical-url: https://example.org/live/flota/  # link rel=canonical, og:url
  image: og.png                 # og:image; a path is read against canonical-url
  robots: index, follow
  favicon: /favicon.svg         # the site's; a file beside the source goes inside
  ```

  `title` is og:title; an `image` makes the preview a large card;
  og:site_name is the host of `canonical-url` (example.org) and og:locale
  is `lang` (es-ES → es_ES). A path
  in `image` with no `canonical-url`, or a `canonical-url` that is not a
  whole address, stops the build: a preview needs the whole address.
  Every page says `<meta name="generator" content="mdlive vX.Y.Z">`.
- Warnings go to stderr, one line each starting `mdlive: warning: `; a
  quiet build writes only its result line to stdout. A script that
  publishes can fail on any stderr.
- On a static host the page is one file and needs no server. Its scripts,
  styles and faces are `data:` URIs and Vega compiles with eval, so a
  Content-Security-Policy must allow `script-src 'unsafe-inline'
  'unsafe-eval' data:`, `style-src 'unsafe-inline' data:` and
  `font-src data:` on the page's path.
- For a site with several pages, `--site` splits the libraries, faces and
  pictures (the logo, a slide's background) out, shared by every page and cached by the browser for good (a page drops from 3 MB
  to ~40 KB). The page must be under the directory; `--base` is where the
  site serves `<dir>/_mdlive/`. The page is checked as the site serves it:

  ```sh
  mdlive build live/flota/index.md --site static/live \
    -o static/live/flota/index.html --base /live/_mdlive/
  mdlive site refs static/live/flota/index.html   # its files, for a pre-commit
  mdlive site gc static/live                      # files no page uses; --apply removes
  ```

  Shared files are named by their content: rebuilding writes the same bytes,
  and pages from different mdlive versions share a directory safely. Serve
  `_mdlive/*` with `Cache-Control: public, max-age=31536000, immutable`.
  Its CSP: `script-src 'self' 'unsafe-inline' 'unsafe-eval'`, `style-src
  'self' 'unsafe-inline'` (libraries set styles at run time), `font-src
  'self' data:` (Quarto's heading-anchor icon), `img-src 'self' data:`
  (a favicon beside the source, and small icons, stay inside the page).
- A site dresses every page the same way with a theme: a folder, kept with
  the site (never in mdlive), given with `--theme <dir>` on build and serve.
  The brand still gives the logo and the faces; the page is still dark with
  a switch to light, and every check runs on both with the theme on. Each
  file is optional:

  ```text
  theme/
    theme.yaml    colours per scheme, which win over the derived ones
    site.css      the site's CSS, loaded after all of mdlive's
    header.html   above the page; footer.html below it
  ```

  ```yaml
  # theme.yaml — every key optional; one left out is derived, as without a theme
  dark:
    ground: "04070C"
    text: "CBD5E1"
    heading: "E6EDF7"
    link: "38BDF8"
    code: "22D3EE"        # inline code, on surface
    surface: "151D2B"     # behind code
    muted: "AAB4C4"       # the contents, labels
    quote: "AAB4C4"
    rule: "rgba(148, 180, 220, 0.18)"   # the page's lines; rgb()/rgba() allowed here only
    accent: "38BDF8"
  light:
    ground: "F8FAFC"
    # … the same keys
  palette: [38BDF8, 4ADE80, FBBF24, C084FC]   # charts' series, in order
  ```

  `palette` is the charts' series colours (Vega-Lite, Plotly, Mermaid) and
  wins over the brand's `figures.palette`: the site's colours, kept with the
  site, while the bundle's stay for mdbrand's PDF. Each is held to 3:1 on
  each scheme's ground; two closer than 30° in hue stop the build.

  A key it does not know stops (`dark.qoute` — did you mean dark.quote?),
  and so does any colour that carries words under 4.5:1 on what it is set
  on, naming the nearest colour that reads: `dark.quote #6B7687 reads at
  4.39:1 on dark.ground #04070C, under 4.5:1. Fix: set dark.quote: #6D788A,
  the nearest that reads`. A surface
  that sinks the code highlighting stops the same way. Charts, diagrams and
  the pause screen take the theme's ground, text, link and accent; the rule
  stays on the page.

  `header.html` and `footer.html` are HTML as written (inline style and
  script too), with `{{title}}` and `{{meta.<key>}}` from the front matter
  filled in and escaped; a key the front matter lacks stops. They are
  hidden while presenting. `site.css` styles them on mdlive's custom
  properties, which hold the colour of the scheme on screen:
  `--mdlive-ground`, `--mdlive-text`, `--mdlive-heading`, `--mdlive-link`,
  `--mdlive-accent`, `--mdlive-code`, `--mdlive-surface`, `--mdlive-muted`,
  `--mdlive-quote`, `--mdlive-rule`, `--mdlive-brand`. The header sits in
  `.mdlive-site-header`, the footer in `.mdlive-site-footer`; both are
  already in the text column, so a theme adds no side padding of its own.
  A theme's `heading` colours the page's title too (without one, the title
  takes the brand's primary).

  ```html
  <!-- header.html -->
  <nav class="site-bar"><a href="{{meta.back}}">← Volver</a> {{title}}</nav>
  ```

  ```css
  /* site.css */
  .site-bar { background: var(--mdlive-surface); border-bottom: 1px solid var(--mdlive-rule); }
  .site-bar a { color: var(--mdlive-link); }
  ```

  A picture site.css draws must be a `data:` URI or an address the site
  serves: the page does not carry files beside the theme.
- What a page must not name — a client, a lab's real data, internal keys,
  a product not to be named outside — stops the build. Lists in
  `~/.config/mdlive/config.yaml`, for every page and per brand, and in the
  source:

  ```yaml
  # ~/.config/mdlive/config.yaml
  forbid:                       # every page
    - pattern: '\bPROJ-\d+\b'    # a Go regular expression, as written
  forbid_brand:
    amplia: [Acme, Internal Tool]   # pages built with --brand amplia
  ```

  ```yaml
  mdlive: {forbid: [Acme]}      # in the source's front matter
  mdbrand: {forbid: [Globex]}   # the PDF's list holds on the page too
  ```

  A plain entry is a word or phrase, whole and in any case. The source,
  its front matter, every data file it reads and every word of the built
  page (hidden ones too, and titles, alt texts, meta) are searched; each
  hit names its file and line. A config.yaml that does not parse stops
  every build, rather than leaving the guard off.

## Running serve from an agent

`serve` never exits on its own. Run it in the background, without opening a
browser on the user's desktop unless asked, and read the URL from its output:

```sh
mdlive serve report.md --no-open        # prints the http://127.0.0.1:PORT/ URL
```

It listens on localhost only. `--listen 0.0.0.0:PORT` exposes it to the
network: only when the user asks for that.

Each file has its own port, the same on every run, so the user's tab and
bookmarks keep working and a tab left open reloads itself when the server
comes back. A `serve` of a file that is already served prints
`… already served by another mdlive serve; opened it` and exits 0: do not
start a second one, use that URL.

A folder (`mdlive serve informes/`) is one server for every `.md` under it:
an index at `/`, each page at `/<path>.md/`, built the first time it is
opened and rebuilt on save from then on. Hidden folders, `node_modules` and
`vendor` are left out. `--share` takes one file, not a folder.

## The browser check

Every build and every `serve` rebuild opens the finished page in headless
Chrome, in the dark theme and the light one, at 390 px (a phone) and 1280 px,
and **stops** on:

| Finding | What to do |
|---|---|
| a block that drew nothing, or axes with no marks; a table that did not become sortable (mdlive's defect: report it) | the chart's data has rows, and the fields it plots are columns of it |
| text under 4.5:1 (3:1 if large) on its ground | a colour written in raw HTML: take it out; if it names code or mdlive, report it |
| the page wider than the screen | a width written in raw HTML: take it out; a long URL: shorten it or put it in a code block |
| a request off the page (`https://…`) | download the file beside the source and link it |
| an error or exception in the browser console | the chart spec it names, or raw `<script>`: take it out |
| a face that failed to load | `mdlive doctor`, or clear `~/.cache/mdlive/fonts` |
| a forbidden word in the page that the source does not spell out | an entity or link in the source, the brand, a diagram or an include |

Each finding names the theme, the heading it is under and a sample of the
text. Never work round one by changing the check: fix the page. Without Chrome
the build warns that the page was not checked; install it.

Tables scroll sideways in their own box on a phone, and so does a chart wider
than the screen; the page itself never does.

## Presenting: slides

Every page can be shown as slides: **P** or the *Presentar* button (bottom
right) presents in the window, **F** fills the screen and back, the arrows,
space, PageDown or a clicker step, **T** switches the theme, **S** opens the
speaker's notes, **Esc** returns to the page. On a tablet a finger swiped
left or right steps (not over a 3D scene, a chart or a box that scrolls
sideways, which keep their drag) and a ✕ in the corner returns to the
page. In a talk (`style: slides`), a phone or tablet turned on its side
presents, from the slide being read, and upright again is the page; the
first touch on the slides fills the screen (Android; an iPhone has no
full screen for a page). A page that is not a talk stays a page when
turned, to read a wide table. On a slide: **B** or **.**
pauses on a slow animated scene in the brand's colours, the time and day
at the centre in the page's language and the logo in the corner (a
different scene each time, fading to another every few minutes; still for
a viewer who asks for reduced motion), and **W** or
**,** blacks the screen (any key brings the slide back),
a number then **Enter** goes to that slide, **L** turns the pointer into a
laser dot with a fading trail, **D** draws on the slide (mouse, pen or
finger; **C** wipes it), **O** shows every slide to jump to one, **?**
lists the keys; a bar along the bottom shows how far the talk has gone, and
the brand's logo opens the title slide. The title block is the first slide, a `#`
section its cover, each `##` section one slide, laid out at 1280 × 720 and
zoomed to the screen. Charts, tables and 3D keep working on the slide. The
URL carries the slide (`#slide-4`), so `mdlive serve` stays on it on save.

mdbrand's deck syntax, so one source makes the PDF deck and the live one:

````markdown
---
mdlive:
  style: slides       # or mdbrand: {style: slides}: a talk
  duration: 20        # minutes, mdlive only: the speaker's window keeps pace
---

# A section           <!-- a cover slide -->

## A slide

:::: columns
::: column
left
:::
::: column
::: incremental
- revealed one per click
- after the first
:::
:::
::::

. . .

after a pause, on the next click

::: notes
what to say: never shown, on the page or on a slide
:::

```{.go code-line-numbers="1-3|5|7-9"}
code whose lines light up group by group, one click each (reveal's syntax)
```
````

- A slide with clicks still to come shows dots beside its number, one per
  part, the shown ones filled (`●●○`); they go on the last part, and never
  print in `--slides-pdf`. A click that reveals nothing (a pause with nothing
  after it) stops the build, naming the slide and the click.
- **`--video`** writes the talk as an MP4 beside the page (needs ffmpeg):
  every click, 1920 × 1080, dark theme, no sound, no counter or toolbars.
  With `duration:` each slide stays its share of the talk, split between its
  clicks; without, 4 s a click. A scene's or a terminal's click plays its
  motion first, as in the room. For a screen that loops the talk, or a page
  that plays it; to record yourself speaking, use a screen recorder.
  The `::: notes` become subtitles, verbatim: `charla.srt` beside it (what
  YouTube and LinkedIn take) and a track inside it in the page's `lang`, two
  lines of 42 at most. A slide whose notes do not read at 15 characters a
  second is held longer, with a warning. Notes written as stage directions
  read as such: write them as what you would say.
- A slide too long for the screen shrinks its text to fit, down to 18 px
  of 26; titles keep their size. Past that, each click brings what it reveals
  into view, a click with nothing left to reveal pages down, ▾ marks more
  below and ▴ more above: a clicker reaches the end of any list. A page
  breaks between rows, paragraphs and items, never across one; a long
  table's header stays on top while its rows scroll; going back from the
  next slide opens this one at its end.
  The check walks every page of every slide presented and stops if one
  starts with a line, a row or an item cut at its top, or a row half under
  the stuck header (a figure taller than the screen is cut by necessity).
- **In a talk (`style: slides`), a slide that does not fit 1280 × 720 even at
  18 px, with every step shown, stops the build**, by number, title and
  pixels; one that fits only shrunk warns with its size. Fix either by
  splitting it with another `##` or cutting it. A page that is not a talk warns
  once, listing its slides that would take more than 3 screens presented. A page that is not a talk
  may be presented too; nothing is held to the screen there.
- **S, the speaker's notes:** a second window, for the laptop while the
  page goes to the projector. It shows the slide's `::: notes` (or says it has
  none), the next slide's title and first words, a timer with *Reiniciar*,
  the clock and the slide and step. Keys work in either window. It works from
  the `.html` on disk and under `mdlive serve`, where it finds the page again
  after each reload; allow pop-ups for the page if the browser blocks it.
  With `duration:` it also says whether you run behind or ahead of the time
  this slide should start at (its share of the talk), red or green past half
  a minute, and the timer turns red past the end.
- **Notes jotted during the talk:** under `mdlive serve`, the speaker's
  window has a box under the notes. **A** (or a click) opens it, **Enter**
  keeps the note on this slide and hands the keys back to the slides,
  **Shift+Enter** is a new line, **Esc** leaves it. A note goes to
  `charla.talknotes.jsonl` beside `charla.md`, never into the source, so the
  room's screen does not reload; it shows under the slide's notes, after a
  reload too. After the talk, move them into each slide's `::: notes`:

  ```sh
  mdlive notes charla.md           # where each note would go; writes nothing
  mdlive notes charla.md --write   # into charla.md; the notes file is kept as
                                   # charla.talknotes.merged-<time>.jsonl
  ```

  A note goes to the slide titled as when it was jotted; a slide renamed
  since, or two slides with that title and neither at its number, stops it,
  naming the fix. From the `.html` on disk the box is off: there is nowhere to
  write.
- A slide's background, reveal's syntax on its heading:
  `## Title {background-color="#0b3d91"}` (its words turn white or near
  black, whichever reads) or `{background-image="photo.jpg"
  background-opacity="0.5"}` (`background-size`, `background-position` too).
  A picture warns: whether words read over it is not measured. Once you
  have looked at it in both themes, say so on the slide, naming that
  picture: `{background-image="photo.jpg" background-checked="photo.jpg"}`
  silences it; swap the picture and it warns again.
- reveal's fragments, one click each: `[words]{.fragment}` or
  `::: {.fragment}` appears; with `.fade-out` it goes, `.semi-fade-out`
  dims, `.strike` crosses out, `.grow`/`.shrink` scale, `.highlight` turns
  the brand's colour, `.highlight-red|green|blue` that colour, and
  `.highlight-current-…` only for its click. `fragment-index="2"` puts
  several on one click. On the page they read as plain text.
- `code-line-numbers="1-3|5|7-9"` on a code block numbers its lines and, on
  a slide, lights one group per click, the rest dimmed; a leading `|`
  starts with every line lit. On the page every line reads. A group that is
  not lines (`1-3|x`) stops the build.
- A Vega-Lite or Plotly chart grows on its slide to fill the height left,
  and is back at its page size on the page; one in a column, or a D2 or
  Mermaid diagram, keeps its size.
- **`mdlive serve charla.md --share`**: the room follows the talk. It
  serves to the local network and prints a `http://<ip>:<port>/?follow`
  address per network (LAN, VPN); whoever opens it sees the slide and step
  you show, as you click, and who joins late starts where you are. Only
  this machine leads. Other machines get the page and its media, never the
  `.md`, its data or a hidden file beside it.
- Start from `mdlive example charla`.

## Coloured words

The same marks as mdbrand, so one source colours the same words in the PDF
and on the page:

```markdown
Una frase con [palabras de acento]{.accent}.

| Partida   | Bloque             |
|:----------|:-------------------|
| Licencias | **[Verde]{.ok}**   |
| Viajes    | **[Rojo]{.ko}**    |
| Formación | **[Gris]{.muted}** |
```

`.accent` is the brand's accent; `.ok` green, `.ko` red, `.muted` grey, and
a bundle redefines them or adds its own under `colors.named`. Each is moved,
in its own hue, until it reads at 4.5:1 on each theme's ground. A class one
slip from a colour (`.kO`, `.okk`) stops the build with "did you mean", and
so does a colour on a block (`::: {.ok}`): colours are for words. Other
classes are left alone.

## Numbered figures and references

mdbrand's labels (pandoc-crossref) number the page too, so one source reads
the same in the PDF and on the screen:

```markdown
# Arquitectura {#sec:arq}

La @fig:flujo resume el paso de una lectura y la [@tbl:nodos] da las cifras.

![Flujo de una lectura](diagrams/flujo.d2){#fig:flujo}

: Lecturas por pasarela {#tbl:nodos}
```

- `{#fig:x}` on a picture, a `.d2`, `.vl.json` or `.plotly.json` link, or a
  fence (```` ```d2 {#fig:x caption="…"} ````); `{#tbl:x}` on a table's
  caption; `{#sec:x}` on a heading. `@fig:x`, `[@fig:x]` and `-@fig:x` (the
  number alone) refer to them; Quarto's own `{#fig-x}`/`@fig-x` work too.
- Printed in the page's `lang` as mdbrand prints them: «la figura 1» in a
  sentence (lower case, as the RAE asks), «Figura 1: …» under the figure
  (en, es, de, fr, it, pt, pt-BR, ca, nl: «Abbildung 1», «tableau 1»; other
  languages take Quarto's words). `crossref:` of yours wins.
- **A reference to a label nothing carries stops the build**, with its line;
  so does a labelled figure without a caption (nothing to number), and an
  `@sec:x` to a section with no number: add `numbersections: true`, take
  `{-}`/`.unnumbered` off its heading, or name the section in words.

## Formulas

TeX between `$…$` (in a line) or `$$…$$` (on its own), as in mdbrand:

```markdown
La media es $\bar{x} = \frac{1}{n}\sum_{i=1}^{n} x_i$.

$$
\mathrm{P}(A \mid B) = \frac{\mathrm{P}(B \mid A)\,\mathrm{P}(A)}{\mathrm{P}(B)}
$$ {#eq:bayes}

Según la @eq:bayes, …
```

- Written as MathML, which the browser draws itself: nothing loaded, offline,
  no script (Quarto's default fetched MathJax from a CDN, and the check
  stopped the page). It uses the system's math face: Cambria Math on Windows,
  STIX on macOS, TeX's on Linux.
- `{#eq:x}` numbers a display formula, «(1)», and `@eq:x` prints «la ecuación 1».
  In a talk (`style: slides`) it stops the build, as in mdbrand, whose decks
  number nothing: write the reference out («la ecuación de la energía»).
- A formula wider than a phone scrolls on its own; the page does not.

## Tables and data

Every table on the page sorts by any column (click a header: ascending,
descending, back to the source's order), and one of more than ten rows gets a
search box. Numbers sort as numbers in the page's `lang` (`1.234,5` in
Spanish); a last row whose first cell is bold (`**Total**`) stays last, and is
hidden while a search is on. Nothing to write for it.

Data comes from files, with mdbrand's syntax, so one source makes both the
PDF and the page. Files in `data/` beside the source (YAML, JSON, CSV, TSV),
or the roots in `mdlive: {data: …}` (else `mdbrand: {data: …}`):

````markdown
La flota tiene {{data.flota[GW-05].nodos}} nodos en su pasarela mayor.

```table
source: flota                 # data/flota.yaml; or rows: [id, id] to pick and order
where: {region: Norte}        # equality only
columns: {id: Pasarela, nodos: Nodos, consumo: {label: Consumo, unit: W, decimals: 1}}
sort: -nodos                  # one field; - descends
total: [nodos, consumo]       # an exact Total row
caption: Pasarelas por nodos
```

![Ventas mensuales](data/ventas.csv)
````

- Never type a table whose rows are in a data file; never copy a number from
  one into prose: `{{data.file.key}}`, `{{data.file[id].field}}`.
- A link to a data file alone on its line is the whole file as a table.
- A key, id or column that is not there stops the build listing the real ones.
- A number from the data prints as written with the page's decimal mark:
  `24.0` is `24,0` in Spanish, in prose and in tables. Thousands marks only
  where asked, `decimals:` on a column (`3.125`), so a year or a postcode
  reads as written. Quote a value that only looks like a number (`"1.10"`).
  `1.065` (a thousands dot, as INE writes) is left as written. A CSV column
  with `1.333.535` or `1,90` in it reads its dots as thousands, so its total
  is right; a `1.065` in a column that does not say stops a total,
  `decimals:` or a sort — write `1065` or `1,065`.
- A chart reads the same rows with `"data": {"name": "flota"}`.

## Key figures: kpi

A row of cards, drawn at build time (no script), sized to fit any screen:

````markdown
```kpi caption="Situación a 30 de noviembre"
- label: Nodos conectados
  value: data.flota[GW-05].nodos   # a data path, a number or a text
  delta: 12.5                      # optional: signed, with an arrow
  delta_unit: "%"
  note: frente a octubre
- label: Consumo medio
  value: 13.65
  unit: W
  decimals: 1
  delta: -0.8
  better: down                     # a fall is good: green; up (default) or none
```
````

- Numbers print in `lang`: `3.125`, `1.250.000`, `13,7`, `−0,8`, the same
  as mdbrand prints them in the PDF. A figure keeps the decimals it is
  written with (`13.60` prints `13,60`); `decimals` overrides them.
- A change is green when it goes the `better` way and red otherwise, both held
  to 4.5:1 on the card, and always carries its sign and arrow too.
- A value from the data files: write its path, never copy the figure.
- An unknown key, a missing label or value, or a `delta` that is not a number
  stops the build. mdbrand has no kpi block: in the PDF it shows as code.

## Charts: Vega-Lite

Interactive charts (tooltips, zoom, a selection in one view filtering
another), drawn in the reader's browser from libraries inside the page. The
syntax is mdbrand's, so the same source makes the PDF figure:

````markdown
```vegalite caption="Ventas mensuales por región"
{
  "data": {"url": "data/ventas.csv"},
  "mark": {"type": "line", "point": true},
  "encoding": {
    "x": {"field": "mes", "type": "temporal", "title": "Mes"},
    "y": {"field": "importe", "type": "quantitative", "title": "Importe"},
    "color": {"field": "region", "type": "nominal"},
    "tooltip": [{"field": "region"}, {"field": "importe"}]
  },
  "params": [{"name": "zoom", "select": "interval", "bind": "scales"}]
}
```

![Distribución de latencias](charts/latencia.vl.json)
````

- Fences: `vegalite`, `vega-lite`, `vega`, `vl`; `caption="…"`. Side files:
  `.vl.json`, `.vl.yaml`, linked as a picture.
- **Data is inlined at build time.** `data.url` is a local CSV, TSV or JSON,
  relative to the source (a fence) or to the spec file (a link). Separator
  `,` `;` or tab is detected; with `;`, `1250,5` reads as a number. A BOM is
  stripped. These stop the build, naming the chart and its heading: a remote
  URL (download it into `data/`), a missing file, Latin-1 (save as CSV
  UTF-8), a row with a different number of fields, a file with no rows.
- **Every field the chart plots must be a column of its data**: a typo stops
  the build with the nearest column ("did you mean"), unless a `transform`
  makes the field. A plotted column mixing numbers and text (`12`, `n/d`)
  stops too, since Vega would drop the text in silence.
- Leave `width` out of a single view: it fills the column. Composed views
  (`vconcat`, `hconcat`, `facet`, `repeat`, `layer`) need a `width` per child.
- Interactivity is Vega-Lite's own: `tooltip` in `encoding`; zoom and pan with
  `"params": [{"name": "z", "select": "interval", "bind": "scales"}]`; a brush
  that filters another view with `{"name": "brush", "select": "interval"}`
  plus `"transform": [{"filter": {"param": "brush"}}]` in the other.
- **A slider or a menu that drives the chart** is a param with `bind`, used
  in a filter or an encoding. It takes the brand's colour, and keeps the
  reader's value when the theme switches:
  `"params": [{"name": "umbral", "value": 19, "bind": {"input": "range", "min": 17, "max": 23, "step": 0.5, "name": "Temperatura mínima "}}]`
  with `"transform": [{"filter": "datum.temperatura >= umbral"}]`; a menu is
  `{"input": "select", "options": ["P0", "P1"]}`.
- **Every chart answers the pointer**: bars, lines, areas and points show
  the fields of their `encoding` without a `tooltip`; lines and areas get
  transparent points so every value is a target. Write `tooltip` to choose
  the fields or their `format`. A `rect` mark (a heatmap) needs its own
  `"tooltip": true`: rect is left out because a selection brush is one.
- **Numbers and dates in the page's `lang`**: `1.250,5`, `febrero`, `1 ene
  2026` for `es`; tables for es, ca, de, fr, it, nl, da, pt, and numbers for gl
  and eu. A chart with dates in a language with no month names (gl, eu…) stops
  the build: write the axis labels yourself (`labelExpr`, or a nominal field).
  A time axis ticks in that language's order and clock too: `4 ene`, `lun 5`,
  `febrero`, `16:00`; an axis `format`, a `timeUnit` or `labelExpr` of yours
  is kept.
- **A label on a mark must read on the mark**: a slice's 25 or a bar's value
  is measured against the colour under it, in both themes, and stops the
  build under 4.5:1. In a layer the text inherits the top `color`, so it
  prints in its slice's own colour: put `color` on the arc layer only, and
  the labels past the slices (`radius` beyond `outerRadius`).
- **The brand fills what the spec leaves unset**: series colours
  (`figures.palette`, else primary and link, then hues turned from the
  primary, each held to 3:1 on the theme's ground and 30° apart), axis and
  label colours, the body face, 12–13 px labels, a transparent ground. Any
  `config` or `color` in the spec wins. Each chart is drawn again in the other
  theme's colours when the reader switches.

### A chart told step by step

`steps=N` on the fence (or `{steps=N}` after a link) makes the chart take N
clicks in a talk; each sets the spec's param `step` (0 before the first, N
after the last, which is what the page and the PDF show):

````markdown
```vegalite steps=2
{"params": [{"name": "step", "value": 0}],
 "data": {"url": "data/ventas.csv"},
 "mark": "line",
 "transform": [{"filter": "datum.serie === 'real' || step >= 1"}],
 "encoding": {"opacity": {"condition": {"test": "step >= 2", "value": 1}, "value": 0.2}}}
```
````

`steps=N` without a param `step`, or a param `step` without `steps=N`,
stops the build: the clicks would change nothing.

## 3D plots: plotly

Rotate, zoom and hover in 3D, with Plotly drawn from inside the page (only a
page with a 3D block carries it, about 2 MB). For 2D, use a vegalite block:
a 2D trace type here stops the build.

````markdown
```plotly caption="Nivel de señal (dBm) en la planta baja"
data:
  - type: surface          # scatter3d, surface, mesh3d, cone, streamtube,
    source: cobertura      #   isosurface, volume
    x: x                   # with source:, a string names a column
    y: y
    z: rssi
    colorbar: {title: {text: dBm}}
layout:
  scene:
    xaxis: {title: {text: x (m)}}
    zaxis: {title: {text: RSSI (dBm)}}
```

![Sensores](plots/sensores.plotly.json)
````

- A figure is Plotly's own `data`, `layout` and `config`, as YAML or JSON.
  Fences: `plotly`, `plot3d`. Side files: `.plotly.json`, `.plotly.yaml`.
- `source:` on a trace reads a data file (the name a ```table uses). Then
  `x`, `y`, `z`, `u`, `v`, `w`, `value`, `intensity`, `i`, `j`, `k`, `text`,
  `hovertext`, `customdata`, `ids`, `marker.color`, `marker.size` and
  `line.color` may name columns. A colour such as `marker.color: red` stays a
  colour.
- **A surface from rows:** with `x`, `y` and `z` all columns, one row per grid
  point, mdlive builds the grid, sorting each axis. A missing point stops the
  build. For a hole you mean, write the row with `z` empty.
- These stop the build, naming the plot and its heading:
  - a field not in the data ("did you mean");
  - text in a numeric array, or numbers and text mixed;
  - arrays of different lengths;
  - a trace with nothing to draw;
  - a ragged `z`;
  - an unknown top-level key.
- **The brand fills what the figure leaves unset**, through a Plotly template:
  text, grid, series colours, a transparent ground. It is redrawn on a theme
  switch, keeping the camera the reader turned. `layout.template` replaces it.
  Numbers use the page's decimal mark. Colour scales stay Plotly's (Viridis
  and the like), which read in both themes.
- The toolbar, its messages and month names are in the page's `lang` (es, de,
  fr, it, nl, pt; ca and da get month names, with the toolbar in English).
- **A plot never uploads its data.** Plotly's "Share chart" button, which posts
  the figure to its cloud, is always off; `config.showSendToCloud: true` or a
  `config.plotlyServerURL` stops the build.
- Leave `width` out: the plot follows its column. Under 600 px its colour bars
  go under the scene. `layout.height` is the plot's height on the page; left
  out, it is 480 px, and on a slide it gives back down to 320 px before the
  text shrinks, so a line above the scene still fits.

## Diagrams: D2

Architecture, flows, sequences and state, rendered at build time into the
page, once per theme. Same syntax as mdbrand:

````markdown
```d2 caption="Flujo de una orden"
direction: down
api: API { auth: Autenticación; pedidos: Pedidos }
cola: Cola {shape: queue}
api.pedidos -> cola: publica
```

![Despliegue en planta](diagrams/planta.d2)
````

- Needs `d2` on the PATH (`mdlive doctor`). `@import` resolves against the
  source's folder (a fence) or the .d2's own (a link).
- **The brand colours it** in both themes: shapes in tints of the primary,
  words and strokes in the text colour, every fill held to 4.5:1 under its
  words. Setting `theme-id` or `theme-overrides` in the .d2 turns that off.
- **Sizing is the tool's.** A diagram shows at d2's own size, shrunk to the
  800 px column when wider. If that would take its labels under 11 px the
  build stops with the fixes in order: `direction: down` for a sideways one,
  `layout-engine: elk`, fewer or shorter labels, split it. Do not set font
  sizes to get round it.

## Scenes: a diagram told click by click

An architecture, a flow, a sequence or a state machine, explained the way
it is told in a room: each step is one click of the presentation (back
undoes it), and on the page a bar steps, plays in a loop and rewinds.

````markdown
```scene caption="Quién llega a la base de datos"
d2: |                       # or: diagram: diagrams/acceso.d2
  direction: right
  cliente: Cliente
  intruso: Intruso
  fw: Cortafuegos
  api: API
  db: Base de datos
  cliente -> fw -> api -> db
  intruso -> fw
steps:
  - packet: {path: [cliente, fw, api, db], label: "GET /lecturas", outcome: ok, reply: "200 OK"}
    say: "La petición llega y la respuesta vuelve por el mismo camino"
    log: "09:40 cliente 198.51.100.4 → /lecturas 200"
  - packet: {from: intruso, to: fw, label: "SYN", outcome: blocked}
    focus: [intruso, fw]
    say: "Una IP fuera de la lista: cortada sin respuesta"
  - packet: {path: [cliente, fw, api], label: "clave ✗", outcome: rejected}
    repeat: 5
    count: {on: api, label: "intentos", of: 5}
  - state: {api: degraded}
    badge: {on: api, text: "cuenta bloqueada"}
    dim: [db]
  - zoom: [fw, api]
    highlight: [fw]
  - zoom: all
    state: {db: down}
```
````

What a step can do, any number of these at once:

| Key | Does | Lasts |
|---|---|---|
| `packet: {from, to}` or `{path: [a, b, c]}` | a dot travels d2's own arrows, label on it; `labels: [x, y]` one per hop (a key swapped on the way); `n: 2` the second arrow between the same two | the step |
| `outcome: ok \| blocked \| rejected` | arrives green ✓; stops red ✕ at the last shape; arrives and bounces back to the first ↩ | the step |
| `reply: "200 OK"` (or `true`) | the answer travels back the same way | the step |
| `focus: [a, b]` | the rest dims (the packet's own path stays lit); `focus: none` | the step |
| `dim: [a]`, `highlight: [a]` | dims these / rings them in the accent | the step |
| `badge: {on: a, text: "…"}` | a label under a shape | the step |
| `say: "…"`, `log: "…"` | the step's sentence under the diagram / a line added to the log below it | step / grows |
| `show: [a, "a -> b"]`, `hide: [a]` | build the diagram up part by part: what a later step shows starts hidden, and an arrow shows when both its ends do | from then on |
| `state: {a: down \| degraded \| off \| ok}` | a shape fails (red, dashed, ✕), degrades, goes dark, or is back | from then on |
| `count: {on: a, label: "intentos", of: 5}` | a counter on a shape, +1 a repeat (`add: n`, `value: n`, `clear: true`); red at `of` | from then on |
| `zoom: [a, b]` / `zoom: all` | the camera closes in on them / back to the whole | from then on |
| `at: a` | a ring marks the current state, and walks the arrow to the next (a state machine) | from then on |
| `board: name` / `board: root` | switch to a d2 layer or scenario: before and after | from then on |
| `repeat: 5` | the step's packets five times, fast (a brute force) | the step |
| `speed: 0.5` | this step at half speed (a slow motion for the moment that matters); `2` double | the step |

- **The tempo:** `speed: 0.7` beside `d2:` slows the whole scene (packets,
  camera, fades and the page's ▶); a step's own `speed:` multiplies it. From
  0.25 to 4; anything else stops the build.
- **Names are d2's ids,** a nested one in full (`red.fw`); an arrow is
  `"a -> b"`. A name that is not in the diagram stops the build with the one
  meant ("did you mean"); so does a packet between two shapes no arrow joins
  (send it by `path:` through the ones between). A packet against the arrow
  travels it backwards: a reading coming home needs nothing more.
- **A sequence** is a d2 `shape: sequence_diagram`: `show:` each message as
  its step comes and send a packet along it.
- **Sizing is the tool's,** as for any diagram; in a talk (`style: slides`)
  the scene grows to the slide, so it is measured there (1120 × 400 px at
  most). Two panels side by side rarely fit: make them two boards.
- The colours are the brand's: `ok`/`ko` of `colors.named`, the accent, the
  text on its surface; the check measures every step's words in both themes.
- Motion is skipped (each step lands at its end) for a reader who asks the
  system for less motion, and in the check. `--video` films it: the packet
  travels, the command is typed, at the talk's pace, on top of the click's
  own time on screen.
- **mdbrand** prints the diagram as written: the PDF is the scene at rest.

## A terminal replayed

````markdown
```terminal title="demo"
$ mdlive build informe.md
informe.html  (2.3 MB, brand amplia)
$ mdlive serve informe.md
serving http://127.0.0.1:20431/
```
````

Each command is typed on its click and its output follows: a live demo that
cannot fail in front of the room, with nothing run. On the page it shows
whole, with the bar to replay it. Another prompt: `prompt="PS>"`; slower
typing: `speed=0.6`.

## Diagrams: Mermaid

Every Mermaid type (flowchart, sequence, state, class, ER, gantt, pie…),
drawn at build time in headless Chrome, once per theme, in the brand's
colours and body face. The page carries the SVG, not Mermaid.

````markdown
```mermaid caption="Ciclo de un aviso"
flowchart TD
  s[Sensor] --> g[Gateway] -->|MQTT| p[Plataforma]
```
````

- Needs Chrome or Chromium on the PATH (`mdlive doctor`).
- A diagram that does not parse stops the build with Mermaid's own message
  and the block's heading.
- Wider than the 800 px column with labels under 11 px once shrunk stops the
  build: `flowchart TD` instead of `LR`, shorter labels, or split it.
- For architecture with containers, prefer D2; Mermaid for sequences, states,
  gantt and quick flows.

Do **not** paste raw HTML or `<script>` into the source to get a figure the
blocks above do not draw: it bypasses the brand, the dark theme and the
offline guarantee. An Observable cell (```` ```{ojs} ````) stops the build:
its library loads from a CDN when the page opens. A chart's params with
`bind` give the slider or the menu.

## Install

```sh
mdlive skill install          # this file into ~/.claude/skills/mdlive/
mdlive skill install --force  # after upgrading the binary
```
