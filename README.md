# pracq

> A lightweight TUI for flashcards and practice tests — plain-Markdown decks, a single static Go binary, no runtime.

pracq keeps your decks as plain Markdown and review state in one JSON file. The whole thing ships as a single static binary — no runtime, no `pip install`, no `node_modules`. Point it at a folder of `.md` files and study.

## Install

```sh
go build -o pracq .
./pracq
```

## Quick start

On first launch pracq creates `~/.pracq/decks/` and seeds it with the bundled decks — Linux, Git, Vim, HTTP codes, SQL, Go, Python, regex, networking, Big-O, and a welcome deck (463 cards total). The home screen shows a dashboard with your streak, activity heatmap, and a "study now" suggestion.

## Top-level keys

| Key | Action |
|---|---|
| `↑↓` / `jk` | Move cursor |
| `⏎` | Open the highlighted deck |
| `a` | Compose a new card in-app |
| `r` | Reload decks from disk |
| `?` | Help overlay |
| `q` | Quit |

During a session `⏎` reveals, `1-4` rates (Again/Hard/Good/Easy), and MCQ uses `1-9` to pick a choice. `esc` ends the session.

## Adding cards

Three options, all easy:

1. **In-app form** — press `a` on Home, fill in deck/question/answer, `^s` to save.
2. **Edit a Markdown file** — open any `~/.pracq/decks/*.md` in your editor.
3. **Import** — `./pracq import deck.csv`, `./pracq import anki-export.txt`, or `./pracq import-sat ~/sat-pdfs/` (see below).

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
- Cards are separated by `---` on its own line.
- An optional `[air | easy | medium | hard]` prefix sets **intrinsic difficulty** — the author's assessment of concept difficulty, separate from your per-review rating. Defaults to `medium`.
- MCQs use `- [ ]` / `- [x]` checkboxes with one correct answer; an optional `> explanation` blockquote follows the choices.

## Subdecks

Drop files inside a subdirectory of `~/.pracq/decks/` and pracq groups them. The TUI synthesizes a virtual `<Group> · all` deck on top of the members:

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

Review state is keyed by the source subdeck, so studying via the combined deck or via the individual subdeck updates the same per-card progress.

## Modes

- **Study** — spaced repetition (SM-2 lite); only cards due now.
- **Cram** — every card, shuffled, no scheduling.
- **Test** — MCQ only, scored.
- **Browse** — flip through, zero pressure.

## Difficulty indicator

Each card carries one of four intrinsic difficulty levels — `air`, `easy`, `medium`, `hard` — shown as a colored pill in the card meta strip:

| Level | Color | Glyph |
|---|---|---|
| air | green | ◦ |
| easy | cyan | ○ |
| medium | violet | ● |
| hard | rose | ◉ |

This is the author's (or the SAT importer's) assessment of concept difficulty. Your per-review rating (Again/Hard/Good/Easy) is separate and controls the SM-2 scheduler — difficulty is purely an indicator, so you can see at a glance whether you're staring at a softball or a stretch question.

## SAT PDFs → decks

If you have the College Board digital SAT practice PDFs:

```sh
./pracq import-sat ~/Documents/pracq/sat/
```

This walks the directory, pairs each `sat-practice-test-N-digital.pdf` with its `sat-practice-test-N-answers-digital.pdf`, runs `pdftotext` (poppler) under the hood, and writes one `~/.pracq/decks/sat/test-N-{rw,math}.md` per test. Difficulty is assigned heuristically by module.

The SAT content is copyrighted by College Board. The importer is a tool you run locally for personal study — don't redistribute the generated decks.

## Layout

- `~/.pracq/decks/*.md` — your decks.
- `~/.pracq/state.json` — review history (SM-2 ease, interval, due, plus an append-only review log for streak/heatmap). Delete for a clean slate.

## Build & dev

```sh
go build -o pracq .   # build
go test ./...         # run tests
go vet ./...          # lint
```

See [CLAUDE.md](CLAUDE.md) for architecture notes and conventions used when working with Claude Code in this repo.

Built by [toeesh](https://github.com/toeeshchaudhary) · MIT licensed
