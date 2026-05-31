# CLAUDE.md

Guidance for Claude Code when working in this repository.

## What pracq is

A lightweight Go TUI for flashcards and practice tests. Decks are plain
Markdown, review state is one JSON file, the binary is a single ~16 MB static
executable.

Aesthetic is opencode-inspired: violet primary (`#A78BFA`), cyan secondary
(`#7DD3FC`), soft pink for tags, dark blue-grey background. **Do not**
reintroduce orange — the user explicitly dislikes it.

## Architecture

```
main.go                  CLI: run / add / import / import-sat / version / help
internal/
  deck/
    parse.go             Markdown parser. Handles [difficulty] prefix, Q: prefix,
                         MCQ vs free-recall, and ![alt](path) image extraction.
    loader.go            Walks decks/ + one level of subdirs in parallel
                         (runtime.NumCPU() workers). Sets Group + SourceDeck.
    parse_test.go        Parser tests (covered: frontmatter, MCQ detection,
                         hash stability, append rendering).
  store/
    store.go             JSON persistence with two parts: per-card State
                         (SM-2 ease/interval/due) + append-only Reviews log
                         (drives streak/today/week/heatmap). Backward-compat
                         loader for v0 single-map format.
    sm2.go               SM-2 lite scheduler (Again/Hard/Good/Easy).
  tui/
    app.go               Root model, screen routing, layout, sidebar, dashboard,
                         deck menu, card view, summary, help.
    add.go               In-app card-add form (textinput + textarea).
    styles.go            Palette + reusable styles (badges, chips, tabs, kind/
                         difficulty pills, sidebar items, progress, dividers).
    imageblock.go        Pure-Go half-block image renderer for inline thumbnails.
                         No external deps; works in any truecolor terminal.
  importer/
    csv.go               front,back[,deck] CSV import.
    anki.go              Anki TSV export import.
    sat.go               College Board digital SAT PDF importer. Uses pdftotext
                         + pdftoppm under the hood. Parallelized per-test.
decks/                   Bundled / sample decks shipped with the binary.
docs/
  format.md              User-facing deck format reference.
  architecture.md        Deeper architecture / data-flow notes.
.githooks/
  pre-commit             Auto-bumps the patch number in main.go on every commit.
```

State lives in `~/.pracq/` (`decks/` + `state.json`). SAT page PNGs (when
imported) land in `~/.pracq/decks/sat/_figures/test-N/page-NN.png`.

## Deck format quick reference

```markdown
---
name: My Deck Name
tags: [tag1, tag2]
---

# [medium] What is a goroutine?
A lightweight thread managed by the Go runtime.

---

# [hard] Q: Which is the zero value of a slice?
- [ ] []
- [x] nil
- [ ] make([]T, 0)
> Uninitialized slice is nil; you can still append to it.

---

# [easy] Q: The bar graph shows…
- [x] 39
- [ ] 25
- [ ] 48
- [ ] 50
> Choice A is correct.
![figure](_figures/test-4/page-34.png)
```

