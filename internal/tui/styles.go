package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Palette — violet primary, cyan secondary, dark blue-grey background.
// Tuned to feel like a modern Tokyo Night / opencode aesthetic.
var (
	colText      = lipgloss.Color("#E8EAF0")
	colDim       = lipgloss.Color("#9098B0")
	colMuted     = lipgloss.Color("#565B70")
	colBorder    = lipgloss.Color("#3A3F55")
	colBorderHL  = lipgloss.Color("#A78BFA")
	colBgPanel   = lipgloss.Color("#1A1B26")
	colBgSel     = lipgloss.Color("#2A2440")
	colBgChip    = lipgloss.Color("#262936")

	colPrimary   = lipgloss.Color("#A78BFA") // violet
	colPrimary2  = lipgloss.Color("#C4B5FD") // light violet
	colSecondary = lipgloss.Color("#7DD3FC") // sky cyan
	colTertiary  = lipgloss.Color("#F0A5B5") // soft pink (tags)
	colOK        = lipgloss.Color("#86EFAC") // emerald
	colWarn      = lipgloss.Color("#FCD34D") // amber
	colBad       = lipgloss.Color("#FB7185") // rose
)

var (
	StyleTitle = lipgloss.NewStyle().
			Foreground(colPrimary).
			Bold(true)

	StyleSubtle = lipgloss.NewStyle().Foreground(colDim)
	StyleMuted  = lipgloss.NewStyle().Foreground(colMuted)
	StyleText   = lipgloss.NewStyle().Foreground(colText)

	StyleAccent  = lipgloss.NewStyle().Foreground(colPrimary)
	StyleAccent2 = lipgloss.NewStyle().Foreground(colPrimary2)
	StyleAccent3 = lipgloss.NewStyle().Foreground(colTertiary)
	StyleInfo    = lipgloss.NewStyle().Foreground(colSecondary)
	StyleOK      = lipgloss.NewStyle().Foreground(colOK).Bold(true)
	StyleBad     = lipgloss.NewStyle().Foreground(colBad).Bold(true)
	StyleWarn    = lipgloss.NewStyle().Foreground(colWarn)

	StyleSection = lipgloss.NewStyle().
			Foreground(colDim).
			Bold(true)

	StylePanel = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBorder).
			Padding(1, 2)

	StylePanelFocus = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBorderHL).
			Padding(1, 2)

	StyleSidebar = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBorder).
			Padding(1, 1)

	StyleCard = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBorderHL).
			Padding(1, 2)

	StyleHint = lipgloss.NewStyle().
			Foreground(colDim)

	StyleSelected = lipgloss.NewStyle().
			Foreground(colPrimary2).
			Bold(true)

	StyleSelectedRow = lipgloss.NewStyle().
				Foreground(colText).
				Background(colBgSel).
				Bold(true)

	StyleBadge = lipgloss.NewStyle().
			Background(colPrimary).
			Foreground(lipgloss.Color("#1A1B26")).
			Bold(true).
			Padding(0, 1)

	StyleBadgeDim = lipgloss.NewStyle().
			Background(colBorder).
			Foreground(colText).
			Padding(0, 1)

	StyleTagPill = lipgloss.NewStyle().
			Foreground(colTertiary).
			Background(lipgloss.Color("#2D2233")).
			Padding(0, 1)

	StyleKeyChip = lipgloss.NewStyle().
			Background(colBgChip).
			Foreground(colPrimary2).
			Bold(true).
			Padding(0, 1)

	StyleTabActive = lipgloss.NewStyle().
			Foreground(colPrimary).
			Bold(true)

	StyleTabInactive = lipgloss.NewStyle().
				Foreground(colMuted)

	StyleBreadcrumbSep = lipgloss.NewStyle().Foreground(colMuted)

	// Inline markdown styles — used by RenderInlineMD for short text.
	// The padding(0,1) gives inline code visual separation from surrounding
	// text via the background color, without inserting literal extra spaces.
	StyleInlineCode = lipgloss.NewStyle().
			Foreground(colPrimary2).
			Background(lipgloss.Color("#262936")).
			Padding(0, 1)

	StyleInlineBold = lipgloss.NewStyle().
			Foreground(colText).
			Bold(true)

	StyleInlineItalic = lipgloss.NewStyle().
				Foreground(colTertiary).
				Italic(true)

	StyleInlineStrike = lipgloss.NewStyle().
				Foreground(colMuted).
				Strikethrough(true)
)

