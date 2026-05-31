// Package deck parses markdown deck files into Cards.
package deck

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

type CardKind int

const (
	KindRecall CardKind = iota // free-recall flashcard (front + back)
	KindMCQ                    // multiple-choice question
)

type Choice struct {
	Text    string
	Correct bool
}

// Difficulty is the author's (or parser's) assessment of how hard a card is,
// independent of the user's per-review rating. Default is "medium".
// Valid values: "air", "easy", "medium", "hard".
type Difficulty string

const (
	DiffAir    Difficulty = "air"
	DiffEasy   Difficulty = "easy"
	DiffMedium Difficulty = "medium"
	DiffHard   Difficulty = "hard"
)

type Card struct {
	Kind       CardKind
	Front      string     // question text (markdown)
	Back       string     // free-recall answer (markdown); empty for MCQ
	Choices    []Choice   // MCQ choices
	Explain    string     // explanation shown after MCQ answer (markdown); optional
	Hash       string     // stable id derived from Front
	LineNo     int        // 1-based line in source file where Front begins
	Difficulty Difficulty // air | easy | medium (default) | hard
	SourceDeck string     // name of the deck this card belongs to (preserved on virtual combined decks)
	Image      string     // optional path to a figure (relative to the deck file's directory)
}

type Deck struct {
	Name      string
	Tags      []string
	Path      string // source file
	Group     string // subdirectory name if loaded from a subdir; empty for top-level
	IsVirtual bool   // true for synthesized "All of X" combined decks
	Cards     []Card
}

type frontmatter struct {
	Name string   `yaml:"name"`
	Tags []string `yaml:"tags"`
}

var (
	hrRE         = regexp.MustCompile(`^\s*---\s*$`)
	headingRE    = regexp.MustCompile(`^#\s+(.*\S)\s*$`)
	choiceRE     = regexp.MustCompile(`^\s*[-*]\s+\[( |x|X)\]\s+(.*\S)\s*$`)
	difficultyRE = regexp.MustCompile(`^\[(air|easy|medium|hard)\]\s+`)
	imageRE      = regexp.MustCompile(`!\[[^\]]*\]\(([^)]+)\)`)
)

// extractImage finds the first Markdown image reference in a block of text and
// returns (path, text-with-image-stripped). Empty path if none found.
func extractImage(s string) (string, string) {
	m := imageRE.FindStringSubmatchIndex(s)
	if m == nil {
		return "", s
	}
	path := s[m[2]:m[3]]
	cleaned := strings.TrimSpace(s[:m[0]] + s[m[1]:])
	return path, cleaned
}

// Parse turns the contents of one .md deck file into a Deck.
// `path` is stored on the Deck for later reference; pass "" if unknown.
func Parse(path string, src []byte) (*Deck, error) {
	d := &Deck{Path: path}
	lines := splitLines(string(src))

	// Optional YAML frontmatter: must be the very first non-empty line and ends at the next "---".
	body, bodyOffset := stripFrontmatter(lines, d)

	// Skip blank lines from the top of body.
	i := 0
	for i < len(body) && strings.TrimSpace(body[i]) == "" {
		i++
	}

	for i < len(body) {
		// A card runs from the current line up to the next horizontal-rule separator.
		end := i
		for end < len(body) && !hrRE.MatchString(body[end]) {
			end++
		}
		block := body[i:end]
		blockStart := bodyOffset + i + 1 // 1-based line in original file

		card, ok := parseCard(block, blockStart)
		if ok {
			d.Cards = append(d.Cards, card)
		}

		// Skip the HR line itself (if present), then any blank lines.
		i = end
		if i < len(body) {
			i++ // consume the ---
		}
		for i < len(body) && strings.TrimSpace(body[i]) == "" {
			i++
		}
	}

	if d.Name == "" {
		d.Name = defaultName(path)
	}
	return d, nil
}