- `[air | easy | medium | hard]` prefix on the heading is the **intrinsic
  difficulty** (parser/author's assessment of concept difficulty, separate
  from the user's per-review rating). Default = `medium` if omitted.
- `# Q: ...` is for MCQ (the `Q:` is stripped on render).
- Cards separated by `---` on its own line.
- MCQ choices use `- [ ]` / `- [x]` (lowercase x); explanation as `> ...`
  blockquote.
- `![alt](path)` anywhere in the card body attaches a figure. Parser strips
  it and stores the path on `Card.Image`. Path is resolved relative to the
  deck file's directory.

## Subdecks

Files inside a subdirectory of `decks/` are subdecks. They share a Group.
The TUI synthesizes a virtual `Group · all` deck at load time whose Cards
are the union of all subdeck cards. Review state is keyed by the *original*
source deck name (stored on `Card.SourceDeck`), so studying via the combined
deck or via the individual subdeck updates the same state.

Example layout:
```
~/.pracq/decks/
  linux-commands.md       (top-level deck)
  sat/
    test-4-rw.md          (subdeck — Group = "sat")
    test-4-math.md
    _figures/
      test-4/
        page-01.png       (referenced by image-bearing cards)
        ...
```

In the sidebar, the virtual combined deck renders with a `▼` prefix and the
member subdecks are indented underneath.

## Difficulty feature

Every card carries a `Difficulty` field (`air | easy | medium | hard`). It's
parsed from the optional `[level]` prefix on the question heading and
rendered as a colored pill in the card-view meta strip:

| level | color (style) | glyph |
|---|---|---|
| air | `colOK` (emerald) | `◦` |
| easy | `colSecondary` (cyan) | `○` |
| medium | `colPrimary2` (light violet) | `●` |
| hard | `colBad` (rose) | `◉` |

The user's per-review Again/Hard/Good/Easy rating is *separate* — difficulty
is an indicator, not a behavioral input.

## Figure / image support

Two-tier system. `Card.Image` holds an optional relative path to a raster
image (PNG/JPG/GIF — anything Go's `image.Decode` registers).

1. **Inline thumbnail (always-on, all terminals):** `tui.RenderImageBlocks`
   in `internal/tui/imageblock.go` decodes the image with `image/png` etc.,
   box-averages it down to fit a target cell area while preserving aspect
   ratio, and emits one Unicode `▄` per terminal cell with `\x1b[38;2;…;
   48;2;…m` truecolor fg+bg. Each cell encodes 2 pixel rows (top→fg,
   bottom→bg). Output is plain text + ANSI, no protocol-specific gunk.
   Thumbnails are cached on `Root.imgCache` by absolute path so re-renders
   are free.

2. **Full-quality on demand (`o` key in card view):** detects Kitty via
   `$KITTY_WINDOW_ID` / `$TERM` and runs `kitten icat --hold --align=center
   <path>` via `tea.ExecProcess`. Bubble Tea cleanly releases + restores the
   terminal; `--hold` waits for any keypress before returning. Outside Kitty
   it falls back to `xdg-open` (Linux) / `open` (macOS) — fires the user's
   default image viewer in a new window via `cmd.Start()` (non-blocking).

## SAT import workflow

The `pracq import-sat <pdfs-dir> [out-dir]` subcommand converts College
Board digital SAT practice PDFs into pracq decks. Tools required (both
poppler): `pdftotext` (text extraction) and `pdftoppm` (page → PNG).

Filename convention assumed:
- `sat-practice-test-N-digital.pdf` (questions)
- `sat-practice-test-N-answers-digital.pdf` (answer key)

Output goes to `~/.pracq/decks/sat/` by default — *not* into the repo's
`decks/` folder. The SAT content is copyrighted; the *tool* is what's
distributable, not the content. If the user adds SAT decks to git, they're
doing so for personal use on their own machine.

The importer:
1. Pairs every `…-N-digital.pdf` with its `…-N-answers-digital.pdf` (anchored
   regex — don't match `scoring-sat-practice-test-N-digital.pdf`).
2. Runs `pdftoppm -png -r 90 <pdf> <out>/_figures/test-N/page` to render
   every page as PNG. Scans the output dir to learn pdftoppm's actual
   filename padding (`page-01.png` for ≤99 pages, `page-001.png` for ≥100).
3. Parses questions by walking the linear pdftotext output looking for
   `A) B) C) D)` quartets; stem = text since previous quartet. Tracks page
   number via form-feed counting (pdftotext emits `\f` between pages).
4. Skips the per-section `DIRECTIONS` block (R&W: ends at "single best
   answer."; Math: ends at "your circled answer.").
5. Parses answer key — `Choice X is the best answer` (R&W) or `Choice X is
   correct` (Math).
6. Merges by `section:module:question_num`, attaches page PNG to Math cards
   unconditionally + to R&W cards whose stem mentions a figure/graph/table.
7. Tests run in parallel across `runtime.NumCPU()` workers — 1m → 11s on
   8 tests.

Difficulty heuristic by module:
- Module 1, Q1–Q4: `air`
- Module 1, Q5–Q10: `easy`
- Module 1, Q11–Q22: `medium`
- Module 1, Q23+: `hard`
- Module 2, Q1–Q22: `hard` (assume harder adaptive variant first)
- Module 2, Q23+: `easy` (easier adaptive variant)

## Version bumping

Every commit auto-bumps the patch number in `main.go:version`. The pre-commit
hook lives in `.githooks/pre-commit`; the repo is already configured with:

```
git config core.hooksPath .githooks
```

The hook reads the current `version` constant, increments the patch, writes
it back, re-stages `main.go`, and prints a one-line confirmation. It's
sh-portable (works under bash/zsh).

## Conventions

- **Edits over creates.** Prefer modifying existing files.
- **No comments unless WHY is non-obvious.** Names should explain WHAT.
- **No emojis in code or output** unless the user asks. Use Unicode block-
  drawing glyphs (`▌ ▼ › ◆ ◇ ● ○ ◉ ◦ ▣ ▄`) instead.
- **Tests live next to the code** they cover (`*_test.go`).
- **Parser must stay forgiving.** Don't add strict schema validation — the
  whole point is "open a .md file and paste". Unknown lines become part of
  the back/explanation; unknown frontmatter fields are ignored; the entire
  optional `[difficulty]` prefix is best-effort.
- **Never overwrite user data without checking.** Idempotent seed: if the
  file exists in `~/.pracq/decks/`, leave it alone. `seedBundled` in
  `main.go` skips any file the user already has.
- **Parallelize CPU-bound work** when the dataset is non-trivial. Loader and
  SAT importer both fan out across `runtime.NumCPU()`.

## Common tasks

| Task | How |
|---|---|
| Build | `go build -o pracq .` |
| Run tests | `go test ./...` |
| Lint | `go vet ./...` |
| Import SAT | `./pracq import-sat /home/toeesh/Documents/pracq/sat` |
| Add a card via TUI | Run `./pracq`, press `a` on Home |
| Reset all review state | `rm ~/.pracq/state.json` |
| Reset SAT figures | `rm -rf ~/.pracq/decks/sat/_figures` |
| Fresh start | `rm -rf ~/.pracq && ./pracq` |
| Re-extract SAT decks | `rm -rf ~/.pracq/decks/sat && ./pracq import-sat …` |

## When the user asks for something

- **"Make X cooler"** → bias toward more visual richness (badges, colored
  bars, section headers, more content density) rather than bigger fonts or
  emojis. The aesthetic budget is high.
- **"Add Y feature"** → implement, run, verify with a tiny in-tree preview
  if useful, then commit. Don't ask for confirmation on greenfield work —
  the user said `go bonanzas` and reaffirmed "no clarifying questions".
- **"Make it faster"** → time the actual bottleneck first; don't assume.
  The loader was already at 17ms when the user complained about "fuck ton
  of time" — the real issue was the 1.5s splash timer.
- **"Scrape / extract from PDFs"** → use the existing `pdftotext`/`pdftoppm`
  pipeline. Author tools, not redistributable content.
