# mdlive — design

Status: proposal, before any code. Decisions marked **decided** were taken with
the owner; the rest are open until the first milestone settles them.

## What it is

A Go CLI that turns Markdown into a branded, interactive HTML page: charts you
can hover, brush and filter, diagrams, tables with search and filters, 3D
plots, key figures. It is mdbrand's sibling for the screen. mdbrand makes the
PDF and refuses an HTML export; mdlive makes the page and never makes a PDF.

It exists for the same reason mdbrand does. An AI can write any HTML, and
almost all of it fails in silence: a library that loads from a CDN and is
missing offline, a chart with no data, a number printed `30,000` in a Spanish
report, orange words on a beige box. **A page that would reach its reader
broken must stop the build, naming the fix.** The page is opened in a real
browser before it is declared done.

Non-goals: a site generator, a theme designer, a notebook, a dashboard
server with live data, arbitrary JavaScript written by the author. The blocks
are a closed catalogue; the closure is what makes the page checkable.

## Decisions

- **decided** Public repository, MIT, `github.com/carlosprados/mdlive`. Like
  mdbrand: licensed fonts and client logos never enter it.
- **decided** Quarto is the engine, as pandoc and XeLaTeX are mdbrand's: a
  required dependency that `mdlive doctor` names with its install command.
  A spike (Quarto 1.11.9, 2026-11-29) showed what it gives and what it does
  not; see *Why Quarto, and what it lacks*.
- **decided** mdbrand is not split. mdlive reads `brand.yaml` with its own
  tolerant reader of the keys it uses, and ignores the ones only mdbrand
  reads (`page:`, `slides:`, `thesis:`, `diagrams:`…). It adds no key of
  its own: mdbrand stops on an unknown key (its invariant 19), so a bundle
  must stay valid for both.
- **decided** Two ways to deliver the same page, with the same interactivity:
  - `mdlive build doc.md`: one `.html` that works opened as a file, offline,
    on any machine. Every library, datum and font inside it.
  - `mdlive serve doc.md`: a local server, live reload on save, and the
    browser the owner names opened on it. For his own screen or a shared one.
- **decided** No Observable JS. An `{ojs}` cell stops the build, in `build`
  and in `serve`, naming the catalogue block that does the same. Quarto
  disables it on `file://`, and over HTTP its runtime (Quarto 1.11) fetches
  its whole library, d3, Plot and Inputs among it, from jsdelivr as the page
  opens: offline every cell is an error. Plot also takes neither a brand nor a
  number format from outside. A chart's own controls (a Vega-Lite param with
  `bind`) do what its sliders and menus did. (It was first meant for `serve`
  only, on the belief that Plot and Inputs were bundled; they are not.)
- **decided** Charts are interactive: Vega-Lite (tooltips, zoom and pan,
  legend filter, a selection in one chart filtering another) and Plotly for
  3D (rotate, zoom).
- **decided** Every page has a light and a dark theme and a switch between
  them; **dark is the default**. The reader's choice is remembered in the
  browser, for every mdlive page; mdlive keeps it itself, since Quarto
  forgets it on a page opened from disk. See *Light and dark*.

## Why Quarto, and what it lacks

What the spike measured, on a synthetic billing report:

| | Quarto alone |
|---|---|
| Build | 5 s, pandoc 3.10 inside |
| Mermaid | native, rendered in the browser |
| `_brand.yml` | headings and body faces, text and link colours |
| `embed-resources` | inlines `<script src>`, CSS and pictures at build time |
| Observable `Inputs.table`, `Plot` | fetched from jsdelivr by the runtime: **every cell an error offline** |
| Observable on `file://` | **disabled**, every cell replaced by an error |
| `require("vega-embed")`, `import` from a notebook | fetched from a CDN at view time: **blank offline, exit 0** |
| Brand on figures | none: Mermaid orange text on beige (2.4:1), d2's blue, Plot's Tableau palette, Vega's Helvetica |
| Locale in a Spanish page | Plot axes `160,000`; Vega months `February` |
| D2 (data-intuitive extension) | unsized: one diagram's labels ~6 px, an animated one half a screen tall |
| Size | 15 MB, of which ~10 MB are the two Google faces, every weight and script, URL-encoded |
| Checks | none. A chart cell that returned the wrong value printed `Object {…}`, exit 0 |

