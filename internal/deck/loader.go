package deck

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LoadAll walks dir and every immediate subdirectory and returns parsed decks.
// Files in a subdirectory inherit Group = subdir name.
// Each card's SourceDeck is set to the parsed deck's Name so review state stays
// stable even when the card is later merged into a virtual combined deck.
// Files that fail to parse are silently skipped.
func LoadAll(dir string) ([]*Deck, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var decks []*Deck
	// Top-level .md files.
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		d, ok := readDeckFile(filepath.Join(dir, e.Name()), "")
		if ok {
			decks = append(decks, d)
		}
	}
	// One level of subdirectories: each .md inside becomes a deck with Group set.
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		group := e.Name()
		sub := filepath.Join(dir, group)
		subEntries, err := os.ReadDir(sub)
		if err != nil {
			continue
		}
		for _, s := range subEntries {
			if s.IsDir() || !strings.HasSuffix(strings.ToLower(s.Name()), ".md") {
				continue
			}
			d, ok := readDeckFile(filepath.Join(sub, s.Name()), group)
			if ok {
				decks = append(decks, d)
			}
		}
	}
	sort.Slice(decks, func(i, j int) bool {
		// Group decks together; within a group, sort by name.
		if decks[i].Group != decks[j].Group {
			return strings.ToLower(decks[i].Group) < strings.ToLower(decks[j].Group)
		}
		return strings.ToLower(decks[i].Name) < strings.ToLower(decks[j].Name)
	})
	return decks, nil
}

func readDeckFile(path, group string) (*Deck, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	d, err := Parse(path, data)
	if err != nil {
		return nil, false
	}
	d.Group = group
	for i := range d.Cards {
		d.Cards[i].SourceDeck = d.Name
	}
	return d, true
}

// PrettifyGroupName turns a slug like "sat-math" into a display name "SAT Math".
// Capitalizes each space-separated word; known acronyms stay upper-case.
func PrettifyGroupName(slug string) string {
	if slug == "" {
		return ""
	}
	words := strings.Split(strings.ReplaceAll(slug, "_", "-"), "-")
	acronyms := map[string]bool{"sat": true, "act": true, "gre": true, "gmat": true, "ap": true, "ib": true, "rw": true, "mcq": true, "io": true}
	for i, w := range words {
		lw := strings.ToLower(w)
		if acronyms[lw] {
			words[i] = strings.ToUpper(lw)
		} else if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}
