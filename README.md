# pracq

A lightweight TUI for flashcards and practice tests. Plain-Markdown decks,
one JSON file for review state, single static binary. No runtime, no
`pip install`, no `node_modules`.

## Install

```sh
go build -o pracq .
./pracq
```

## Quick start

On first launch pracq creates `~/.pracq/decks/` and seeds it with the bundled
decks (Linux, Git, Vim, HTTP codes, SQL, Go, Python, regex, networking, Big-O,
and a welcome deck — 463 cards total). The home screen shows a dashboard with
your streak, activity heatmap, and a "study now" suggestion.

Top-level keys:

```
↑↓ / jk      move cursor
⏎            open the highlighted deck
a            compose a new card in-app
r            reload decks from disk
?            help overlay
q            quit
```

During a session: `⏎` reveals, `1-4` rates (Again/Hard/Good/Easy), MCQ uses
`1-9` to pick a choice. `esc` ends the session.

## Adding cards

Three options, all easy:

1. **In-app form.** Press `a` on Home, fill in deck/question/answer, `^s` to save.
2. **Edit a Markdown file.** Open any `~/.pracq/decks/*.md` in your editor.
3. **Import.** `./pracq import deck.csv`, `./pracq import anki-export.txt`, or
   `./pracq import-sat ~/sat-pdfs/` (see below).

## Deck format

```markdown
---
name: My Deck
tags: [study]
---

# What's a goroutine?
A lightweight thread managed by the Go runtime.

---

# [hard] Q: Which is the zero value of a slice?
- [ ] []
- [x] nil
- [ ] make([]T, 0)
> Uninitialized slice is nil; you can still append to it.
```

- Each card starts with `# `.
- Cards separated by `---` on its own line.
- Optional `[air | easy | medium | hard]` prefix sets **intrinsic difficulty**
  (the author's assessment of concept difficulty — separate from your per-review
  rating). Defaults to `medium`.
- MCQs use `- [ ]` / `- [x]` checkboxes with one correct answer; optional
  `> explanation` blockquote after the choices.

## Subdecks

Drop files inside a subdirectory of `~/.pracq/decks/` and pracq groups them.
The TUI synthesizes a virtual `<Group> · all` deck on top of the members:

```
~/.pracq/decks/
├── linux-commands.md
└── sat/
    ├── test-4-math.md
    ├── test-4-rw.md
    └── …
```

Renders as:
```
DECKS
  Linux Commands
  ▼ SAT · all              ← virtual combined; study them all together
    SAT Test 4 — Math
    SAT Test 4 — Reading & Writing
    …
```

Review state is keyed by the source subdeck, so studying via the combined deck
or via the individual subdeck updates the same per-card progress.

## Modes

- **Study** — spaced repetition (SM-2 lite); only cards due now.
- **Cram** — every card, shuffled, no scheduling.
- **Test** — MCQ only, scored.
- **Browse** — flip through, zero pressure.

## Difficulty indicator

Each card carries one of four intrinsic difficulty levels — `air`, `easy`,
`medium`, `hard` — shown as a colored pill in the card meta strip:

| level | color | glyph |
|---|---|---|
| air | green | ◦ |
| easy | cyan | ○ |
| medium | violet | ● |
| hard | rose | ◉ |

This is the author's (or the SAT importer's) assessment of concept difficulty.
Your per-review rating (Again/Hard/Good/Easy) is separate and controls the
SM-2 scheduler. Difficulty is purely an indicator so you can see at a glance
whether you're staring at a softball or a stretch question.

## SAT PDFs → decks

If you have the College Board digital SAT practice PDFs:

```sh
./pracq import-sat ~/Documents/pracq/sat/
```

This walks the directory, pairs each `sat-practice-test-N-digital.pdf` with
its `sat-practice-test-N-answers-digital.pdf`, runs `pdftotext` (poppler)
under the hood, and writes one `~/.pracq/decks/sat/test-N-{rw,math}.md` per
test. Difficulty is assigned heuristically by module.

The SAT content is copyrighted by College Board. The importer is a tool you
run locally for personal study — don't redistribute the generated decks.

## Files

- `~/.pracq/decks/*.md` — your decks
- `~/.pracq/state.json` — review history (SM-2 ease, interval, due, plus an
  append-only review log for streak/heatmap). Delete for a clean slate.

## Build & dev

```
go build -o pracq .   # build
go test ./...          # run tests
go vet ./...           # lint
```

See [CLAUDE.md](CLAUDE.md) for architecture notes and conventions used when
working with Claude Code in this repo.