func parseCard(block []string, startLine int) (Card, bool) {
	// Find the first heading line.
	frontIdx := -1
	for i, l := range block {
		if headingRE.MatchString(l) {
			frontIdx = i
			break
		}
	}
	if frontIdx == -1 {
		return Card{}, false
	}
	front := headingRE.FindStringSubmatch(block[frontIdx])[1]
	// Strip an optional `[difficulty] ` prefix and store the level.
	difficulty := DiffMedium
	if m := difficultyRE.FindStringSubmatch(front); m != nil {
		difficulty = Difficulty(m[1])
		front = front[len(m[0]):]
	}
	// Strip a leading "Q: " or "Q. " for ergonomic authoring; it's redundant once rendered.
	front = strings.TrimPrefix(front, "Q: ")
	front = strings.TrimPrefix(front, "Q. ")
	front = strings.TrimSpace(front)

	rest := block[frontIdx+1:]
	// Trim trailing blanks.
	for len(rest) > 0 && strings.TrimSpace(rest[len(rest)-1]) == "" {
		rest = rest[:len(rest)-1]
	}

	// Detect MCQ by presence of any `- [ ]` / `- [x]` line.
	hasChoices := false
	for _, l := range rest {
		if choiceRE.MatchString(l) {
			hasChoices = true
			break
		}
	}

	c := Card{
		Front:      front,
		Hash:       hashFront(front),
		LineNo:     startLine + frontIdx,
		Difficulty: difficulty,
	}

	if hasChoices {
		c.Kind = KindMCQ
		var explainLines []string
		for _, l := range rest {
			if m := choiceRE.FindStringSubmatch(l); m != nil {
				c.Choices = append(c.Choices, Choice{
					Text:    m[2],
					Correct: m[1] == "x" || m[1] == "X",
				})
				continue
			}
			// Lines after/around choices that aren't choices contribute to the explanation.
			explainLines = append(explainLines, l)
		}
		c.Explain = strings.TrimSpace(stripBlockquote(strings.Join(explainLines, "\n")))
	} else {
		c.Kind = KindRecall
		c.Back = strings.TrimSpace(strings.Join(rest, "\n"))
	}

	// Pull out the first ![](path) image reference found anywhere in the card.
	if path, cleaned := extractImage(c.Front); path != "" {
		c.Image = path
		c.Front = cleaned
	}
	if c.Back != "" {
		if path, cleaned := extractImage(c.Back); path != "" {
			if c.Image == "" {
				c.Image = path
			}
			c.Back = cleaned
		}
	}
	if c.Explain != "" {
		if path, cleaned := extractImage(c.Explain); path != "" {
			if c.Image == "" {
				c.Image = path
			}
			c.Explain = cleaned
		}
	}

	return c, true
}

func stripFrontmatter(lines []string, d *Deck) ([]string, int) {
	// Find first non-empty line.
	first := 0
	for first < len(lines) && strings.TrimSpace(lines[first]) == "" {
		first++
	}
	if first >= len(lines) || !hrRE.MatchString(lines[first]) {
		return lines, 0
	}
	// Find closing ---
	end := -1
	for j := first + 1; j < len(lines); j++ {
		if hrRE.MatchString(lines[j]) {
			end = j
			break
		}
	}
	if end == -1 {
		return lines, 0
	}
	raw := strings.Join(lines[first+1:end], "\n")
	var fm frontmatter
	if err := yaml.Unmarshal([]byte(raw), &fm); err == nil {
		d.Name = strings.TrimSpace(fm.Name)
		d.Tags = fm.Tags
	}
	return lines[end+1:], end + 1
}

func stripBlockquote(s string) string {
	out := make([]string, 0)
	for _, l := range strings.Split(s, "\n") {
		t := strings.TrimLeft(l, " \t")
		t = strings.TrimPrefix(t, "> ")
		t = strings.TrimPrefix(t, ">")
		out = append(out, t)
	}
	return strings.Join(out, "\n")
}

func splitLines(s string) []string {
	// Normalize \r\n to \n, then split.
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Split(s, "\n")
}

func hashFront(front string) string {
	// Normalize whitespace so trivial reformatting doesn't break history.
	norm := strings.Join(strings.Fields(strings.ToLower(front)), " ")
	sum := sha1.Sum([]byte(norm))
	return hex.EncodeToString(sum[:8]) // 16 hex chars is plenty
}

func defaultName(path string) string {
	if path == "" {
		return "untitled"
	}
	base := path
	if i := strings.LastIndex(base, "/"); i >= 0 {
		base = base[i+1:]
	}
	base = strings.TrimSuffix(base, ".md")
	return base
}

// AppendCard writes a new free-recall card to the given deck file using the canonical
// `---` separator. Creates the file with frontmatter if it doesn't exist.
func RenderAppend(existing []byte, front, back string) []byte {
	front = strings.TrimSpace(front)
	back = strings.TrimSpace(back)
	var b strings.Builder
	if len(existing) > 0 {
		b.Write(existing)
		if !strings.HasSuffix(string(existing), "\n") {
			b.WriteString("\n")
		}
		b.WriteString("\n---\n\n")
	}
	fmt.Fprintf(&b, "# %s\n%s\n", front, back)
	return []byte(b.String())
}