// --- Top status line ----------------------------------------------------------

// TopBar renders a single-line status bar with breadcrumb on the left and
// `right` content on the right. The breadcrumb is built from `parts` joined
// with subtle chevrons.
func TopBar(width int, parts []string, right string) string {
	left := StyleTitle.Render("▌ pracq")
	sep := StyleBreadcrumbSep.Render(" › ")
	for _, p := range parts {
		if p == "" {
			continue
		}
		left += sep + StyleText.Render(p)
	}
	r := StyleSubtle.Render(right)
	gap := width - lipgloss.Width(left) - lipgloss.Width(r)
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + r
}

// --- Bottom hint bar ---------------------------------------------------------

// Hint represents one (key, label) pair, e.g. ("↑↓", "move").
type Hint struct{ Key, Label string }

// HintBar renders chips like `[↑↓] move  [⏎] open  ...`.
func HintBar(hints []Hint) string {
	parts := make([]string, 0, len(hints))
	for _, h := range hints {
		parts = append(parts, StyleKeyChip.Render(h.Key)+" "+StyleMuted.Render(h.Label))
	}
	return strings.Join(parts, "   ")
}

// Divider returns a thin horizontal rule of the given width.
func Divider(width int) string {
	if width < 1 {
		return ""
	}
	return StyleMuted.Render(strings.Repeat("─", width))
}

// --- Pills, tags, badges -----------------------------------------------------

// TagPill renders a single tag.
func TagPill(tag string) string {
	return StyleTagPill.Render(tag)
}

// TagsLine joins multiple tag pills.
func TagsLine(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	parts := make([]string, len(tags))
	for i, t := range tags {
		parts[i] = TagPill(t)
	}
	return strings.Join(parts, " ")
}

// DueBadge highlights an N-due count. Returns "" if n is 0.
func DueBadge(n int) string {
	if n <= 0 {
		return ""
	}
	return StyleBadge.Render("● " + intToStr(n))
}

// --- Progress + bars ---------------------------------------------------------

// ProgressBar draws a two-tone bar of the given width. percent is 0–100.
func ProgressBar(percent, width int) string {
	if width < 4 {
		width = 4
	}
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	filled := percent * width / 100
	if filled > width {
		filled = width
	}
	full := strings.Repeat("█", filled)
	empty := strings.Repeat("░", width-filled)
	return StyleAccent.Render(full) + StyleMuted.Render(empty)
}

// --- Rating chips ------------------------------------------------------------

// RatingChip renders one rating button with colored background.
func RatingChip(key, label string, color lipgloss.Color) string {
	return lipgloss.NewStyle().
		Background(color).
		Foreground(lipgloss.Color("#1A1B26")).
		Bold(true).
		Padding(0, 1).
		Render(key + " " + label)
}

func RatingChips() string {
	chips := []string{
		RatingChip("1", "Again", colBad),
		RatingChip("2", "Hard", colWarn),
		RatingChip("3", "Good", colOK),
		RatingChip("4", "Easy", colSecondary),
	}
	return strings.Join(chips, "  ")
}

// --- Tabs --------------------------------------------------------------------

// Tabs renders a horizontal mode-picker. `active` is the index that's selected.
func Tabs(labels []string, active int) string {
	parts := make([]string, len(labels))
	for i, l := range labels {
		if i == active {
			parts[i] = StyleTabActive.Render("[ "+l+" ]")
		} else {
			parts[i] = StyleTabInactive.Render("  "+l+"  ")
		}
	}
	return strings.Join(parts, "  ")
}

