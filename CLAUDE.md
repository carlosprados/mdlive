# CLAUDE.md — working on mdlive

Instructions for an agent working on this codebase. What it is for and where
it is going is in [DESIGN.md](DESIGN.md); how to use it, in
[README.md](README.md).

## The doctrine

mdlive is mdbrand's sibling and inherits its rule: **a page that would reach
its reader broken stops the build, naming the fix.** An AI can write any
HTML, and almost all of it fails in silence — a library from a CDN missing
offline, a chart with no data, a Spanish number printed `30,000`, words that
do not read on their ground. A knob that lets one of those through is the
wrong direction. What cannot be measured warns; what is measured stops.

Pages are dark by default with a switch to light, and every check runs in
both themes.

## Rules

- Code, comments, identifiers, docs and commit messages in English.
- Comments say why, and what a line defends against.
- Tests after implementing, and only where a failure would be silent: the
  colour maths, precedence, parsing. No trivial tests. Tests never depend on
  what the machine has installed.
- `os/exec` is imported only by `internal/run`.
- Never commit or push without being asked; present the change first. No
  `Co-Authored-By` trailers. Every commit is `carlos.prados@gmail.com`.
- Fonts with a licence that forbids it, client logos and client documents
  never enter this repository. `/docs/` (handoffs from other sessions) is
  ignored for that reason. Fixtures use synthetic data.
- A brand bundle is shared with mdbrand: never add a key mdlive reads to
  `brand.yaml`, because mdbrand stops on a key it does not know.

## Working on it

```sh
just build     # ./mdlive
just check     # gofmt, vet, test
just traps     # fixtures build clean, every testdata/traps page stops (needs Chrome)
just install   # into $PREFIX/bin (PREFIX=$HOME/Dropbox/Charlie for the owner)
```

Verifying a change to the page means looking at it, in both themes, not at
the exit code: `mdlive build x.md`, then a headless Chrome screenshot, or
`mdlive serve x.md`.
