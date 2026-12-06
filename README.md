# mdlive

Markdown to a branded, interactive HTML page. The sibling of
[mdbrand](https://github.com/carlosprados/mdbrand): mdbrand makes the PDF,
mdlive makes the page.

**Status: milestones 1–8 of 8.** It builds and serves Markdown
with a brand, dark by default with a switch to light: interactive Vega-Lite
charts, D2 and Mermaid diagrams, sortable and searchable tables, KPI cards, 3D plots and
`{{data…}}` values from data files, and every page checked in headless
Chrome before it is written. A chart's sliders and menus come from Vega-Lite;
Observable JS is refused, since its library loads from a CDN. Released as
binaries for Linux and macOS, and builds pages for a site with their
libraries shared; see [DESIGN.md](DESIGN.md).

```sh
mdlive build report.md                    # report.html: one file, works offline
mdlive build charla.md --slides-pdf       # also charla.pdf: the page presented, a page per screen
mdlive serve report.md                    # served here, rebuilt on every save
mdlive serve report.md --browser vivaldi  # chrome, chromium, vivaldi, firefox, brave, edge
mdlive serve charla.md --share            # the room follows the slides at the ?follow address
mdlive serve informes/                    # every .md under it, one index, one port
mdlive serve charla.md --present          # app window on its own profile, already presenting
mdlive build x.md --site static/live -o static/live/x/index.html --base /live/_mdlive/
mdlive site gc static/live                # shared files no page uses
mdlive example informe                    # a worked page and its data/, to start from
mdlive example charla                     # a talk: P presents the page as slides
mdlive doctor                             # what it needs, and how to install it
mdlive skill install                      # teach an AI agent to drive it
```

mdlive is built for AI agents first: `SKILL.md` is embedded in the binary and
`mdlive skill install` writes it into `~/.claude/skills/mdlive/`.

## What it does now

- **One file to send.** `build` writes a page that holds its styles and fonts
  and opens from disk with no network.
- **Dark first.** Every page opens dark and has a switch to light; the reader's
  browser remembers the choice. The dark colours are derived from the brand's,
  which were chosen for white: each keeps its hue and moves in lightness until
  it reads (WCAG 4.5:1 for words, 3:1 for graphics). The ground is the
  brand's own dark, `slides.background`, when the bundle has one.
- **The brand of an mdbrand bundle.** Colours, logo and `fonts.office`, the
  bundle's faces a reader can have. Keys only mdbrand reads are ignored, and
  mdlive adds none, so one bundle serves both tools. The faces are fetched once
  from Google Fonts, cut to the weights the page sets and the Latin subsets,
  cached, and embedded.
- **Live on your screen.** `serve` opens the browser you name, rebuilds on every
  save of the source, its data or the brand, and reloads it. A save that does
  not build keeps the last good page with the error over it. It listens on
  localhost; `--listen 0.0.0.0:PORT` is the only way it reaches the network.
- **Ready for a site.** `description`, `canonical-url`, `image`, `robots`
  and `favicon` in the front matter give the page its link preview (Open
  Graph, Twitter card) and its icon; the page names the mdlive that wrote
  it. Published on a static host it is still one file and posts nothing
  back. The Content-Security-Policy it needs is in SKILL.md. With `--site`,
  several pages share their libraries, faces and pictures: each drops from 3 MB to ~40 KB, and
  the shared files are named by their content, so a rebuild changes nothing.
- **A site's own look.** `--theme <dir>` dresses every page of a site the
  same way: its colours for each scheme, its CSS, a header and a footer
  with the page's title and front matter filled in. The folder lives with
  the site. Its colours are measured before the build and the page is
  checked in both themes with the theme on; `testdata/theme` is a worked
  one.
- **What must not go out, stops.** A client's name, a lab's real data, an
  internal key: lists in the configuration, per brand, and in the source.
  The source, its data and every word of the built page are searched.

The brand comes from `--brand`, else the front matter (`mdlive: {brand: x}`,
or `mdbrand: {brand: x}` so one source builds both), else the configuration.
Bundles are looked for in `--brands-dir`, `MDLIVE_BRANDS_DIR`,
`~/.config/mdlive/config.yaml`, then mdbrand's own configuration.

## Install

Needs [Quarto](https://quarto.org/docs/get-started/) 1.7 or later.

```sh
go install github.com/carlosprados/mdlive@latest
mdlive skill install
mdlive doctor
```

## Licence

MIT. Fonts and client logos never enter this repository.
