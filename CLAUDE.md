# CLAUDE.md

Guidance for Claude Code when working in this repository.

## What pracq is

A lightweight Go TUI for flashcards and practice tests. Decks are plain Markdown,
review state is one JSON file, the binary is a single ~16 MB static executable.

Aesthetic is opencode-inspired: violet primary (`#A78BFA`), cyan secondary
(`#7DD3FC`), soft pink for tags, dark blue-grey background. **Do not** reintroduce
orange — the user explicitly dislikes it.

## Architecture

```
main.go                  CLI: run / add / import / import-sat / version / help
internal/
  deck/                  Markdown parser, loader, Card / Deck types
    parse.go             [difficulty] prefix, Q: prefix, MCQ vs free-recall
    loader.go            Walks decks/ and one level of subdirectories
  store/                 Per-card review state + append-only review log
    store.go             JSON persistence, backward-compat with v0 format
    sm2.go               SM-2 lite scheduler (Again/Hard/Good/Easy)
  tui/                   Bubble Tea models
    app.go               Root model, screens, sidebar, dashboard
    add.go               In-app card-add form
    styles.go            Palette, badges, chips, tabs, dividers
  importer/              External-format adapters
    csv.go               front,back[,deck] CSV import
    anki.go              Anki TSV export import
    sat.go               College Board digital SAT PDF → deck importer
decks/                   Bundled / sample decks shipped with the binary
  *.md                   Top-level decks
  sat/                   (Not in repo — generated locally with import-sat)
```

State lives in `~/.pracq/` (`decks/` + `state.json`).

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
```

- `[air | easy | medium | hard]` prefix on the heading is the **intrinsic difficulty**
  (parser/author's assessment of concept difficulty, separate from the user's
  per-review rating). Default = `medium` if omitted.
- `# Q: ...` is for MCQ (the `Q:` is stripped on render).
- Cards separated by `---` on its own line.
- MCQ choices use `- [ ]` / `- [x]` (lowercase x); explanation as `> ...` blockquote.

## Subdecks

Files inside a subdirectory of `decks/` are subdecks. They share a Group. The
TUI synthesizes a virtual `Group · all` deck at load time whose Cards are the
union of all subdeck cards. Review state is keyed by the *original* source deck
name (stored on `Card.SourceDeck`), so studying via the combined deck or the
individual subdeck updates the same state.

Example layout:
```
~/.pracq/decks/
  linux-commands.md       (top-level deck)
  sat/
    test-4-rw.md          (subdeck — Group = "sat")
    test-4-math.md
    ...
```

In the sidebar, the virtual combined deck renders with a `▼` prefix and the
member subdecks are indented underneath.

## Difficulty feature

Every card carries a `Difficulty` field (`air | easy | medium | hard`). It's
parsed from the optional `[level]` prefix on the question heading and rendered
as a colored pill (`◦ air` green, `○ easy` cyan, `● medium` violet, `◉ hard`
rose) in the card-view meta strip. The user's per-review Again/Hard/Good/Easy
rating is *separate* — difficulty is an indicator, not a behavioral input.

## SAT import workflow

The `pracq import-sat <pdfs-dir> [out-dir]` subcommand converts College Board
digital SAT practice PDFs into pracq decks. It uses `pdftotext` (poppler) and
expects the College Board filename convention:

- `sat-practice-test-N-digital.pdf` (questions)
- `sat-practice-test-N-answers-digital.pdf` (answer key)

Output goes to `~/.pracq/decks/sat/` by default — *not* into the repo's
`decks/` folder. The SAT content is copyrighted; the *tool* is what's
distributable, not the content. If the user adds SAT decks to git, they're
doing so for personal use on their own machine.

Difficulty is assigned heuristically by module: Module 1 leans easy→medium,
Module 2 is a mix of easy + hard (the digital test bundles both adaptive paths).

## Version bumping

Every commit auto-bumps the patch number in `main.go:version`. The pre-commit
hook lives in `.githooks/pre-commit`; install it with:

```
git config core.hooksPath .githooks
```

The hook reads the current `version` constant, increments the patch, writes
it back, and re-stages `main.go`.

## Conventions

- **Edits over creates.** Prefer modifying existing files.
- **No comments unless WHY is non-obvious.** Names should explain WHAT.
- **No emojis in code or output** unless the user asks.
- **Tests live next to the code** they cover (`*_test.go`).
- **Parser must stay forgiving.** Don't add strict schema validation — the
  whole point is "open a .md file and paste".
- **Never overwrite user data without checking.** Idempotent seed: if the file
  exists in `~/.pracq/decks/`, leave it alone.

## Common tasks

| Task | How |
|---|---|
| Build | `go build -o pracq .` |
| Run tests | `go test ./...` |
| Lint | `go vet ./...` |
| Import SAT | `./pracq import-sat ~/sat-pdfs/` |
| Add a card via TUI | Run `./pracq`, press `a` on Home |
| Reset all review state | `rm ~/.pracq/state.json` |
| Fresh start | `rm -rf ~/.pracq && ./pracq` |
