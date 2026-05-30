# Deck format reference

A pracq deck is a single `.md` file. Top of file: optional YAML frontmatter.
Body: one or more cards separated by `---` on its own line.

## Frontmatter (optional)

```yaml
---
name: My Deck Display Name
tags: [tag1, tag2]
---
```

- If omitted, the deck's display name = the filename stem.
- Tags render as small pink pills in the UI.

## Card anatomy

Every card starts with `# ` (single h1). Optional `[difficulty]` and `Q:`
prefixes come after the `#`.

### Free-recall card

```markdown
# What's the zero value of a map?
nil. You must `make()` it before writing.
```

### Free-recall with explicit difficulty

```markdown
# [hard] What does this Go snippet print?
…
```

Difficulty levels: `air` (easiest), `easy`, `medium` (default), `hard`.

### Multiple choice

```markdown
# Q: Which is NOT a built-in Go type?
- [ ] int
- [x] decimal
- [ ] complex64
- [ ] rune
> `decimal` isn't a built-in; use `math/big` or a third-party lib.
```

- `Q:` prefix is recommended for MCQ (parser strips it on render).
- Exactly one `- [x]` for the correct answer.
- Optional explanation as a `> ` blockquote on the line after the choices.

### Combined: difficulty + MCQ

```markdown
# [hard] Q: For which k does the system have infinitely many solutions?
- [ ] 1
- [ ] 2
- [ ] 3
- [x] 4
> Lines are multiples when k = 4.
```

## Card-separator rules

```markdown
# first card
back

---

# second card
back
```

The `---` must be on its own line. Blank lines around it are recommended for
readability but not required.

## Markdown in answers

Glamour renders the answer / back with full Markdown support: **bold**,
`inline code`, fenced code blocks, lists, links, etc.

````markdown
# How do you check if a slice is empty in Go?
Three ways:

```go
if len(s) == 0 { … }
if s == nil  { … }    // only if you care about nil specifically
```

Use `len(s) == 0` unless you need to distinguish nil from empty.
````

## Comments & noise

Anything before the first `# ` heading (other than frontmatter) is ignored.
You can drop notes-to-self at the top of a file.

## Card hashing & stability

Each card's review state is keyed by a SHA-1 of the normalized question text
(lowercase, whitespace-collapsed). This means you can:

- Edit a card's **answer** freely without losing review history.
- Edit a card's **question** = treated as a new card (history resets).

So if you want to clarify wording without resetting, edit the back only.