Vega, Vega-Lite, Vega-Embed and Plotly loaded through `<script src>` were
inlined by `embed-resources` and the page worked whole on `file://` with the
network cut. That is the route the catalogue takes.

So mdlive is to Quarto what mdbrand is to pandoc: the decisions taken once,
the traps turned into behaviour, the result read back.

## Pipeline

```
doc.md ─► parse front matter, find blocks ─► render what renders at build time
        (D2 → SVG, data files → JSON)  ─► write doc.qmd + _brand.yml + assets
        ─► quarto render ─► page ─► open in headless Chrome and check
        ─► build: one file          serve: served from memory, reloaded
```

The author writes Markdown, not `.qmd`: mdlive owns the Quarto side, so a
Quarto upgrade or a change of engine does not reach the document.

Libraries (Vega 6, Vega-Lite 6, Vega-Embed 7 — the versions mdbrand draws with —, Plotly 4 (its gl3d bundle), the table component)
are vendored into the binary with `//go:embed` at pinned versions, written
beside the `.qmd` and referenced by relative path: `embed-resources` inlines
them in `build`, the server serves them in `serve`. No page fetches a CDN.
About 6 MB on the binary; their licences (BSD-3, MIT) allow it.

## Blocks

A fenced block per kind, with attributes in the info string as in mdbrand.

| Block | What it draws | Interactivity |
|---|---|---|
| ```` ```vega-lite ```` or a `.vl.json` | Vega-Lite spec, data inline or from `data/` | tooltips, zoom/pan, legend filter, cross-chart selection |
| ```` ```d2 ```` or a `.d2` | D2, rendered to SVG at build time | sized and branded per theme |
| ```` ```scene ```` | a D2 diagram told click by click | packets, outcomes, focus, build-up, states, counters, camera, boards; a step per click |
| ```` ```terminal ```` | a session replayed | a command per click, typed |
| ```` ```mermaid ```` | every Mermaid diagram type, rendered at build time | none (an SVG per theme) |
| ```` ```table ```` | a data file or a Markdown table | search across rows, sort by any column |
| ```` ```kpi ```` | key figures as cards | none |
| ```` ```plotly ```` (or `plot3d`) | Plotly surface, scatter or mesh from data | rotate, zoom, hover |

What the build does for each, and why:

