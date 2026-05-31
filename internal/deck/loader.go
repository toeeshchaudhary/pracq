package deck

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

// LoadAll walks dir and every immediate subdirectory and returns parsed decks.
// Files in a subdirectory inherit Group = subdir name. Each card's SourceDeck
// is set to the parsed deck's Name so review state stays stable even when the
// card is later merged into a virtual combined deck. Files that fail to parse
// are silently skipped.
//
// File reading and parsing run in parallel across runtime.NumCPU() workers.
// On a 16-deck (~700-card) library this is ~3× faster than sequential.
func LoadAll(dir string) ([]*Deck, error) {
	type job struct {
		path, group string
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var jobs []job
	for _, e := range entries {
		if e.IsDir() {
			group := e.Name()
			sub := filepath.Join(dir, group)
			subEntries, err := os.ReadDir(sub)
			if err != nil {
				continue
			}
			for _, s := range subEntries {
				if s.IsDir() || !hasMDExt(s.Name()) {
					continue
				}
				jobs = append(jobs, job{path: filepath.Join(sub, s.Name()), group: group})
			}
			continue
		}
		if !hasMDExt(e.Name()) {
			continue
		}
		jobs = append(jobs, job{path: filepath.Join(dir, e.Name()), group: ""})
	}
	if len(jobs) == 0 {
		return nil, nil
	}

	// Bounded worker pool — one goroutine per CPU, but never more than jobs.
	workers := runtime.NumCPU()
	if workers > len(jobs) {
		workers = len(jobs)
	}
	if workers < 1 {
		workers = 1
	}

	results := make([]*Deck, len(jobs))
	jobCh := make(chan int, len(jobs))
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobCh {
				if d, ok := readDeckFile(jobs[i].path, jobs[i].group); ok {
					results[i] = d
				}
			}
		}()
	}
	for i := range jobs {
		jobCh <- i
	}
	close(jobCh)
	wg.Wait()

	decks := make([]*Deck, 0, len(results))
	for _, d := range results {
		if d != nil {
			decks = append(decks, d)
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

func hasMDExt(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".md")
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
