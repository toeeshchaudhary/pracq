// pracq — a lightweight TUI flashcard / practice-test app.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/toeesh/pracq/internal/importer"
	"github.com/toeesh/pracq/internal/tui"
)

const version = "0.1.1"

func main() {
	cmd := "run"
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "run", "add", "import", "import-sat", "version", "--version", "-v", "help", "--help", "-h":
			cmd = args[0]
			args = args[1:]
		}
	}

	switch cmd {
	case "version", "--version", "-v":
		fmt.Println("pracq", version)
	case "help", "--help", "-h":
		printHelp()
	case "import":
		if err := runImport(args); err != nil {
			fmt.Fprintln(os.Stderr, "import:", err)
			os.Exit(1)
		}
	case "import-sat":
		if err := runImportSAT(args); err != nil {
			fmt.Fprintln(os.Stderr, "import-sat:", err)
			os.Exit(1)
		}
	case "add", "run":
		// `add` lands directly on the add screen — implemented as `run` since the TUI
		// already has Home → press `a`. We just launch the TUI; users will hit `a`.
		if err := runTUI(); err != nil {
			fmt.Fprintln(os.Stderr, "pracq:", err)
			os.Exit(1)
		}
	}
}

func runTUI() error {
	cfg, err := defaultConfig()
	if err != nil {
		return err
	}
	if err := tui.EnsureDir(cfg.DeckDir); err != nil {
		return err
	}
	// Idempotent seed: copy any bundled deck that the user doesn't already have.
	// This means new decks shipped with a `pracq` upgrade appear automatically,
	// without overwriting any local edits.
	if err := seedBundled(cfg.DeckDir); err != nil {
		fmt.Fprintln(os.Stderr, "warn: could not seed bundled decks:", err)
	}
	return tui.Run(cfg)
}

func runImport(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: pracq import <file.csv|file.txt>")
	}
	cfg, err := defaultConfig()
	if err != nil {
		return err
	}
	if err := tui.EnsureDir(cfg.DeckDir); err != nil {
		return err
	}
	src := args[0]
	ext := filepath.Ext(src)
	switch ext {
	case ".csv":
		out, err := importer.CSV(src, cfg.DeckDir)
		if err != nil {
			return err
		}
		for _, p := range out {
			fmt.Println("wrote", p)
		}
	case ".txt", ".tsv":
		out, err := importer.Anki(src, cfg.DeckDir)
		if err != nil {
			return err
		}
		fmt.Println("wrote", out)
	default:
		return fmt.Errorf("unsupported file type %q (want .csv or .txt)", ext)
	}
	return nil
}

func runImportSAT(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: pracq import-sat <pdfs-dir> [out-dir]")
	}
	cfg, err := defaultConfig()
	if err != nil {
		return err
	}
	in := args[0]
	out := filepath.Join(cfg.DeckDir, "sat")
	if len(args) >= 2 {
		out = args[1]
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	written, total, err := importer.SATImportAll(in, out)
	if err != nil {
		return err
	}
	for _, p := range written {
		fmt.Println("wrote", p)
	}
	fmt.Printf("\nimported %d cards into %d deck files at %s\n", total, len(written), out)
	return nil
}

func defaultConfig() (tui.Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return tui.Config{}, err
	}
	base := filepath.Join(home, ".pracq")
	return tui.Config{
		DeckDir:   filepath.Join(base, "decks"),
		StatePath: filepath.Join(base, "state.json"),
	}, nil
}

// seedBundled copies any deck shipped next to the binary (or in the cwd's
// `decks/`) into the user's deck dir, skipping files the user already has.
// New bundled decks appear on upgrade without overwriting local edits.
// If no bundled directory is found, drops a fallback welcome deck.
func seedBundled(deckDir string) error {
	src := findBundledDecksDir()
	if src == "" {
		dst := filepath.Join(deckDir, "welcome.md")
		if _, err := os.Stat(dst); err == nil {
			return nil
		}
		return os.WriteFile(dst, []byte(fallbackWelcome), 0o644)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".md" {
			continue
		}
		dst := filepath.Join(deckDir, e.Name())
		if _, err := os.Stat(dst); err == nil {
			continue // user already has this file; don't overwrite
		}
		data, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			continue
		}
		_ = os.WriteFile(dst, data, 0o644)
	}
	return nil
}

func findBundledDecksDir() string {
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "decks")
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	if cwd, err := os.Getwd(); err == nil {
		p := filepath.Join(cwd, "decks")
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return ""
}

// Fallback content used when the shipped welcome.md can't be located.
var fallbackWelcome = `---
name: Welcome
tags: [intro]
---

# Welcome to pracq!
This is a flashcard. Press **enter** to reveal the back,
then rate yourself: ` + "`1` Again · `2` Hard · `3` Good · `4` Easy" + `.

---

# How do I add a new card?
Press **a** on the Home screen, or just open a ` + "`.md`" + ` file in
` + "`~/.pracq/decks/`" + ` and paste in:

` + "```" + `
# question
answer
---
# next question
next answer
` + "```" + `

---

# Q: Which is **not** a valid pracq card type?
- [ ] Free-recall flashcard
- [x] Crossword puzzle
- [ ] Multiple-choice question
> pracq supports free-recall and multiple-choice. Crosswords would be fun, but not yet.

---

# What lives in ~/.pracq/state.json?
Your review history — ease, interval, and next-due time per card.
Safe to delete if you want a clean slate.
`

func printHelp() {
	_, _ = io.WriteString(os.Stdout, `pracq — TUI flashcards & practice tests

Usage:
  pracq                          Launch the TUI
  pracq add                      Launch the TUI (use 'a' on Home to add a card)
  pracq import FILE              Import a deck. FILE may be:
                                   .csv  with front,back  (or front,back,deck) rows
                                   .txt  Anki TSV export
  pracq import-sat DIR [OUT]     Convert College Board SAT digital practice PDFs in
                                 DIR into one subdeck per (test, section), defaulting
                                 to ~/.pracq/decks/sat/. Needs pdftotext (poppler).
  pracq version                  Print version
  pracq help                     Show this help

Decks live in ~/.pracq/decks/ as plain Markdown — open any file in your
editor to add or edit cards. Review state is in ~/.pracq/state.json.
`)
}
