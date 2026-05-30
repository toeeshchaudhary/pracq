package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/toeesh/pracq/internal/deck"
)

type addForm struct {
	decks      []*deck.Deck
	deckIdx    int
	newDeck    bool
	newDeckTi  textinput.Model
	frontTi    textinput.Model
	backTa     textarea.Model
	focus      int // 0=deck picker, 1=front, 2=back
	err        string
}

func newAddForm(decks []*deck.Deck, current int) addForm {
	front := textinput.New()
	front.Placeholder = "Question / prompt"
	front.CharLimit = 500
	front.Width = 60

	back := textarea.New()
	back.Placeholder = "Answer (supports Markdown)"
	back.SetWidth(60)
	back.SetHeight(6)

	newDeck := textinput.New()
	newDeck.Placeholder = "new-deck-name"
	newDeck.CharLimit = 60
	newDeck.Width = 30

	idx := current
	if len(decks) == 0 {
		idx = -1
	} else if idx >= len(decks) {
		idx = 0
	}

	f := addForm{
		decks:     decks,
		deckIdx:   idx,
		newDeck:   len(decks) == 0,
		newDeckTi: newDeck,
		frontTi:   front,
		backTa:    back,
		focus:     0,
	}
	if f.newDeck {
		f.newDeckTi.Focus()
	}
	return f
}

func (r *Root) updateAdd(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	f := &r.add

	switch m.String() {
	case "esc":
		r.screen = screenHome
		return r, nil
	case "tab":
		f.focus = (f.focus + 1) % 3
		r.applyAddFocus()
		return r, nil
	case "shift+tab":
		f.focus = (f.focus + 2) % 3
		r.applyAddFocus()
		return r, nil
	case "ctrl+s":
		return r.submitAdd()
	}

	// Deck-picker field accepts left/right and 'n' to toggle new-deck mode.
	if f.focus == 0 {
		switch m.String() {
		case "left", "h":
			if !f.newDeck && f.deckIdx > 0 {
				f.deckIdx--
			}
			return r, nil
		case "right", "l":
			if !f.newDeck && f.deckIdx < len(f.decks)-1 {
				f.deckIdx++
			}
			return r, nil
		case "n":
			f.newDeck = !f.newDeck
			if f.newDeck {
				f.newDeckTi.Focus()
			} else {
				f.newDeckTi.Blur()
			}
			return r, nil
		case "enter":
			if f.newDeck {
				// fall through to text input
			} else {
				f.focus = 1
				r.applyAddFocus()
				return r, nil
			}
		}
		if f.newDeck {
			var cmd tea.Cmd
			f.newDeckTi, cmd = f.newDeckTi.Update(m)
			return r, cmd
		}
		return r, nil
	}

	// Front field
	if f.focus == 1 {
		if m.String() == "enter" {
			f.focus = 2
			r.applyAddFocus()
			return r, nil
		}
		var cmd tea.Cmd
		f.frontTi, cmd = f.frontTi.Update(m)
		return r, cmd
	}

	// Back field: enter inserts a newline; ctrl+s submits.
	var cmd tea.Cmd
	f.backTa, cmd = f.backTa.Update(m)
	return r, cmd
}

func (r *Root) applyAddFocus() {
	f := &r.add
	f.frontTi.Blur()
	f.backTa.Blur()
	f.newDeckTi.Blur()
	switch f.focus {
	case 0:
		if f.newDeck {
			f.newDeckTi.Focus()
		}
	case 1:
		f.frontTi.Focus()
	case 2:
		f.backTa.Focus()
	}
}

func (r *Root) submitAdd() (tea.Model, tea.Cmd) {
	f := &r.add
	front := strings.TrimSpace(f.frontTi.Value())
	back := strings.TrimSpace(f.backTa.Value())
	if front == "" {
		f.err = "Question is required."
		return r, nil
	}

	var deckName, path string
	if f.newDeck {
		deckName = strings.TrimSpace(f.newDeckTi.Value())
		if deckName == "" {
			f.err = "Name the new deck."
			return r, nil
		}
		path = DeckFilePath(r.cfg.DeckDir, safeSlug(deckName))
	} else {
		if f.deckIdx < 0 || f.deckIdx >= len(f.decks) {
			f.err = "Pick a deck (or press n to make a new one)."
			return r, nil
		}
		d := f.decks[f.deckIdx]
		deckName = d.Name
		path = d.Path
		if path == "" {
			path = DeckFilePath(r.cfg.DeckDir, safeSlug(deckName))
		}
	}

	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		f.err = err.Error()
		return r, nil
	}
	// If we're creating a brand-new file, prepend frontmatter so the deck shows the
	// pretty name and not just the filename stem.
	if len(existing) == 0 && f.newDeck {
		existing = []byte(fmt.Sprintf("---\nname: %s\n---\n", deckName))
	}
	out := deck.RenderAppend(existing, front, back)
	if err := os.WriteFile(path, out, 0o644); err != nil {
		f.err = err.Error()
		return r, nil
	}

	// Reload, hop home, flash a status.
	_ = r.loadDecks()
	r.setStatus(fmt.Sprintf("Saved to %s", path))
	r.screen = screenHome
	return r, nil
}

func (r *Root) viewAdd() string {
	f := &r.add

	var b strings.Builder
	b.WriteString(StyleAccent.Render("Add a card") + "\n\n")

	// Field 1: deck picker.
	label := StyleSubtle.Render("Deck")
	if f.focus == 0 {
		label = StyleAccent.Render("▌ Deck")
	}
	b.WriteString(label + "\n")
	if f.newDeck {
		b.WriteString("  " + StyleText.Render("[new] ") + f.newDeckTi.View() + "\n")
		b.WriteString("  " + StyleMuted.Render("press n to pick an existing deck instead") + "\n")
	} else if len(f.decks) == 0 {
		b.WriteString("  " + StyleMuted.Render("(no decks yet — press n then type a name)") + "\n")
	} else {
		d := f.decks[f.deckIdx]
		b.WriteString(fmt.Sprintf("  %s %s %s\n",
			StyleMuted.Render("◂"),
			StyleSelected.Render(d.Name),
			StyleMuted.Render("▸"),
		))
		b.WriteString("  " + StyleMuted.Render(fmt.Sprintf("(%d/%d)  press n to make a new deck", f.deckIdx+1, len(f.decks))) + "\n")
	}
	b.WriteString("\n")

	// Field 2: front.
	label = StyleSubtle.Render("Question")
	if f.focus == 1 {
		label = StyleAccent.Render("▌ Question")
	}
	b.WriteString(label + "\n  " + f.frontTi.View() + "\n\n")

	// Field 3: back.
	label = StyleSubtle.Render("Answer (Markdown)")
	if f.focus == 2 {
		label = StyleAccent.Render("▌ Answer (Markdown)")
	}
	b.WriteString(label + "\n" + indent(f.backTa.View(), "  ") + "\n")

	if f.err != "" {
		b.WriteString("\n" + StyleBad.Render(f.err) + "\n")
	}

	body := StyleCard.Width(r.mainContentWidth()).Height(r.mainContentHeight()).Render(b.String())
	hints := []Hint{{"⇥", "field"}, {"^s", "save"}, {"esc", "cancel"}, {"n", "new deck"}}
	return r.layout([]string{"add card"}, "", body, hints)
}

func indent(s, pad string) string {
	out := make([]string, 0)
	for _, l := range strings.Split(s, "\n") {
		out = append(out, pad+l)
	}
	return strings.Join(out, "\n")
}

func safeSlug(s string) string {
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
