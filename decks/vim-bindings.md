---
name: Vim Bindings
tags: [vim, editor]
---

# What are Vim's four primary modes?
Normal, Insert, Visual, and Command-line (`:`).

---

# How do you return to Normal mode from any other mode?
Press `Esc` (or `Ctrl-[`).

---

# What do `h`, `j`, `k`, `l` do?
Move cursor left, down, up, right by one character.

---

# `w` vs `W` (and `b` vs `B`)?
`w`/`b` move by word (punctuation-delimited). `W`/`B` move by WORD (whitespace-delimited).

---

# What do `e` and `ge` do?
`e` jumps to end of current/next word. `ge` jumps to end of previous word.

---

# Q: What does `0` do in Normal mode?
- [ ] Jumps to first non-blank character
- [x] Jumps to the very first column of the line
- [ ] Jumps to line 0
- [ ] Deletes to start of line
> Use `^` for first non-blank, `$` for end of line, `g_` for last non-blank.

---

# What do `^`, `$`, and `g_` do?
`^` first non-blank of line, `$` end of line, `g_` last non-blank of line.

---

# `gg` vs `G` vs `{n}G`?
`gg` go to first line, `G` go to last line, `42G` go to line 42 (also `:42`).

---

# What do `H`, `M`, `L` do?
Jump to the top (High), middle, or bottom (Low) of the visible screen.

---

# `Ctrl-d` vs `Ctrl-u`?
Scroll half-page down (`d`) or half-page up (`u`).

---

# `Ctrl-f` vs `Ctrl-b`?
Scroll a full page forward (`f`) or backward (`b`).

---

# What does `%` do?
Jumps to the matching bracket (`()`, `[]`, `{}`) under the cursor.

---

# `f`, `F`, `t`, `T` — what do they do?
`fx` jumps to next `x` on line; `F` reverse; `tx` jumps just before `x`; `T` reverse.

---

# What do `;` and `,` do after `f`/`t`?
`;` repeats the last `f`/`t` search forward; `,` reverses it.

---

# `i` vs `a` vs `I` vs `A`?
`i` insert before cursor, `a` after; `I` at first non-blank of line, `A` at end of line.

---

# `o` vs `O`?
`o` opens a new line below and enters Insert; `O` opens above.

---

# Q: What does `s` do (Normal mode)?
- [ ] Saves the file
- [x] Deletes the character under cursor and enters Insert mode
- [ ] Searches for the word under cursor
- [ ] Substitutes line by line
> `S` does the same for the whole line (equivalent to `cc`).

---

# `c` vs `C` vs `cc`?
`c{motion}` changes (delete + insert); `C` changes to end of line; `cc` changes entire line.

---

# `d` vs `D` vs `dd`?
`d{motion}` deletes; `D` deletes to end of line; `dd` deletes the whole line.

---

# `y` vs `Y` vs `yy`?
`y{motion}` yanks (copies); `yy` yanks the line. `Y` also yanks the line (by default).

---

# `p` vs `P`?
`p` pastes after cursor/below line; `P` pastes before cursor/above line.

---

# `x` vs `X`?
`x` deletes the character under cursor; `X` deletes the character before it.

---

# `r` vs `R`?
`r` replaces a single character without entering Insert; `R` enters Replace mode (overwrite).

---

# `u` vs `Ctrl-r`?
`u` undoes the last change; `Ctrl-r` redoes.

---

# What does `.` do?
Repeats the last change (the "dot command"). Hugely powerful when combined with motions.

---

# `v` vs `V` vs `Ctrl-v`?
`v` character-wise Visual; `V` line-wise Visual; `Ctrl-v` block (column) Visual.

---

# What do `>` and `<` do in Visual mode?
Indent or unindent the selection by `'shiftwidth'`. In Normal: `>>` / `<<`.

---

# What does `=` do?
Auto-indents the motion or selection (`==` for current line, `gg=G` for whole file).

---

