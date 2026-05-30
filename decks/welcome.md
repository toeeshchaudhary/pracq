---
name: Welcome to pracq
tags: [intro, demo]
---

# Welcome to pracq!
This is a **free-recall flashcard**. Hit `enter` to reveal the back,
then rate how well you knew it: `1` Again · `2` Hard · `3` Good · `4` Easy.

---

# How do I add a card?
Three ways, all easy:

1. Press `a` on the Home screen to open the in-app form.
2. Open any file in `~/.pracq/decks/` in your editor, paste in a card,
   save, and press `r` on Home to reload.
3. Run `pracq import deck.csv` to bulk-import from `front,back` rows.

---

# Q: Which is **not** a built-in pracq mode?
- [ ] Study (spaced repetition)
- [ ] Cram (all cards, shuffled)
- [x] Multiplayer
- [ ] Test (MCQ only, scored)
- [ ] Browse (read-only)
> One day. For now: Study, Cram, Test, Browse.

---

# Q: What does the `---` separator do in a deck file?
- [ ] Marks the end of the file
- [x] Splits one card from the next
- [ ] Hides the card from study mode
- [ ] Comments out a card
> Each card is `# question` followed by an answer (or `- [x]` choices),
> separated from the next card by `---` on its own line.

---

# What's a good cadence for reviews?
A few minutes a day beats a marathon once a week. pracq uses an SM-2 lite
schedule — easy cards drift further into the future, hard ones come back fast.

You can always run **Cram** mode for a no-grading sweep when a test is looming.

---

# Q: pracq stores answers as...
- [ ] A SQLite database
- [x] Plain Markdown files
- [ ] Encrypted JSON
- [ ] In a remote cloud
> Decks are just `.md` — you own your data and your editor of choice
> is the authoring tool. Review history is a small `state.json` next door.

---

# That's it!
Press `esc` to end this session and head back to the deck list.
From Home, try `a` to add your first real card, or `r` to reload after
editing a deck file in your editor.

Have fun. 🌱