// --- MCQ choice markers ------------------------------------------------------

// ChoiceState classifies an MCQ choice for rendering.
type ChoiceState int

const (
	ChoiceNeutral       ChoiceState = iota // before answer
	ChoicePicked                           // user picked, was wrong
	ChoicePickedCorrect                    // user picked, was correct
	ChoiceCorrect                          // not picked but is correct (after answer)
	ChoiceDimmed                           // not picked, not correct (after answer)
)

func ChoiceMarker(idx int, state ChoiceState) string {
	num := intToStr(idx + 1)
	switch state {
	case ChoicePicked:
		return StyleBad.Render("●") + " " + StyleBad.Render(num) + "."
	case ChoicePickedCorrect:
		return StyleOK.Render("●") + " " + StyleOK.Render(num) + "."
	case ChoiceCorrect:
		return StyleOK.Render("○") + " " + StyleOK.Render(num) + "."
	case ChoiceDimmed:
		return StyleMuted.Render("○") + " " + StyleMuted.Render(num) + "."
	default:
		return StyleAccent2.Render("○") + " " + StyleSubtle.Render(num) + "."
	}
}

// --- Icons -------------------------------------------------------------------

func KindIcon(mcq bool) string {
	if mcq {
		return StyleInfo.Render("◇ MCQ")
	}
	return StyleAccent3.Render("◆ recall")
}

// DifficultyBadge renders a colored pill for the card's intrinsic difficulty.
// "medium" (the default) renders quietly; air/easy/hard stand out.
func DifficultyBadge(level string) string {
	if level == "" {
		level = "medium"
	}
	var fg lipgloss.Color
	var glyph string
	switch level {
	case "air":
		fg, glyph = colOK, "◦"
	case "easy":
		fg, glyph = colSecondary, "○"
	case "medium":
		fg, glyph = colPrimary2, "●"
	case "hard":
		fg, glyph = colBad, "◉"
	default:
		fg, glyph = colMuted, "·"
	}
	return lipgloss.NewStyle().Foreground(fg).Bold(true).Render(glyph + " " + level)
}

// --- Sidebar item ------------------------------------------------------------

// SidebarItem renders a single deck row in the persistent sidebar.
// `cursor` = true means the home-screen cursor is on this row.
// `active` = true means this is the deck of the current session/menu.
func SidebarItem(name string, cards, due int, cursor, active bool, width int) string {
	const numW = 4
	const dueW = 4
	nameW := width - numW - dueW - 4
	if nameW < 8 {
		nameW = 8
	}
	marker := "  "
	style := StyleText
	if cursor {
		marker = StyleAccent.Render("▌ ")
		style = StyleSelected
	} else if active {
		marker = StyleAccent2.Render("· ")
		style = StyleAccent2
	}
	dueStr := "    "
	if due > 0 {
		dueStr = StyleAccent.Render(PadRight("●"+intToStr(due), dueW))
	}
	return marker + style.Render(PadRight(truncStr(name, nameW), nameW)) + " " +
		StyleMuted.Render(PadRight(intToStr(cards), numW)) + dueStr
}

// --- Section header ----------------------------------------------------------

func SectionHeader(label string) string {
	return StyleSection.Render(strings.ToUpper(label))
}

// --- Helpers -----------------------------------------------------------------

func PadRight(s string, w int) string {
	cur := lipgloss.Width(s)
	if cur >= w {
		return s
	}
	return s + strings.Repeat(" ", w-cur)
}

func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

func truncStr(s string, n int) string {
	if lipgloss.Width(s) <= n {
		return s
	}
	rn := []rune(s)
	if len(rn) <= n-1 {
		return s
	}
	if n < 2 {
		return string(rn[:n])
	}
	return string(rn[:n-1]) + "…"
}
