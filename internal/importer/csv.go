// Package importer converts external flashcard formats into pracq markdown decks.
package importer

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// CSV imports a `front,back` or `front,back,deck` file and writes one .md file per
// deck name into outDir. Returns the list of file paths written.
func CSV(srcPath, outDir string) ([]string, error) {
	f, err := os.Open(srcPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true

	// Group rows by deck name (column 3 if present, else filename stem).
	defaultDeck := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
	groups := map[string][][2]string{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(rec) < 2 {
			continue
		}
		deckName := defaultDeck
		if len(rec) >= 3 && strings.TrimSpace(rec[2]) != "" {
			deckName = strings.TrimSpace(rec[2])
		}
		groups[deckName] = append(groups[deckName], [2]string{rec[0], rec[1]})
	}

	var written []string
	for name, pairs := range groups {
		path := filepath.Join(outDir, safeFilename(name)+".md")
		var b strings.Builder
		fmt.Fprintf(&b, "---\nname: %s\n---\n\n", name)
		for i, p := range pairs {
			if i > 0 {
				b.WriteString("\n---\n\n")
			}
			fmt.Fprintf(&b, "# %s\n%s\n", strings.TrimSpace(p[0]), strings.TrimSpace(p[1]))
		}
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			return written, err
		}
		written = append(written, path)
	}
	return written, nil
}

func safeFilename(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out = append(out, r)
		case r == ' ' || r == '-' || r == '_':
			out = append(out, '-')
		}
	}
	if len(out) == 0 {
		return "deck"
	}
	return string(out)
}
