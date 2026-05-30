---
name: Regex Patterns
tags: [regex, text]
---

# What does the `^` anchor match?
The **start of a string** (or start of a line in multiline mode).

---

# What does the `$` anchor match?
The **end of a string** (or end of a line in multiline mode).

---

# What does `\b` match?
A **word boundary** — the zero-width position between a word char (`\w`) and a non-word char.

---

# What does `\B` match?
A **non-word-boundary** — anywhere `\b` would NOT match. Useful for matching inside words.

---

# What does the character class `[abc]` match?
Any **single character** that is `a`, `b`, or `c`.

---

# What does `[^abc]` match?
Any single character that is **NOT** `a`, `b`, or `c`. The `^` inside `[]` negates.

---

# What does `[a-z]` match?
Any single lowercase letter from `a` to `z` (a **range**).

---

# What do `\d`, `\w`, and `\s` match?
- `\d` — a digit `[0-9]`
- `\w` — a word char `[A-Za-z0-9_]`
- `\s` — whitespace (space, tab, newline, etc.)

---

# What do `\D`, `\W`, and `\S` match?
The **negations** of `\d`, `\w`, `\s`. Capital letter = "NOT this class."

---

# What does `.` match?
Any single character **except a newline** (unless the dotall/`s` flag is set).

---

# Q: Which character class matches any single digit?
- [ ] `\w`
- [x] `\d`
- [ ] `\s`
- [ ] `.`
> `\d` = digit. `\w` includes letters/underscore too.

---

# What do `*`, `+`, and `?` mean as quantifiers?
- `*` — 0 or more
- `+` — 1 or more
- `?` — 0 or 1 (optional)

---

# What do `{n}`, `{n,}`, and `{n,m}` mean?
- `{n}` — exactly n times
- `{n,}` — n or more times
- `{n,m}` — between n and m times (inclusive)

---

# What is the difference between greedy and lazy quantifiers?
**Greedy** (`*`, `+`, `?`) matches as much as possible. **Lazy** (`*?`, `+?`, `??`) matches as little as possible.

---

# Q: Given `<b>one</b><b>two</b>`, what does `<b>.*</b>` match?
- [ ] `<b>one</b>`
- [x] `<b>one</b><b>two</b>`
- [ ] `<b></b>`
- [ ] Nothing
> Greedy `.*` extends to the LAST `</b>`. Use `.*?` (lazy) to stop at the first.

---

# What is a capturing group `( )` vs. a non-capturing group `(?: )`?
Both group atoms for quantifiers/alternation. **Capturing** stores the match in a backreference/group. **Non-capturing** does not — slightly faster and cleaner.

---

# How do you create a named capture group?
PCRE/Python: `(?P<name>...)`. Modern JS / .NET: `(?<name>...)`. Reference with `\k<name>` (or `\g<name>`).

---

# What does the `|` (alternation) operator do?
Matches the expression on the **left OR the right**. `cat|dog` matches `cat` or `dog`. Lowest precedence — group with `( )` to limit scope.

---

# What is a backreference `\1`?
Refers back to the text captured by group 1. Example: `(\w+)\s+\1` matches a repeated word like `the the`.

---

# What is a positive lookahead `(?=...)`?
Zero-width assertion: matches only if what follows matches `...`, **without consuming** characters. Example: `\d+(?=px)` matches digits followed by `px`.

---

# What is a negative lookahead `(?!...)`?
Zero-width assertion: matches only if what follows does **NOT** match `...`. Example: `\d+(?!px)` matches digits NOT followed by `px`.

---

# What is a positive lookbehind `(?<=...)`?
Zero-width assertion: matches only if **preceded by** `...`. Example: `(?<=\$)\d+` matches digits after a `$`.

---

# What is a negative lookbehind `(?<!...)`?
Zero-width assertion: matches only if **NOT preceded by** `...`. Example: `(?<!\$)\d+` matches digits not preceded by `$`.

---

# Q: Which assertion matches only when the preceding text is `USD`?
- [ ] `(?=USD)`
- [ ] `(?!USD)`
- [x] `(?<=USD)`
- [ ] `(?<!USD)`
> Lookbehind looks backwards. `(?<=USD)` = "preceded by USD."

---

# What does the `i` flag do?
**Case-insensitive** matching. `/cat/i` matches `cat`, `Cat`, `CAT`.

---

# What does the `m` flag do?
**Multiline** mode: `^` and `$` match at the start/end of **each line**, not just the full string.

---

# What does the `s` flag do?
**Dotall / single-line** mode: `.` matches **newlines** too.

---

# What does the `g` flag (JS) do?
**Global** match: find ALL matches, not just the first. Required for `replaceAll`-style behavior with `replace()`.

---

# What does the `x` (extended/verbose) flag do?
Allows **whitespace and comments** inside the pattern for readability. Whitespace in the pattern is ignored unless escaped or in a class.

---

# How do you escape a special regex character like `.` or `(`?
Prefix it with a backslash: `\.`, `\(`, `\)`, `\*`, `\+`, `\?`, `\\`. Inside `[ ]`, most metacharacters lose their special meaning.

---

# Q: Why is a naive email regex like `\w+@\w+\.\w+` insufficient?
- [ ] It is too slow
- [x] It rejects valid local parts (dots, plus tags, hyphens) and is too permissive on TLDs
- [ ] Regex cannot match `@`
- [ ] `\w` does not exist in PCRE
> Real email syntax (RFC 5322) is notoriously complex. Most production code validates loosely and confirms via email.

---

# What is a common gotcha when matching IPv4 addresses with regex?
`\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}` matches `999.999.999.999`. You must restrict each octet to `0–255`, which makes the pattern noticeably longer.

---

# What is the high-level difference between POSIX, PCRE, and JavaScript regex flavors?
- **POSIX** (BRE/ERE) — used in classic `grep`/`sed`; limited features, no lookaround in BRE.
- **PCRE** — "Perl-compatible," very feature-rich (lookbehind, recursion, named groups).
- **JavaScript** — close to PCRE but historically lacked lookbehind (added in ES2018) and atomic groups.

---

# Does using non-capturing groups improve performance?
Slightly — engines skip storing the match. The bigger wins are **readability** and avoiding accidental group renumbering, not raw speed.

---

# Q: Which quantifier matches "one or more" greedily?
- [ ] `*`
- [x] `+`
- [ ] `?`
- [ ] `+?`
> `+` is greedy "one or more." `+?` would be lazy "one or more."