- **Brand where the author did not choose** (mdbrand's invariant 21): a
  Vega `config` filled only where the spec is silent; d2
  `theme-overrides`; Mermaid `themeVariables`; Plotly's layout and
  colourway. Fills take the primary; text on it is held to 4.5:1 and lines to
  3:1, darkened in the same hue when short.
- **Locale** (mdbrand's invariant 20): Vega gets `config.locale` with
  d3-format and d3-time-format tables for the page's `lang`; Plotly its
  decimal and thousands marks (month names and the toolbar stay English); the table formats numbers by `lang`. A dated chart in a language
  with no tables stops rather than print English.
- **Sizing for a screen**: a figure's text is measured in CSS px at the
  page's measure and held to a band (labels 11–16 px by default). D2's
  scale is set from the SVG, never left to the browser.
- **Data**: `data/` files read as mdbrand reads them: separator detected,
  BOM stripped, a field a chart plots must be a column of the data, a
  remote URL refused. Inlined as JSON, so `file://` never fetches.

## Brand

From the bundle (`--brand`, front matter, configuration — flag > front matter
> configuration, as mdbrand's invariant 6):

- colours: `primary`, `text`, `rule`, `link`, `accent`, `colors.named`;
- logo: `logo`;
- faces: **`fonts.office`**, not `fonts.body`/`fonts.display`. A page, like a
  .docx, is set on the reader's machine, and `fonts.office` is already the
  bundle's answer to "faces a reader can have": free faces (Inter,
  Montserrat, Roboto Mono for Amplía). A desktop licence such as Gotham's
  does not cover a web page. The woff2 files are fetched once from Google
  Fonts into a cache, cut to the weights used and Latin + Latin Extended,
  and embedded: the spike's 10 MB of faces should be under 300 KB.

## Light and dark

Dark by default, a switch in the page's header, and the choice kept in
`localStorage` (wrapped in try/catch: a private window has none, and the
page must still open dark). Quarto has the mechanism: a `light` and a `dark`
theme, the first listed is the default, and its own toggle.

What Quarto does not do, and mdlive must:

- **A dark brand nobody wrote.** `brand.yaml` has one set of colours, for
  paper, and cannot take a dark set: mdbrand would stop on the new key. So the
  dark theme is derived: a near-black ground, text lightened in its own hue
  until it reads at 4.5:1 (Amplía's grey `5D6266` is 3.4:1 on black), the
  primary kept where it passes (Amplía's orange passes as a fill and as
  words on dark, where it fails on white) and lightened where it does not.
  The derivation is deterministic and tested, like mdbrand's darkened accent.
  The ground is the brand's own dark where it has one: `slides.background`,
  which mdbrand already puts behind a deck's cover and sections, when it sits
  at 12:1 or more from white; else #15181B. With it comes `slides.logo`, the
  mark drawn for that ground. Both are mdbrand's keys, so the bundle stays
  one file for both tools, and a page on a site sits on the site's ground.
- **Figures follow the switch.** Theming the page leaves every figure in the
  colours it was drawn with: a white chart in a dark page. Vega is embedded
  again with the dark `config`; Plotly is drawn again with the
  other template, keeping the camera the reader turned to; Mermaid is drawn
  again with its dark `themeVariables`; D2 is rendered twice at build time
  (light and dark SVGs, d2 has `dark-theme-overrides` for exactly this) and
  the switch shows one. D2's own `prefers-color-scheme` block follows the
  operating system, not the switch, so it is not the mechanism.
- **Checked in both.** The browser check runs every test once per theme:
  contrast, empty blocks and console errors after the switch, both ways.

## The check: a real browser

After every build, mdlive opens the page in headless Chrome over the
DevTools protocol (`chromedp`, no Node) and stops the build on:

- an uncaught exception or a console error;
- any request to a host other than the page's own (the offline promise);
- a block that drew nothing: each block is wrapped with
  `data-mdlive-block`, and each must hold an `svg` or a `canvas` with an
  area, or a table with rows;
- text under 4.5:1 against its background, computed on the rendered styles;
- horizontal overflow at 390 px wide (a phone) and at 1280 px;
- a face the page asked for that `document.fonts` did not load.

Each names the block by its heading and kind, and the fix. What cannot be
measured is said as a warning, and nothing measured is let through by a flag.

## Commands

```
mdlive build doc.md [-o doc.html]       one self-contained page
mdlive serve doc.md [--browser chrome|vivaldi|firefox] [--port N] [--listen addr]
                                        live page; localhost unless --listen
mdlive doctor                           Quarto, d2, Chrome: version and install command
mdlive example [name]                   worked examples, written out of the binary
mdlive skill install [--force]          SKILL.md for agents
```

`serve` rebuilds on a change to any file the build read (watching
directories, as mdbrand's `-w` does, since editors save by rename) and tells
the page to reload over server-sent events. A failed build keeps the last
good page on screen and shows the error over it. `--browser` runs the named
browser's binary with the URL in a new window; without it, `xdg-open` (Linux)
or `open` (macOS). `--listen 0.0.0.0` is the only way the page leaves the
machine.

## Agents

As mdbrand: `SKILL.md` embedded in the binary, every block with a copyable
example, `--help` as the manual, examples written out by `mdlive example`.
The skill tells an agent which block answers which question (a trend, a
share, a flow, a ranking, a lookup) so a page is rich by choice of block,
not by hand-written JavaScript.

## Layout

```
main.go                 //go:embed SKILL.md, vendored libraries, examples
cmd/                    cobra commands; help text is the manual
internal/brand/         the tolerant reader of brand.yaml
internal/blocks/        each block: parse, render at build time, check
internal/data/          data/ files
internal/quarto/        the .qmd and _brand.yml written, quarto render
internal/check/         headless Chrome checks
internal/serve/         server, watch, reload, browser launch
internal/run/           external commands, with their output on failure
testdata/               fixtures that must come out clean; traps/ that must fail
```

## Milestones

1. **Skeleton.** `build` and `serve` of plain Markdown through Quarto with the
   brand; browser launch; reload. `doctor`.
2. **Charts.** Vega-Lite vendored, branded, localised, sized; data files.
3. **The check.** chromedp, the list above, the traps for each.
4. **Diagrams.** D2 sized and branded, animated boards; Mermaid themed and
   held to contrast.
5. **Tables, KPIs, 3D.**
6. **Observable refused**, a chart's controls instead.
7. **Agents and release.** SKILL.md, examples, README, CI, GoReleaser.
8. **Publishing.** A `--site` output for enredando.me's Hugo, with the
   libraries shared between pages instead of inlined in each; agreed with
   that site's maintainer. **done** The self-contained page is split after
   it is rendered (large inline scripts and styles, `data:` scripts,
   stylesheets and faces), not rendered differently: one render, and
   the check sees the split page, served as the site will serve it.
   Names are the content's hash, so rebuilds are byte-identical and
   versions coexist; `site refs` and `site gc` keep the directory.

## Presenting

- **decided** Any page can be presented: P or a button shows it as slides,
  Esc returns. Not a second format (Quarto's reveal.js would need the brand,
  the themes, the blocks and the check redone): the slide is the page's own
  elements, one set at a time, laid out at 1280 × 720 and zoomed to the
  screen. The title block is the first slide, a `#` section a cover, a `##`
  section a slide: mdbrand's deck syntax, with its columns, pauses,
  incremental lists and notes, so one source makes both decks.
- **decided** A source that says `style: slides` (under `mdlive` or
  `mdbrand`) is a talk, and the browser check holds every slide, each step
  shown, to 1280 × 720. A slide's text shrinks to fit, down to 18 px of
  26, headings fixed: fitting only shrunk warns (how small reads is a
  judgement), not fitting at 18 px stops (measured). Any other page may
  overflow a slide: clicks then follow each revealed step and page down,
  since a clicker cannot scroll.
- **decided** Slides show in the window; F fills the screen. Full screen
  on P was lost on every serve reload (it needs the reader's gesture) and
  hid the speaker's own window.
- **decided** S opens the speaker's notes in a second window: the notes,
  the next slide's title and first words, a timer, the clock. The window is
  a document written by the page, talking only by postMessage: no server,
  so it works from disk; it greets the page every second, so a page reloaded
  by serve finds it again. No live picture of the next slide: that loads the
  whole page twice, charts and all, to say what its title says.
- **decided** `mdlive.duration` (minutes, under mdlive only: mdbrand stops
  on a key it does not know) paces the talk in the speaker's window: each
  slide is due at its share of the time. Anything but a positive number
  stops.
- **decided** `serve --share` lets a room follow a talk on its phones, over
  the reload channel serve already has: the speaker's page posts its slide
  and step, the server passes on just those numbers to pages opened with
  ?follow. Only loopback may post, and other machines get the page and its
  media only, never the files beside the source. No server of its own, no
  cloud: the room's network.
- **decided** Slide backgrounds in reveal's syntax. On a colour the words
  are inked white or near black by contrast, so a colour cannot hide them;
  on a picture the build warns, since that is not measured.
- **decided** Code steps line by line with reveal's and Quarto's
  `code-line-numbers="1-3|5"`, so a reveal source works as written. Quarto's
  HTML keeps only the numbering, so a filter that runs before Quarto's keeps
  the groups; a group that is not lines stops in Go, since an error in a
  filter does not stop quarto render.
- **decided** On a slide with room left, Vega-Lite and Plotly charts in
  the flow share it, growing their own height (a Vega view's height, a
  Plotly relayout), never redrawn from nothing; back on the page they are
  their written size. D2 and Mermaid keep theirs: their labels are
  measured at that size.
- Known: chart labels keep their page size on a slide.

## Settled after the first review

- **decided** The table is a component of our own, in VanJS: sort by any
  column and search across the rows. A few KB against Tabulator's ~400 KB,
  in the owner's stack. Column filters and pagination come only if a real
  page needs them.
- **decided** Mermaid is rendered at build time, in the same headless Chrome
  the check uses, to an SVG per theme: 2.7 MB less per page, its text
  measurable like D2's, and nothing to run in the reader's browser.

## Open

- Whether a page may carry a PDF link built by mdbrand from the same source.