# `/pattern` vs `?pattern`?
`/` searches forward; `?` searches backward. `n` repeats same direction, `N` reverses.

---

# What does `*` do?
Searches forward for the word under the cursor (`#` searches backward).

---

# Q: What does `:s/old/new/g` do?
- [ ] Replaces every `old` in the file
- [x] Replaces every `old` with `new` on the current line only
- [ ] Replaces the first `old` on every line
- [ ] Searches for `old`
> Prefix with `%` to apply to the whole file: `:%s/old/new/g`.

---

# What does `:%s/old/new/gc` do?
File-wide substitute, all occurrences (`g`), with confirmation per match (`c`).

---

# What does `:g/pattern/d` do?
Deletes every line matching `pattern`. (`:g!/pat/d` deletes lines NOT matching.)

---

# What do `m`, `'`, and `` ` `` do with marks?
`ma` sets mark `a`. `'a` jumps to mark's line; `` `a `` jumps to exact position.

---

# How do you yank into and paste from register `a`?
`"ay{motion}` yanks into `a`; `"ap` pastes from `a`.

---

# What's in register `"0`?
The text from your most recent yank (unaffected by deletes). Great for re-pasting.

---

# `"+` vs `"*` registers?
`"+` is the system clipboard; `"*` is the X11 primary selection (Linux). Requires `+clipboard` build.

---

# How do you record and run a macro?
Record: `qa` ... actions ... `q`. Run: `@a`. Repeat last: `@@`. Run 10 times: `10@a`.

---

# Q: Difference between `:w`, `:q`, `:wq`, `:x`?
- [ ] They are all aliases
- [x] `:x` writes only if modified, then quits; `:wq` always writes
- [ ] `:q` writes and quits
- [ ] `:wq` discards changes
> `:x` is friendlier to file mtimes since it skips the write when nothing changed.

---

# What does `:q!` do?
Quits without saving, discarding all unsaved changes.

---

# What does `:e file` do?
Edits `file` in the current window (prompts if current buffer has unsaved changes).

---

# `:bn` and `:bp`?
Switch to next (`:bn`) or previous (`:bp`) buffer in the buffer list.

---

# `:sp` vs `:vs`?
`:sp` splits horizontally (stacked); `:vs` splits vertically (side-by-side).

---

# How do you move between split windows?
`Ctrl-w h/j/k/l` (or `Ctrl-w` then any arrow direction).

---

# `Ctrl-w c` vs `Ctrl-w o`?
`c` closes the current window; `o` closes all others (only this one stays).

---

# How do you open a new tab and switch tabs?
`:tabnew` opens one; `gt` next tab, `gT` previous tab.

---

# What does `:set number` do?
Shows absolute line numbers in the gutter. `:set nonumber` to disable.

---

# What does `:set relativenumber` do?
Shows line numbers relative to the cursor — makes count-prefixed motions (e.g. `7j`) easy.

---

# What does `:set hlsearch` do?
Highlights all matches of the current search. Clear with `:noh`.

---

# Q: What does `:set ignorecase` do?
- [ ] Ignores syntax errors
- [x] Makes searches case-insensitive
- [ ] Ignores file case on save
- [ ] Disables auto-indent
> Pair with `:set smartcase` to stay case-insensitive unless you type an uppercase letter.

---

# `ZZ` vs `ZQ`?
`ZZ` writes if modified, then quits (same as `:x`). `ZQ` quits without saving (same as `:q!`).

---

# How do you join two lines without a space?
`gJ`. Plain `J` joins with a space between them.

---

# How do you repeat a motion N times?
Prefix with a count: `5j` moves down 5 lines, `3dw` deletes 3 words, `4yy` yanks 4 lines.

---

# What does `ci"` do?
Change Inside double-quotes: deletes text between the surrounding `"` and enters Insert mode.

---

# What does `da(` do?
Delete Around `(...)`: removes the parentheses AND their contents.

---

# How do you indent the whole file?
`gg=G` — go to top, then auto-indent down to the end.
