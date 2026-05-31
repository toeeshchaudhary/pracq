// Package tui contains the Bubble Tea models that drive pracq's interface.
package tui

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"

	"github.com/toeesh/pracq/internal/deck"
	"github.com/toeesh/pracq/internal/store"
)

type screen int

const (
	screenSplash screen = iota
	screenHome
	screenDeck
	screenCard
	screenSummary
	screenAdd
	screenHelp
)

type Mode int

const (
	ModeStudy Mode = iota
	ModeCram
	ModeTest
	ModeBrowse
)

func (m Mode) String() string {
	switch m {
	case ModeStudy:
		return "Study"
	case ModeCram:
		return "Cram"
	case ModeTest:
		return "Test"
	case ModeBrowse:
		return "Browse"
	}
	return "?"
}

func (m Mode) Description() string {
	switch m {
	case ModeStudy:
		return "Spaced repetition — only cards due now."
	case ModeCram:
		return "Every card, shuffled. No scheduling."
	case ModeTest:
		return "Multiple-choice only, scored."
	case ModeBrowse:
		return "Read-only flip-through. No grading."
	}
	return ""
}

type Config struct {
	DeckDir   string
	StatePath string
}

// Root is the top-level Bubble Tea model.
type Root struct {
	cfg      Config
	width    int
	height   int
	screen   screen
	prev     screen
	decks    []*deck.Deck
	store    *store.Store
	renderer *glamour.TermRenderer
	spinner  spinner.Model
	progress progress.Model

	homeCursor int
	modeCursor int
	curDeck    *deck.Deck

	session *session
	add     addForm

	status   string
	statusTo time.Time

	now time.Time

	// Cache of half-block-rendered image thumbnails keyed by absolute path so
	// we don't re-decode and re-resample on every Bubble Tea Update tick.
	imgCache map[string]string

	// Cache of glamour-rendered Markdown keyed by source string. Cleared on
	// window resize since renderer wrap width changes.
	mdCache map[string]string

	// Detected once at startup.
	isKitty bool
}

type session struct {
	deck          *deck.Deck
	mode          Mode
	queue         []int
	pos           int
	flipped       bool
	picked        int
	startedAt     time.Time
	cardStartedAt time.Time
	answered      int
	correct       int
	again         int
	hard          int
	good          int
	easy          int
	streak        int // current consecutive-correct run
	bestStreak    int
}

// tickMsg fires every 30 seconds to refresh the clock + due counts.
type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(30*time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// splashDoneMsg fires once after the splash auto-dismiss delay.
type splashDoneMsg struct{}

// Keep this short — the deck loader runs synchronously in New() before the
// splash even appears, so by the time the timer fires the data is long ready.
// 600ms is enough for the eye to register the logo without feeling like a wait.
func splashTimer() tea.Cmd {
	return tea.Tick(600*time.Millisecond, func(time.Time) tea.Msg { return splashDoneMsg{} })
}

func New(cfg Config) (*Root, error) {
	st, err := store.Open(cfg.StatePath)
	if err != nil {
		return nil, err
	}
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(colPrimary)

	pb := progress.New(
		progress.WithSolidFill("#A78BFA"),
		progress.WithoutPercentage(),
	)

	r := &Root{
		cfg:      cfg,
		store:    st,
		screen:   screenSplash,
		spinner:  sp,
		progress: pb,
		now:      time.Now(),
		imgCache: map[string]string{},
		mdCache:  map[string]string{},
		isKitty:  os.Getenv("KITTY_WINDOW_ID") != "" || strings.Contains(os.Getenv("TERM"), "kitty"),
	}
	if err := r.loadDecks(); err != nil {
		return nil, err
	}
	if rend, err := glamour.NewTermRenderer(
		glamour.WithStylesFromJSONBytes(glamourStyleJSON),
		glamour.WithWordWrap(80),
	); err == nil {
		r.renderer = rend
	}
	// Pre-populate terminal size so the very first View() has dimensions.
	// On some terminals Bubble Tea's WindowSizeMsg is delayed until the first
	// keypress, leaving the screen blank until the user "wakes" it.
	if w, h, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 && h > 0 {
		r.width, r.height = w, h
		r.progress.Width = clamp(r.mainContentWidth()-10, 20, 80)
	} else {
		r.width, r.height = 100, 28 // safe fallback
	}
	return r, nil
}

func (r *Root) loadDecks() error {
	if err := os.MkdirAll(r.cfg.DeckDir, 0o755); err != nil {
		return err
	}
	decks, err := deck.LoadAll(r.cfg.DeckDir)
	if err != nil {
		return err
	}
	// Synthesize a virtual "All of X" deck for each subdirectory group.
	// Cards on the virtual deck reference their original SourceDeck so that
	// study state stays in sync regardless of which entry you study from.
	byGroup := map[string][]*deck.Deck{}
	for _, d := range decks {
		if d.Group != "" {
			byGroup[d.Group] = append(byGroup[d.Group], d)
		}
	}
	var virtuals []*deck.Deck
	for group, members := range byGroup {
		v := &deck.Deck{
			Name:      deck.PrettifyGroupName(group) + " · all",
			Group:     group,
			IsVirtual: true,
			Tags:      []string{"all"},
		}
		for _, m := range members {
			v.Cards = append(v.Cards, m.Cards...)
		}
		virtuals = append(virtuals, v)
	}
	// Final ordering: top-level decks first (alphabetical), then for each group:
	// the virtual combined deck, then its member subdecks.
	var ordered []*deck.Deck
	for _, d := range decks {
		if d.Group == "" {
			ordered = append(ordered, d)
		}
	}
	// Group keys sorted alphabetically.
	groupKeys := make([]string, 0, len(byGroup))
	for k := range byGroup {
		groupKeys = append(groupKeys, k)
	}
	sortStrings(groupKeys)
	for _, gk := range groupKeys {
		for _, v := range virtuals {
			if v.Group == gk {
				ordered = append(ordered, v)
				break
			}
		}
		for _, d := range byGroup[gk] {
			ordered = append(ordered, d)
		}
	}
	r.decks = ordered
	return nil
}

func sortStrings(s []string) {
	sort.Strings(s)
}

func (r *Root) Init() tea.Cmd { return tea.Batch(r.spinner.Tick, tickCmd(), splashTimer()) }

func (r *Root) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		r.width = m.Width
		r.height = m.Height
		if rend, err := glamour.NewTermRenderer(
			glamour.WithAutoStyle(),
			glamour.WithWordWrap(clamp(r.mainContentWidth()-6, 20, 120)),
		); err == nil {
			r.renderer = rend
		}
		r.progress.Width = clamp(r.mainContentWidth()-10, 20, 80)
		return r, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		r.spinner, cmd = r.spinner.Update(msg)
		return r, cmd

	case tickMsg:
		r.now = time.Time(m)
		return r, tickCmd()

	case splashDoneMsg:
		if r.screen == screenSplash {
			r.screen = screenHome
		}
		return r, nil

	case statusMsg:
		if m.text != "" {
			r.setStatus(m.text)
		}
		return r, nil

	case tea.KeyMsg:
		if m.String() == "ctrl+c" {
			return r, tea.Quit
		}
		// Any key dismisses the splash early.
		if r.screen == screenSplash {
			r.screen = screenHome
			return r, nil
		}
		if r.screen != screenAdd && m.String() == "?" {
			if r.screen == screenHelp {
				r.screen = r.prev
			} else {
				r.prev = r.screen
				r.screen = screenHelp
			}
			return r, nil
		}
		switch r.screen {
		case screenHome:
			return r.updateHome(m)
		case screenDeck:
			return r.updateDeckMenu(m)
		case screenCard:
			return r.updateCard(m)
		case screenSummary:
			return r.updateSummary(m)
		case screenAdd:
			return r.updateAdd(m)
		case screenHelp:
			r.screen = r.prev
			return r, nil
		}
	}
	return r, nil
}

func (r *Root) View() string {
	if r.width == 0 {
		return ""
	}
	if r.width < 60 || r.height < 16 {
		return r.viewTooSmall()
	}
	switch r.screen {
	case screenSplash:
		return r.viewSplash()
	case screenHome:
		return r.viewHome()
	case screenDeck:
		return r.viewDeckMenu()
	case screenCard:
		return r.viewCard()
	case screenSummary:
		return r.viewSummary()
	case screenAdd:
		return r.viewAdd()
	case screenHelp:
		return r.viewHelp()
	}
	return ""
}

func (r *Root) viewTooSmall() string {
	msg := StyleWarn.Render("Window too small.") + "\n" +
		StyleSubtle.Render(fmt.Sprintf("Need at least 60×16, got %d×%d.", r.width, r.height))
	return lipgloss.Place(maxInt(r.width, 1), maxInt(r.height, 1),
		lipgloss.Center, lipgloss.Center, msg)
}

// ---------- SPLASH ----------

// Big block-letter PRACQ logo. Each row is the same width so it centers cleanly.
const splashBig = ` ██████╗ ██████╗  █████╗  ██████╗ ██████╗
 ██╔══██╗██╔══██╗██╔══██╗██╔════╝██╔═══██╗
 ██████╔╝██████╔╝███████║██║     ██║   ██║
 ██╔═══╝ ██╔══██╗██╔══██║██║     ██║▄▄ ██║
 ██║     ██║  ██║██║  ██║╚██████╗╚██████╔╝
 ╚═╝     ╚═╝  ╚═╝╚═╝  ╚═╝ ╚═════╝ ╚══▀▀═╝ `

// Smaller fallback for narrow terminals.
const splashSmall = ` ┌─┐┬─┐┌─┐┌─┐┌─┐
 ├─┘├┬┘├─┤│  │─┤
 ┴  ┴└─┴ ┴└─┘└─┘`

func (r *Root) viewSplash() string {
	logo := splashBig
	if r.width < 50 {
		logo = splashSmall
	}
	// Color each line a slightly different shade for a soft gradient effect.
	gradient := []lipgloss.Color{colPrimary2, colPrimary, colPrimary, colPrimary, colPrimary, colPrimary2}
	var coloredLines []string
	for i, line := range strings.Split(logo, "\n") {
		c := colPrimary
		if i < len(gradient) {
			c = gradient[i]
		}
		coloredLines = append(coloredLines, lipgloss.NewStyle().Foreground(c).Bold(true).Render(line))
	}
	logoStr := strings.Join(coloredLines, "\n")

	tagline := StyleAccent3.Italic(true).Render("flashcards · practice tests · " + version())
	totalCards := 0
	for _, d := range r.decks {
		totalCards += len(d.Cards)
	}
	stats := StyleSubtle.Render(fmt.Sprintf("%d deck%s loaded · %d card%s ready",
		len(r.decks), plural(len(r.decks)), totalCards, plural(totalCards)))

	hint := StyleMuted.Render("press any key to begin") + "  " +
		StyleKeyChip.Render("⏎")

	block := lipgloss.JoinVertical(lipgloss.Center,
		logoStr,
		"",
		tagline,
		"",
		stats,
		"",
		"",
		hint,
	)
	return lipgloss.Place(r.width, r.height, lipgloss.Center, lipgloss.Center, block)
}

// version returns the binary version embedded at build time.
// Kept as a function so the splash stays in sync with main's const.
func version() string { return "v0.1.0" }

// ---------- Layout ----------

// Layout geometry:
//   sidebar uses StyleSidebar.Width(sidebarInner) → rendered width = sidebarInner + 2 (border)
//   main column begins after sidebar + 1-char gap.
//   Main panels also have +2 border decoration, so their .Width() arg must subtract that
//   from the available column to avoid overflow & border-wrap.
const (
	sidebarInner       = 32 // characters available inside the sidebar's border
	sidebarRendered    = sidebarInner + 2
	sidebarGap         = 1
	mainPanelBorderPad = 2 // rounded border = 1 char each side
	sidebarBreakpoint  = 96
)

func (r *Root) hasSidebar() bool { return r.width >= sidebarBreakpoint }

// mainContentWidth is the Width() value to pass to a panel in the main column
// so that its rendered total never exceeds the terminal.
func (r *Root) mainContentWidth() int {
	if r.hasSidebar() {
		return r.width - sidebarRendered - sidebarGap - mainPanelBorderPad
	}
	return r.width - mainPanelBorderPad
}

// mainContentHeight is the Height() value to pass to a panel in the main column
// so that it visually matches the sidebar's full vertical extent.
func (r *Root) mainContentHeight() int {
	h := r.height - 3
	if r.status != "" && time.Now().Before(r.statusTo) {
		h -= 1
	}
	if h < 4 {
		h = 4
	}
	return h
}

// layout composes the full frame: top bar, optional sidebar + main, bottom hint bar.
func (r *Root) layout(breadcrumb []string, activeName, main string, hints []Hint) string {
	top := TopBar(r.width, breadcrumb, r.topRight())
	hintBar := HintBar(hints)
	status := ""
	if r.status != "" && time.Now().Before(r.statusTo) {
		status = "\n" + StyleAccent2.Render("✓ "+r.status)
	}

	// Reserve: top(1) + bottom(1) + gap above bottom(1) = 3 lines outside body.
	bodyHeight := r.height - 3
	if status != "" {
		bodyHeight -= 1
	}

	var body string
	if r.hasSidebar() {
		sidebar := r.renderSidebar(bodyHeight, activeName)
		// Stretch main panel to bodyHeight so the two columns end on the same row.
		mainStretched := lipgloss.NewStyle().Height(bodyHeight).Render(main)
		body = lipgloss.JoinHorizontal(lipgloss.Top, sidebar, " ", mainStretched)
	} else {
		body = main
	}

	bodyLines := lipgloss.Height(body)
	pad := bodyHeight - bodyLines
	if pad < 0 {
		pad = 0
	}

	return top + "\n" + body + strings.Repeat("\n", pad) + status + "\n" + hintBar
}

func (r *Root) topRight() string {
	clock := r.now.Format("15:04")
	totalDecks := len(r.decks)
	totalDue := 0
	for _, d := range r.decks {
		totalDue += r.store.DueCount(keysForDeck(d), r.now)
	}
	parts := []string{
		StyleSubtle.Render(fmt.Sprintf("%d deck%s", totalDecks, plural(totalDecks))),
	}
	if totalDue > 0 {
		parts = append(parts, StyleAccent.Render(fmt.Sprintf("%d due", totalDue)))
	}
	parts = append(parts, StyleSubtle.Render(clock))
	sep := "  " + StyleBreadcrumbSep.Render("·") + "  "
	return strings.Join(parts, sep)
}

func (r *Root) renderSidebar(height int, activeName string) string {
	width := sidebarInner
	var b strings.Builder
	b.WriteString(SectionHeader(" decks") + "\n\n")

	if len(r.decks) == 0 {
		b.WriteString(" " + StyleMuted.Render("no decks yet") + "\n")
	}

	now := r.now
	// If we have more decks than rows available, window around the active row.
	avail := height - 6 // header + padding + footer hint
	if avail < 1 {
		avail = 1
	}
	startIdx, endIdx := 0, len(r.decks)
	if len(r.decks) > avail {
		focus := r.homeCursor
		if r.screen != screenHome && r.curDeck != nil {
			for i, d := range r.decks {
				if d.Name == activeName {
					focus = i
					break
				}
			}
		}
		startIdx = focus - avail/2
		if startIdx < 0 {
			startIdx = 0
		}
		endIdx = startIdx + avail
		if endIdx > len(r.decks) {
			endIdx = len(r.decks)
			startIdx = endIdx - avail
		}
	}

	for i := startIdx; i < endIdx; i++ {
		d := r.decks[i]
		keys := keysForDeck(d)
		due := r.store.DueCount(keys, now)
		cursor := r.screen == screenHome && i == r.homeCursor
		active := !cursor && activeName != "" && d.Name == activeName
		// Subdeck members are indented; virtual "all" headers carry a ▼ glyph.
		indent := ""
		prefix := ""
		if d.IsVirtual {
			prefix = StyleAccent3.Render("▼ ")
		} else if d.Group != "" {
			indent = "  "
		}
		b.WriteString(indent + prefix + SidebarItem(d.Name, len(d.Cards), due, cursor, active, width-4-lipgloss.Width(indent)-lipgloss.Width(prefix)) + "\n")
	}

	if startIdx > 0 || endIdx < len(r.decks) {
		b.WriteString("\n " + StyleMuted.Render(fmt.Sprintf("%d–%d of %d", startIdx+1, endIdx, len(r.decks))) + "\n")
	}

	return StyleSidebar.Width(width).Height(height).Render(b.String())
}

func (r *Root) setStatus(s string) {
	r.status = s
	r.statusTo = time.Now().Add(3 * time.Second)
}

// ---------- HOME ----------

func (r *Root) updateHome(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.String() {
	case "q", "esc":
		return r, tea.Quit
	case "j", "down":
		if r.homeCursor < len(r.decks)-1 {
			r.homeCursor++
		}
	case "k", "up":
		if r.homeCursor > 0 {
			r.homeCursor--
		}
	case "g", "home":
		r.homeCursor = 0
	case "G", "end":
		if len(r.decks) > 0 {
			r.homeCursor = len(r.decks) - 1
		}
	case "enter", "l", "right":
		if len(r.decks) == 0 {
			return r, nil
		}
		r.curDeck = r.decks[r.homeCursor]
		r.modeCursor = 0
		r.screen = screenDeck
	case "a":
		r.add = newAddForm(r.decks, r.homeCursor)
		r.screen = screenAdd
	case "r":
		if err := r.loadDecks(); err != nil {
			r.setStatus("reload failed: " + err.Error())
		} else {
			r.setStatus(fmt.Sprintf("reloaded %d deck%s", len(r.decks), plural(len(r.decks))))
			if r.homeCursor >= len(r.decks) {
				r.homeCursor = 0
			}
		}
	}
	return r, nil
}

func (r *Root) viewHome() string {
	main := r.renderHomeMain()
	activeName := ""
	if len(r.decks) > 0 {
		activeName = r.decks[r.homeCursor].Name
	}
	hints := []Hint{
		{"↑↓", "move"}, {"⏎", "open"}, {"a", "add"},
		{"r", "reload"}, {"?", "help"}, {"q", "quit"},
	}
	return r.layout([]string{"home"}, activeName, main, hints)
}

func (r *Root) renderHomeMain() string {
	innerW := r.mainContentWidth()
	if len(r.decks) == 0 {
		return r.renderHomeEmpty(innerW)
	}

	var b strings.Builder

	// ── Greeting row ────────────────────────────────────────────────────
	greet, sub := greetingFor(r.now)
	name := userName()
	headline := greet
	if name != "" {
		headline += ", " + StyleAccent.Render(name)
	}
	headline += "."
	dateStr := r.now.Format("Monday · January 2 · 15:04")
	gap := innerW - lipgloss.Width(headline) - lipgloss.Width(dateStr) - 2
	if gap < 1 {
		gap = 1
	}
	b.WriteString(StyleText.Bold(true).Render(headline) + strings.Repeat(" ", gap) + StyleSubtle.Render(dateStr) + "\n")
	if sub != "" {
		b.WriteString(StyleSubtle.Render(sub) + "\n")
	}
	b.WriteString("\n")

	// ── Hero stats row ──────────────────────────────────────────────────
	streak := r.computeStreak()
	today := r.reviewsInLastHours(24)
	week := r.reviewsInLastHours(24 * 7)
	mastery := r.overallMastery()

	hero := []string{
		statPill(intToStr(streak), "day streak", colPrimary, streak > 0),
		statPill(intToStr(today), "today", colSecondary, today > 0),
		statPill(intToStr(week), "this week", colTertiary, week > 0),
		statPill(intToStr(mastery)+"%", "mastered", colOK, mastery > 0),
	}
	b.WriteString(strings.Join(hero, "   ") + "\n\n")

	// ── Activity heatmap (last 28 days) ─────────────────────────────────
	b.WriteString(sectionLine("activity", innerW, "last 28 days") + "\n\n")
	b.WriteString("  " + r.heatmap(28) + "\n")
	dateLabel := StyleMuted.Render("4 weeks ago")
	pad := innerW - lipgloss.Width(dateLabel) - lipgloss.Width("today") - 4
	if pad < 1 {
		pad = 1
	}
	b.WriteString("  " + dateLabel + strings.Repeat(" ", pad) + StyleMuted.Render("today") + "\n\n")

	// ── Selected deck spotlight ─────────────────────────────────────────
	d := r.decks[r.homeCursor]
	b.WriteString(sectionLine(strings.ToLower(d.Name), innerW, "") + "\n\n")

	due := r.store.DueCount(keysForDeck(d), r.now)
	reviewed, deckMastery := r.deckMastery(d)
	mcq, recall := splitKindCounts(d)

	statsRow := []string{
		StyleSubtle.Render(intToStr(len(d.Cards))) + " " + StyleMuted.Render("cards"),
		StyleAccent.Render("●"+intToStr(due)) + " " + StyleMuted.Render("due"),
		StyleAccent3.Render("◆"+intToStr(reviewed)) + " " + StyleMuted.Render("reviewed"),
		StyleOK.Render(intToStr(deckMastery)+"%") + " " + StyleMuted.Render("mastered"),
		StyleInfo.Render(intToStr(mcq)) + " " + StyleMuted.Render("MCQ") + StyleMuted.Render(" · ") +
			StyleAccent3.Render(intToStr(recall)) + " " + StyleMuted.Render("recall"),
	}
	b.WriteString("  " + strings.Join(statsRow, "   ") + "\n\n")

	barW := clamp(innerW-12, 30, 80)
	b.WriteString("  " + ProgressBar(deckMastery, barW) + "  " + StyleAccent.Render(intToStr(deckMastery)+"%") + "\n\n")

	// Three card peeks.
	for i, c := range d.Cards {
		if i >= 3 {
			break
		}
		icon := StyleAccent3.Render("◆")
		if c.Kind == deck.KindMCQ {
			icon = StyleInfo.Render("◇")
		}
		line := RenderInlineMD(truncStr(strings.ReplaceAll(c.Front, "\n", " "), innerW-8))
		b.WriteString("  " + icon + " " + StyleMuted.Render(line) + "\n")
	}

	// ── CTA ─────────────────────────────────────────────────────────────
	b.WriteString("\n")
	cta := r.suggestedCTA(d, due)
	b.WriteString("  " + cta + "\n")

	// ── Next up: top 3 other decks by due count ─────────────────────────
	queue := r.studyQueue(d, 4)
	if len(queue) > 0 {
		b.WriteString("\n" + sectionLine("next up", innerW, "after this one") + "\n\n")
		for _, q := range queue {
			line := "  " + StyleAccent3.Render("›") + " " +
				StyleText.Render(PadRight(q.name, 26)) + "  " +
				StyleMuted.Render(PadRight(intToStr(q.cards)+" cards", 12))
			if q.due > 0 {
				line += StyleAccent.Render("●"+intToStr(q.due)+" due")
			} else {
				line += StyleMuted.Render("all reviewed")
			}
			b.WriteString(line + "\n")
		}
	}

	// ── Footer line: rotating reminder ──────────────────────────────────
	b.WriteString("\n" + StyleMuted.Render("  "+pickReminder(r.now)))

	return StyleSidebar.Width(innerW).Height(r.mainContentHeight()).Render(b.String())
}

type queueItem struct {
	name  string
	cards int
	due   int
}

func (r *Root) studyQueue(skip *deck.Deck, n int) []queueItem {
	type entry struct {
		d   *deck.Deck
		due int
	}
	var entries []entry
	for _, d := range r.decks {
		if d == skip {
			continue
		}
		entries = append(entries, entry{d, r.store.DueCount(keysForDeck(d), r.now)})
	}
	// Sort by due desc, then name asc.
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].due != entries[j].due {
			return entries[i].due > entries[j].due
		}
		return entries[i].d.Name < entries[j].d.Name
	})
	if n > len(entries) {
		n = len(entries)
	}
	out := make([]queueItem, n)
	for i := 0; i < n; i++ {
		out[i] = queueItem{name: entries[i].d.Name, cards: len(entries[i].d.Cards), due: entries[i].due}
	}
	return out
}

var reminders = []string{
	"a card a day keeps the forgetting curve away.",
	"reviewing what you almost forgot is the whole point.",
	"easy now, easier next week.",
	"the cards you hate are the ones you need.",
	"showing up is most of it.",
	"five minutes counts.",
	"forgetting then remembering is when learning happens.",
	"interleaving beats blocking — try a different deck after this.",
	"recall, don't reread.",
	"sleep on it; the spaced-repetition algorithm assumes you will.",
}

func pickReminder(now time.Time) string {
	idx := now.YearDay() % len(reminders)
	return reminders[idx]
}

func (r *Root) renderHomeEmpty(innerW int) string {
	var b strings.Builder
	b.WriteString(StyleAccent.Bold(true).Render("Welcome to pracq.") + "\n\n")
	b.WriteString(StyleText.Render("No decks yet.") + "\n\n")
	b.WriteString(StyleMuted.Render("Either:\n") +
		StyleText.Render(" › ") + StyleMuted.Render("press ") + StyleAccent2.Render("a") + StyleMuted.Render(" to compose a card in-app, or\n") +
		StyleText.Render(" › ") + StyleMuted.Render("drop a ") + StyleAccent2.Render(".md") + StyleMuted.Render(" file into\n   ") +
		StyleAccent2.Render(r.cfg.DeckDir) + StyleMuted.Render(" and press ") + StyleAccent2.Render("r") + StyleMuted.Render(".") + "\n")
	return StyleSidebar.Width(innerW).Height(r.mainContentHeight()).Render(b.String())
}

func (r *Root) suggestedCTA(d *deck.Deck, due int) string {
	arrow := StyleAccent.Bold(true).Render(" →")
	enter := StyleKeyChip.Render("⏎")
	if due > 0 {
		return enter + " " + StyleText.Render(fmt.Sprintf("study %s now", d.Name)) +
			"    " + StyleMuted.Render(fmt.Sprintf("%d due", due)) + arrow
	}
	if reviewed, _ := r.deckMastery(d); reviewed == 0 {
		return enter + " " + StyleText.Render(fmt.Sprintf("start %s — %d new cards", d.Name, len(d.Cards))) + arrow
	}
	return enter + " " + StyleText.Render(fmt.Sprintf("cram %s — pick a mode", d.Name)) + arrow
}

// ── Stats helpers ────────────────────────────────────────────────────────

func (r *Root) reviewsInLastHours(hours int) int {
	cutoff := r.now.Add(-time.Duration(hours) * time.Hour)
	return len(r.store.ReviewsSince(cutoff))
}

// computeStreak returns the number of consecutive days (ending today or
// yesterday) on which the user reviewed at least one card.
func (r *Root) computeStreak() int {
	all := r.store.AllReviews()
	if len(all) == 0 {
		return 0
	}
	days := map[string]bool{}
	for _, rv := range all {
		days[rv.At.Format("2006-01-02")] = true
	}
	// Allow today OR yesterday as the anchor (so an early-morning user doesn't
	// see their streak reset before they study).
	today := r.now
	if !days[today.Format("2006-01-02")] {
		today = today.AddDate(0, 0, -1)
		if !days[today.Format("2006-01-02")] {
			return 0
		}
	}
	streak := 0
	for d := today; ; d = d.AddDate(0, 0, -1) {
		if !days[d.Format("2006-01-02")] {
			break
		}
		streak++
	}
	return streak
}

func (r *Root) overallMastery() int {
	total := 0
	mastered := 0
	for _, d := range r.decks {
		for _, c := range d.Cards {
			total++
			st := r.store.Get(store.Key(d.Name, c.Hash))
			if st.Reps >= 1 {
				mastered++
			}
		}
	}
	if total == 0 {
		return 0
	}
	return mastered * 100 / total
}

func (r *Root) heatmap(days int) string {
	// Bucket reviews by day.
	buckets := make([]int, days)
	for _, rv := range r.store.AllReviews() {
		diff := int(r.now.Sub(rv.At).Hours() / 24)
		if diff >= 0 && diff < days {
			buckets[days-1-diff]++
		}
	}
	max := 1
	for _, n := range buckets {
		if n > max {
			max = n
		}
	}
	chars := []string{"·", "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
	colors := []lipgloss.Color{colMuted, colMuted, colPrimary, colPrimary, colPrimary, colPrimary, colPrimary2, colPrimary2, colPrimary2}
	var sb strings.Builder
	for i, n := range buckets {
		if i > 0 {
			sb.WriteString(" ")
		}
		idx := 0
		if n > 0 {
			idx = 1 + (n-1)*(len(chars)-2)/max
			if idx >= len(chars) {
				idx = len(chars) - 1
			}
		}
		sb.WriteString(lipgloss.NewStyle().Foreground(colors[idx]).Render(chars[idx]))
	}
	return sb.String()
}

// ── Layout micro-helpers ─────────────────────────────────────────────────

// sectionLine renders "── LABEL · subtitle ─────…────" filling `width`.
// `width` is the available content width (after panel border + padding).
func sectionLine(label string, width int, subtitle string) string {
	lab := StyleSection.Render(strings.ToUpper(label))
	left := StyleMuted.Render("── ") + lab
	if subtitle != "" {
		left += " " + StyleMuted.Render("· "+subtitle)
	}
	left += " "
	// Subtract a safety margin: the panel has 2 chars of horizontal padding +
	// some renderers count emoji/box-drawing chars conservatively. Trim 4.
	pad := width - lipgloss.Width(left) - 4
	if pad < 0 {
		pad = 0
	}
	return left + StyleMuted.Render(strings.Repeat("─", pad))
}

// statPill renders a hero metric like " 7 day streak " with a colored bar prefix.
func statPill(value, label string, color lipgloss.Color, active bool) string {
	num := lipgloss.NewStyle().Foreground(color).Bold(true).Render(value)
	lab := StyleMuted.Render(label)
	prefix := StyleMuted.Render("│ ")
	if active {
		prefix = lipgloss.NewStyle().Foreground(color).Render("▌ ")
	}
	return prefix + num + " " + lab
}

func greetingFor(now time.Time) (string, string) {
	switch h := now.Hour(); {
	case h < 5:
		return "Burning the midnight oil", "consistency beats marathons"
	case h < 12:
		return "Good morning", "small wins, every day"
	case h < 17:
		return "Good afternoon", "twenty minutes is plenty"
	case h < 21:
		return "Good evening", "wrap the day with a few cards"
	default:
		return "Late night", "don't forget to sleep"
	}
}

func userName() string {
	if u := os.Getenv("USER"); u != "" && u != "root" {
		// Capitalize first rune.
		rs := []rune(u)
		rs[0] = upper(rs[0])
		return string(rs)
	}
	return ""
}

func upper(r rune) rune {
	if r >= 'a' && r <= 'z' {
		return r - 32
	}
	return r
}

// deckMastery returns (reviewed_count, mastery_percent) where mastery is the
// percentage of cards that have at least one "Good" or "Easy" review (reps >= 1).
func (r *Root) deckMastery(d *deck.Deck) (reviewed, mastery int) {
	if len(d.Cards) == 0 {
		return 0, 0
	}
	mastered := 0
	for _, c := range d.Cards {
		st := r.store.Get(store.Key(d.Name, c.Hash))
		if st.Reps > 0 || !st.LastReviewed.IsZero() {
			reviewed++
		}
		if st.Reps >= 1 {
			mastered++
		}
	}
	mastery = mastered * 100 / len(d.Cards)
	return
}

func splitKindCounts(d *deck.Deck) (mcq, recall int) {
	for _, c := range d.Cards {
		if c.Kind == deck.KindMCQ {
			mcq++
		} else {
			recall++
		}
	}
	return
}

// ---------- DECK MENU ----------

var allModes = []Mode{ModeStudy, ModeCram, ModeTest, ModeBrowse}

func (r *Root) updateDeckMenu(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.String() {
	case "esc", "q":
		r.screen = screenHome
	case "h", "left", "k", "up", "shift+tab":
		r.modeCursor = (r.modeCursor + len(allModes) - 1) % len(allModes)
	case "l", "right", "j", "down", "tab":
		r.modeCursor = (r.modeCursor + 1) % len(allModes)
	case "enter", " ":
		return r.startSession(allModes[r.modeCursor])
	case "1":
		return r.startSession(ModeStudy)
	case "2":
		return r.startSession(ModeCram)
	case "3":
		return r.startSession(ModeTest)
	case "4":
		return r.startSession(ModeBrowse)
	}
	return r, nil
}

func (r *Root) viewDeckMenu() string {
	d := r.curDeck
	innerW := r.mainContentWidth()

	var b strings.Builder

	// ── Title row ───────────────────────────────────────────────────────
	title := StyleAccent.Bold(true).Render(d.Name)
	tags := ""
	if len(d.Tags) > 0 {
		tags = TagsLine(d.Tags)
	}
	gap := innerW - lipgloss.Width(title) - lipgloss.Width(tags) - 4
	if gap < 1 {
		gap = 1
	}
	b.WriteString(title + strings.Repeat(" ", gap) + tags + "\n")

	// ── Stats line ──────────────────────────────────────────────────────
	due := r.store.DueCount(keysForDeck(d), r.now)
	reviewed, mastery := r.deckMastery(d)
	mcq, recall := splitKindCounts(d)
	statBits := []string{
		StyleText.Render(intToStr(len(d.Cards))) + " " + StyleMuted.Render("cards"),
		StyleAccent3.Render("◆"+intToStr(recall)) + " " + StyleMuted.Render("recall"),
		StyleInfo.Render("◇"+intToStr(mcq)) + " " + StyleMuted.Render("MCQ"),
		StyleAccent.Render("●"+intToStr(due)) + " " + StyleMuted.Render("due"),
		StyleOK.Render(intToStr(mastery)+"%") + " " + StyleMuted.Render("mastered"),
	}
	b.WriteString(strings.Join(statBits, "   ") + "\n\n")

	// ── Mastery bar ─────────────────────────────────────────────────────
	barW := clamp(innerW-16, 30, 80)
	b.WriteString(StyleSubtle.Render(PadRight("Mastery", 10)) + ProgressBar(mastery, barW) +
		"  " + StyleMuted.Render(intToStr(reviewed)+"/"+intToStr(len(d.Cards))+" reviewed") + "\n\n")

	// ── Recommendation banner ───────────────────────────────────────────
	recMode, recReason := r.recommendMode(d, due, reviewed)
	rec := StyleKeyChip.Render(" ✦ ") + " " +
		StyleSubtle.Render("recommended: ") +
		StyleAccent.Bold(true).Render(recMode.String()) + "   " +
		StyleMuted.Render(recReason)
	b.WriteString(rec + "\n\n")

	// ── Mode tabs ───────────────────────────────────────────────────────
	b.WriteString(sectionLine("pick a mode", innerW, "← →  tab") + "\n\n  ")
	labels := []string{ModeStudy.String(), ModeCram.String(), ModeTest.String(), ModeBrowse.String()}
	b.WriteString(Tabs(labels, r.modeCursor) + "\n\n")

	// ── Active mode focus panel ─────────────────────────────────────────
	mode := allModes[r.modeCursor]
	count := r.modeCount(d, mode)
	estMin := (count + 1) / 2 // ~30s/card heuristic

	var inner strings.Builder
	inner.WriteString(StyleAccent.Bold(true).Render(mode.String()) +
		StyleMuted.Render("  ·  ") + StyleSubtle.Render(modeTagline(mode)) + "\n\n")

	if count == 0 {
		inner.WriteString(StyleMuted.Render("Nothing available here right now.") + "\n")
		if mode == ModeStudy {
			inner.WriteString(StyleMuted.Render("Try ") + StyleAccent2.Render("Cram") +
				StyleMuted.Render(" to review everything, or come back later.") + "\n")
		}
	} else {
		// Quick facts.
		facts := []string{
			StyleAccent.Render(intToStr(count)) + " " + StyleMuted.Render("cards"),
			StyleInfo.Render("~"+intToStr(estMin)+" min"),
		}
		inner.WriteString("  " + strings.Join(facts, "   ") + "\n\n")

		// Sample card fronts.
		samples := samplesForMode(d, mode, 5)
		for _, idx := range samples {
			c := d.Cards[idx]
			icon := StyleAccent3.Render("◆")
			if c.Kind == deck.KindMCQ {
				icon = StyleInfo.Render("◇")
			}
			line := RenderInlineMD(truncStr(strings.ReplaceAll(c.Front, "\n", " "), innerW-14))
			inner.WriteString("   " + icon + " " + StyleText.Render(line) + "\n")
		}
		if count > len(samples) {
			inner.WriteString("   " + StyleMuted.Render(fmt.Sprintf("… and %d more", count-len(samples))) + "\n")
		}
	}

	b.WriteString(StylePanelFocus.Width(innerW - 6).Render(inner.String()) + "\n\n")

	// ── Due breakdown ───────────────────────────────────────────────────
	breakdown := r.dueBreakdown(d)
	totalCards := len(d.Cards)
	if totalCards == 0 {
		totalCards = 1
	}
	b.WriteString(sectionLine("due breakdown", innerW, "") + "\n\n")
	rowsBD := []struct {
		label string
		n     int
		style lipgloss.Style
	}{
		{"Overdue", breakdown.overdue, StyleBad},
		{"Due today", breakdown.today, StyleWarn},
		{"This week", breakdown.week, StyleAccent},
		{"Later", breakdown.later, StyleInfo},
		{"New (never seen)", breakdown.new_, StyleAccent3},
	}
	bw := clamp(innerW-26, 20, 50)
	for _, row := range rowsBD {
		filled := row.n * bw / totalCards
		if filled < 0 {
			filled = 0
		}
		if filled > bw {
			filled = bw
		}
		bar := row.style.Render(strings.Repeat("█", filled)) + StyleMuted.Render(strings.Repeat("░", bw-filled))
		b.WriteString("  " + StyleSubtle.Render(PadRight(row.label, 18)) + bar +
			"  " + row.style.Render(intToStr(row.n)) + "\n")
	}

	// ── History line ────────────────────────────────────────────────────
	last := r.lastReviewed(d)
	if !last.IsZero() {
		b.WriteString("\n" + StyleMuted.Render("  Last reviewed ") + StyleAccent2.Render(shortDuration(r.now.Sub(last))+" ago") + "\n")
	}

	hints := []Hint{
		{"←→", "switch mode"}, {"⏎", "start"}, {"1-4", "jump"},
		{"esc", "back"}, {"?", "help"},
	}
	body := StyleSidebar.Width(innerW).Height(r.mainContentHeight()).Render(b.String())
	return r.layout([]string{d.Name}, d.Name, body, hints)
}

type dueBucket struct {
	overdue, today, week, later, new_ int
}

func (r *Root) dueBreakdown(d *deck.Deck) dueBucket {
	var b dueBucket
	now := r.now
	endOfToday := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())
	endOfWeek := endOfToday.AddDate(0, 0, 7)
	for _, c := range d.Cards {
		st := r.store.Get(store.Key(d.Name, c.Hash))
		if st.Due.IsZero() && st.Reps == 0 {
			b.new_++
			continue
		}
		switch {
		case st.Due.Before(now):
			b.overdue++
		case !st.Due.After(endOfToday):
			b.today++
		case !st.Due.After(endOfWeek):
			b.week++
		default:
			b.later++
		}
	}
	return b
}

func (r *Root) lastReviewed(d *deck.Deck) time.Time {
	var latest time.Time
	for _, c := range d.Cards {
		st := r.store.Get(store.Key(d.Name, c.Hash))
		if st.LastReviewed.IsZero() {
			continue
		}
		if latest.IsZero() || st.LastReviewed.After(latest) {
			latest = st.LastReviewed
		}
	}
	return latest
}

func (r *Root) recommendMode(d *deck.Deck, due, reviewed int) (Mode, string) {
	switch {
	case due >= 3:
		return ModeStudy, fmt.Sprintf("%d cards your brain wants to see today", due)
	case reviewed == 0:
		return ModeCram, "first time through this deck"
	case reviewed < len(d.Cards)/2:
		mcq := 0
		for _, c := range d.Cards {
			if c.Kind == deck.KindMCQ {
				mcq++
			}
		}
		if mcq >= 5 {
			return ModeTest, "score yourself on the MCQs"
		}
		return ModeCram, "build coverage with a full pass"
	case due > 0:
		return ModeStudy, fmt.Sprintf("just %d cards to refresh", due)
	default:
		return ModeBrowse, "everything's reviewed — flip through to keep it fresh"
	}
}

func modeTagline(m Mode) string {
	switch m {
	case ModeStudy:
		return "spaced repetition · best for retention"
	case ModeCram:
		return "shuffled, no scheduling · best for exam week"
	case ModeTest:
		return "MCQ only · scored, no peeking"
	case ModeBrowse:
		return "read-only flip · zero pressure"
	}
	return ""
}

// samplesForMode returns up to `max` card indices that would appear in this mode.
func samplesForMode(d *deck.Deck, mode Mode, max int) []int {
	now := time.Now()
	var idx []int
	for i, c := range d.Cards {
		switch mode {
		case ModeStudy:
			// would need store reference; approximate by "all new + due" — we
			// don't have store here, so just show first cards
			idx = append(idx, i)
		case ModeTest:
			if c.Kind == deck.KindMCQ {
				idx = append(idx, i)
			}
		default:
			idx = append(idx, i)
		}
		if len(idx) >= max {
			break
		}
	}
	_ = now
	return idx
}

func (r *Root) modeCount(d *deck.Deck, mode Mode) int {
	switch mode {
	case ModeStudy:
		return r.store.DueCount(keysForDeck(d), r.now)
	case ModeTest:
		n := 0
		for _, c := range d.Cards {
			if c.Kind == deck.KindMCQ {
				n++
			}
		}
		return n
	default:
		return len(d.Cards)
	}
}

// ---------- CARD / SESSION ----------

func (r *Root) startSession(mode Mode) (tea.Model, tea.Cmd) {
	d := r.curDeck
	now := time.Now()
	idx := make([]int, 0, len(d.Cards))
	switch mode {
	case ModeStudy:
		for i, c := range d.Cards {
			st := r.store.Get(store.Key(d.Name, c.Hash))
			if st.Due.IsZero() || !st.Due.After(now) {
				idx = append(idx, i)
			}
		}
	case ModeCram:
		for i := range d.Cards {
			idx = append(idx, i)
		}
		shuffleInts(idx)
	case ModeTest:
		for i, c := range d.Cards {
			if c.Kind == deck.KindMCQ {
				idx = append(idx, i)
			}
		}
		shuffleInts(idx)
	case ModeBrowse:
		for i := range d.Cards {
			idx = append(idx, i)
		}
	}
	if len(idx) == 0 {
		switch mode {
		case ModeStudy:
			r.setStatus("Nothing due — try Cram instead.")
		case ModeTest:
			r.setStatus("No multiple-choice cards in this deck.")
		default:
			r.setStatus("This deck is empty.")
		}
		return r, nil
	}
	r.session = &session{
		deck:          d,
		mode:          mode,
		queue:         idx,
		picked:        -1,
		startedAt:     now,
		cardStartedAt: now,
	}
	r.screen = screenCard
	return r, nil
}

func (r *Root) updateCard(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	s := r.session
	if s == nil {
		r.screen = screenHome
		return r, nil
	}
	if s.pos >= len(s.queue) {
		r.screen = screenSummary
		return r, nil
	}
	c := s.deck.Cards[s.queue[s.pos]]
	switch m.String() {
	case "esc", "q":
		r.screen = screenSummary
		return r, nil
	case "o":
		// Open the card's figure full-quality. On Kitty this suspends the TUI
		// and runs `kitten icat --hold`; elsewhere it hands off to xdg-open.
		if c.Image != "" {
			return r, r.openFigure(s.deck, c)
		}
		return r, nil
	}
	if c.Kind == deck.KindMCQ {
		return r.updateMCQ(m, c)
	}
	return r.updateRecall(m, c)
}

func (r *Root) updateRecall(m tea.KeyMsg, c deck.Card) (tea.Model, tea.Cmd) {
	s := r.session
	if !s.flipped {
		switch m.String() {
		case "enter", " ", "space":
			s.flipped = true
		}
		return r, nil
	}
	if s.mode == ModeBrowse {
		switch m.String() {
		case "enter", " ", "space", "l", "right", "j", "down", "n":
			return r.advance()
		case "h", "left", "k", "up", "p":
			if s.pos > 0 {
				s.pos--
				s.flipped = false
			}
			return r, nil
		}
		return r, nil
	}
	var rate store.Rating
	switch m.String() {
	case "1":
		rate = store.RateAgain
		s.again++
	case "2":
		rate = store.RateHard
		s.hard++
	case "3":
		rate = store.RateGood
		s.good++
	case "4":
		rate = store.RateEasy
		s.easy++
	default:
		return r, nil
	}
	r.applyRating(c, rate)
	s.answered++
	if rate == store.RateAgain {
		s.streak = 0
	} else {
		s.correct++
		s.streak++
		if s.streak > s.bestStreak {
			s.bestStreak = s.streak
		}
	}
	return r.advance()
}

func (r *Root) updateMCQ(m tea.KeyMsg, c deck.Card) (tea.Model, tea.Cmd) {
	s := r.session

	if s.mode == ModeBrowse {
		switch m.String() {
		case "enter", " ", "space", "l", "right", "j", "down", "n":
			return r.advance()
		case "h", "left", "k", "up", "p":
			if s.pos > 0 {
				s.pos--
				s.flipped = false
				s.picked = -1
			}
			return r, nil
		}
		return r, nil
	}

	if s.picked == -1 {
		if len(m.Runes) != 1 {
			return r, nil
		}
		rn := m.Runes[0]
		if rn < '1' || rn > '9' {
			return r, nil
		}
		n := int(rn - '1')
		if n >= len(c.Choices) {
			return r, nil
		}
		s.picked = n
		s.answered++
		rate := store.RateAgain
		if c.Choices[n].Correct {
			s.correct++
			s.good++
			s.streak++
			if s.streak > s.bestStreak {
				s.bestStreak = s.streak
			}
			rate = store.RateGood
		} else {
			s.again++
			s.streak = 0
		}
		r.applyRating(c, rate)
		return r, nil
	}

	switch m.String() {
	case "enter", " ", "space", "l", "right", "n", "j", "down":
		return r.advance()
	}
	return r, nil
}

func (r *Root) applyRating(c deck.Card, rate store.Rating) {
	if r.session.mode == ModeBrowse {
		return
	}
	now := time.Now()
	owner := c.SourceDeck
	if owner == "" {
		owner = r.session.deck.Name
	}
	key := store.Key(owner, c.Hash)
	st := r.store.Get(key)
	cp := *st
	store.Apply(&cp, rate, now)
	r.store.Put(key, &cp)
	r.store.AddReview(key, int(rate), now)
	_ = r.store.Save()
}

func (r *Root) advance() (tea.Model, tea.Cmd) {
	s := r.session
	s.pos++
	s.flipped = false
	s.picked = -1
	s.cardStartedAt = time.Now()
	if s.pos >= len(s.queue) {
		r.screen = screenSummary
	}
	return r, nil
}

// resolveImagePath turns a card's relative image path into an absolute path
// using the deck file's directory (or the source deck's, for virtual decks).
func (r *Root) resolveImagePath(d *deck.Deck, c deck.Card) string {
	if c.Image == "" {
		return ""
	}
	if filepath.IsAbs(c.Image) {
		return c.Image
	}
	base := filepath.Dir(d.Path)
	if base == "" || base == "." {
		for _, dd := range r.decks {
			if dd.Name == c.SourceDeck && dd.Path != "" {
				base = filepath.Dir(dd.Path)
				break
			}
		}
	}
	if base == "" {
		base = r.cfg.DeckDir
	}
	return filepath.Join(base, c.Image)
}

// openFigure shows the card's figure in the best available viewer. On Kitty
// it suspends the TUI and runs `kitten icat --hold` for high-quality inline
// rendering; on other terminals it hands off to xdg-open / open. Returns a
// tea.Cmd in the Kitty case so Bubble Tea can release + restore the terminal
// cleanly.
func (r *Root) openFigure(d *deck.Deck, c deck.Card) tea.Cmd {
	path := r.resolveImagePath(d, c)
	if path == "" {
		return nil
	}
	if _, err := os.Stat(path); err != nil {
		r.setStatus("figure not found: " + path)
		return nil
	}
	if r.isKitty {
		if _, err := exec.LookPath("kitten"); err == nil {
			// `--hold` keeps the image up and waits for any keypress before
			// returning, so Bubble Tea doesn't reclaim the screen instantly.
			cmd := exec.Command("kitten", "icat", "--hold", "--align=center", path)
			return tea.ExecProcess(cmd, func(err error) tea.Msg {
				if err != nil {
					return statusMsg{text: "icat: " + err.Error()}
				}
				return nil
			})
		}
	}
	// Fallback: hand off to the system image viewer asynchronously.
	opener := "xdg-open"
	if _, err := exec.LookPath(opener); err != nil {
		opener = "open"
	}
	cmd := exec.Command(opener, path)
	if err := cmd.Start(); err != nil {
		r.setStatus("could not open: " + err.Error())
		return nil
	}
	r.setStatus("opening figure " + filepath.Base(path))
	return nil
}

// statusMsg lets background tasks set the transient status banner.
type statusMsg struct{ text string }

func (r *Root) viewCard() string {
	s := r.session
	if s == nil || s.pos >= len(s.queue) {
		return r.layout(nil, "", "", nil)
	}
	c := s.deck.Cards[s.queue[s.pos]]
	innerW := r.mainContentWidth()
	owner := c.SourceDeck
	if owner == "" {
		owner = s.deck.Name
	}
	st := r.store.Get(store.Key(owner, c.Hash))
	pct := int(float64(s.pos) / float64(len(s.queue)) * 100)
	if s.flipped || s.picked != -1 {
		pct = int(float64(s.pos+1) / float64(len(s.queue)) * 100)
	}

	var b strings.Builder

	// ── Top meta row: kind · difficulty · mode · pos · streak · time-on-card ─
	leftBits := []string{
		KindIcon(c.Kind == deck.KindMCQ),
		DifficultyBadge(string(c.Difficulty)),
		StyleSubtle.Render(s.mode.String()),
		StyleSubtle.Render(fmt.Sprintf("%d / %d", s.pos+1, len(s.queue))),
	}
	if c.Image != "" {
		leftBits = append(leftBits, StyleInfo.Render("▣ figure"))
	}
	rightBits := []string{}
	if s.streak >= 2 {
		rightBits = append(rightBits, StyleOK.Render("▌ "+intToStr(s.streak)+" streak"))
	}
	cardElapsed := time.Since(s.cardStartedAt).Round(time.Second)
	rightBits = append(rightBits, StyleMuted.Render(fmtTime(cardElapsed)+" on card"))
	rightBits = append(rightBits, StyleAccent.Render(intToStr(pct)+"%"))

	sep := "   " + StyleBreadcrumbSep.Render("·") + "   "
	left := strings.Join(leftBits, sep)
	right := strings.Join(rightBits, sep)
	gap := innerW - lipgloss.Width(left) - lipgloss.Width(right) - 4
	if gap < 1 {
		gap = 1
	}
	b.WriteString(left + strings.Repeat(" ", gap) + right + "\n")
	b.WriteString(ProgressBar(pct, innerW-6) + "\n\n")

	// ── Card metadata strip (history of THIS card) ──────────────────────
	cardMeta := r.renderCardMeta(st)
	if cardMeta != "" {
		b.WriteString(cardMeta + "\n\n")
	}

	// ── Question ────────────────────────────────────────────────────────
	b.WriteString(sectionLine("question", innerW, "") + "\n\n")
	b.WriteString(r.renderMD(c.Front))
	if c.Image != "" {
		b.WriteString("\n" + r.renderImageThumb(s.deck, c, innerW) + "\n")
	}

	// ── Body: answer or choices ─────────────────────────────────────────
	switch c.Kind {
	case deck.KindRecall:
		if s.flipped {
			b.WriteString("\n" + sectionLine("answer", innerW, "") + "\n\n")
			if c.Back == "" {
				b.WriteString(StyleMuted.Render("(no answer recorded)") + "\n")
			} else {
				b.WriteString(r.renderMD(c.Back))
			}
			if s.mode != ModeBrowse {
				b.WriteString("\n" + sectionLine("how well did you know it", innerW, "") + "\n\n")
				b.WriteString(r.ratingRow(st))
			}
		} else {
			b.WriteString("\n  " + StyleMuted.Render("press ") + StyleKeyChip.Render("⏎") + StyleMuted.Render(" to reveal the answer") + "\n")
		}
	case deck.KindMCQ:
		b.WriteString("\n" + sectionLine("choices", innerW, "") + "\n\n")
		for i, ch := range c.Choices {
			state := ChoiceNeutral
			if s.picked != -1 {
				switch {
				case i == s.picked && ch.Correct:
					state = ChoicePickedCorrect
				case i == s.picked && !ch.Correct:
					state = ChoicePicked
				case ch.Correct:
					state = ChoiceCorrect
				default:
					state = ChoiceDimmed
				}
			}
			b.WriteString("  " + renderMCQChoice(i, RenderInlineMD(ch.Text), state, s.picked != -1) + "\n")
		}
		if s.picked != -1 {
			verdict := StyleOK.Bold(true).Render("  ✓ Correct")
			if !c.Choices[s.picked].Correct {
				verdict = StyleBad.Bold(true).Render("  ✗ Not quite")
			}
			b.WriteString("\n" + verdict + "\n")
			if c.Explain != "" {
				b.WriteString("\n" + sectionLine("explanation", innerW, "") + "\n\n")
				b.WriteString(r.renderMD(c.Explain))
			}
		}
	}

	// ── Push footer (session stats) to bottom ───────────────────────────
	footerLines := r.sessionFooter(s, innerW-6)
	if footerLines != "" {
		curLines := lipgloss.Height(b.String())
		footH := lipgloss.Height(footerLines)
		panelInnerH := r.mainContentHeight() - 2
		gap := panelInnerH - curLines - footH
		if gap < 1 {
			gap = 1
		}
		b.WriteString(strings.Repeat("\n", gap) + footerLines)
	}

	body := StyleCard.Width(innerW).Height(r.mainContentHeight()).Render(b.String())

	var hints []Hint
	switch {
	case c.Kind == deck.KindMCQ && s.picked == -1:
		hints = []Hint{{"1-9", "pick"}, {"esc", "end"}, {"?", "help"}}
	case c.Kind == deck.KindMCQ:
		hints = []Hint{{"⏎", "next"}, {"esc", "end"}}
	case !s.flipped:
		hints = []Hint{{"⏎", "reveal"}, {"esc", "end"}}
	case s.mode == ModeBrowse:
		hints = []Hint{{"⏎/n", "next"}, {"p", "prev"}, {"esc", "end"}}
	default:
		hints = []Hint{
			{"1", "again"}, {"2", "hard"}, {"3", "good"}, {"4", "easy"},
			{"esc", "end"},
		}
	}
	if c.Image != "" {
		hints = append(hints, Hint{"o", "open figure"})
	}
	bread := []string{s.deck.Name, s.mode.String(), fmt.Sprintf("%d/%d", s.pos+1, len(s.queue))}
	return r.layout(bread, s.deck.Name, body, hints)
}

// renderCardMeta returns a one-liner with this card's review history.
// Empty string if the card has never been reviewed.
func (r *Root) renderCardMeta(st *store.CardState) string {
	if st.Reps == 0 && st.LastReviewed.IsZero() {
		return StyleMuted.Render("  new card · first time seeing this one")
	}
	parts := []string{}
	parts = append(parts, StyleSubtle.Render("reviewed ")+StyleText.Render(intToStr(st.Reps)+"×"))
	parts = append(parts, StyleSubtle.Render("ease ")+StyleText.Render(fmt.Sprintf("%.2f", st.Ease)))
	if !st.LastReviewed.IsZero() {
		parts = append(parts, StyleSubtle.Render("last ")+StyleText.Render(shortDuration(time.Since(st.LastReviewed))+" ago"))
	}
	sep := "  " + StyleBreadcrumbSep.Render("·") + "  "
	return StyleMuted.Render("  this card  ") + strings.Join(parts, sep)
}

// ratingRow renders the four rating chips with the next-interval each one would
// produce for the current card, so the user can grade themselves intelligently.
func (r *Root) ratingRow(st *store.CardState) string {
	preview := func(rate store.Rating) string {
		cp := *st
		store.Apply(&cp, rate, time.Now())
		return shortDuration(cp.Due.Sub(time.Now()))
	}
	chips := []string{
		RatingChip("1", "Again", colBad),
		RatingChip("2", "Hard", colWarn),
		RatingChip("3", "Good", colOK),
		RatingChip("4", "Easy", colSecondary),
	}
	intervals := []string{
		StyleBad.Render("+" + preview(store.RateAgain)),
		StyleWarn.Render("+" + preview(store.RateHard)),
		StyleOK.Render("+" + preview(store.RateGood)),
		StyleInfo.Render("+" + preview(store.RateEasy)),
	}
	// Render chips on row 1, intervals on row 2, column-aligned.
	colW := 14
	var row1, row2 strings.Builder
	for i := range chips {
		row1.WriteString(PadRight(chips[i], colW))
		row2.WriteString(PadRight(intervals[i], colW))
	}
	return "  " + row1.String() + "\n  " + row2.String() + "\n"
}

// renderMCQChoice renders a single MCQ option with a key-chip + colored text.
func renderMCQChoice(idx int, text string, state ChoiceState, answered bool) string {
	num := intToStr(idx + 1)
	var chip, body, suffix string
	switch state {
	case ChoicePicked:
		chip = lipgloss.NewStyle().Background(colBad).Foreground(lipgloss.Color("#1A1B26")).Bold(true).Padding(0, 1).Render(num)
		body = StyleBad.Render(text)
		suffix = "  " + StyleBad.Render("✗ your pick")
	case ChoicePickedCorrect:
		chip = lipgloss.NewStyle().Background(colOK).Foreground(lipgloss.Color("#1A1B26")).Bold(true).Padding(0, 1).Render(num)
		body = StyleOK.Render(text)
		suffix = "  " + StyleOK.Render("✓ your pick")
	case ChoiceCorrect:
		chip = lipgloss.NewStyle().Background(colOK).Foreground(lipgloss.Color("#1A1B26")).Bold(true).Padding(0, 1).Render(num)
		body = StyleOK.Render(text)
		suffix = "  " + StyleOK.Render("correct answer")
	case ChoiceDimmed:
		chip = StyleMuted.Render(" " + num + " ")
		body = StyleMuted.Render(text)
	default: // neutral, before answering
		chip = StyleKeyChip.Render(num)
		body = StyleText.Render(text)
	}
	_ = answered
	return chip + "  " + body + suffix
}

// fmtTime formats short durations as M:SS, falling back to seconds under 1m.
func fmtTime(d time.Duration) string {
	s := int(d.Seconds())
	if s < 60 {
		return fmt.Sprintf("%ds", s)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// renderImageThumb returns a half-block ANSI thumbnail of the card's figure
// (cached by absolute path). Falls back to a "figure available" hint if the
// image can't be decoded or doesn't exist.
func (r *Root) renderImageThumb(d *deck.Deck, c deck.Card, panelInnerW int) string {
	path := r.resolveImagePath(d, c)
	if path == "" {
		return ""
	}
	thumb, cached := r.imgCache[path]
	if !cached {
		// Reasonable thumb size that fits inside the card panel.
		w := clamp(panelInnerW-10, 30, 70)
		h := clamp(r.mainContentHeight()/3, 8, 18)
		rendered, err := RenderImageBlocks(path, w, h)
		if err != nil {
			rendered = ""
		}
		r.imgCache[path] = rendered
		thumb = rendered
	}
	hint := "  " + StyleInfo.Render("▣ figure") + "  " +
		StyleMuted.Render("press ") + StyleKeyChip.Render("o") +
		StyleMuted.Render(" for full quality")
	if thumb == "" {
		return hint
	}
	return thumb + "\n" + hint
}

// sessionFooter renders a small footer with running session stats.
func (r *Root) sessionFooter(s *session, width int) string {
	if s.answered == 0 {
		// First card — show elapsed only.
		dur := time.Since(s.startedAt).Round(time.Second)
		return Divider(width) + "\n" +
			StyleSubtle.Render("  session  ") + StyleMuted.Render(dur.String())
	}
	acc := s.correct * 100 / s.answered
	dur := time.Since(s.startedAt).Round(time.Second)
	var parts []string
	parts = append(parts, StyleSubtle.Render("answered ")+StyleText.Render(intToStr(s.answered)))
	parts = append(parts, StyleSubtle.Render("accuracy ")+StyleAccent.Render(intToStr(acc)+"%"))
	if s.again > 0 {
		parts = append(parts, StyleBad.Render(intToStr(s.again)+" again"))
	}
	if s.hard > 0 {
		parts = append(parts, StyleWarn.Render(intToStr(s.hard)+" hard"))
	}
	if s.good > 0 {
		parts = append(parts, StyleOK.Render(intToStr(s.good)+" good"))
	}
	if s.easy > 0 {
		parts = append(parts, StyleInfo.Render(intToStr(s.easy)+" easy"))
	}
	parts = append(parts, StyleMuted.Render(dur.String()))
	sep := "   " + StyleBreadcrumbSep.Render("·") + "   "
	return Divider(width) + "\n  " + strings.Join(parts, sep)
}

// ---------- SUMMARY ----------

func (r *Root) updateSummary(m tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.String() {
	case "enter", " ", "q", "esc", "h", "left":
		r.session = nil
		r.screen = screenHome
	}
	return r, nil
}

func (r *Root) viewSummary() string {
	s := r.session
	if s == nil {
		r.screen = screenHome
		return r.viewHome()
	}
	dur := time.Since(s.startedAt).Round(time.Second)
	innerW := r.mainContentWidth()

	acc := 0
	if s.answered > 0 {
		acc = s.correct * 100 / s.answered
	}

	var b strings.Builder
	b.WriteString(StyleAccent.Bold(true).Render("✦ Session complete") + "\n\n")

	row := func(label, value string) string {
		return StyleSubtle.Render(PadRight(label, 12)) + "  " + StyleText.Render(value)
	}
	b.WriteString(row("Deck", s.deck.Name) + "\n")
	b.WriteString(row("Mode", s.mode.String()) + "\n")
	b.WriteString(row("Time", dur.String()) + "\n")
	b.WriteString(row("Answered", fmt.Sprintf("%d / %d", s.answered, len(s.queue))) + "\n\n")

	barW := clamp(innerW-24, 20, 60)
	b.WriteString(StyleSubtle.Render(PadRight("Accuracy", 12)) + "  ")
	b.WriteString(ProgressBar(acc, barW) + "  " + StyleAccent.Render(fmt.Sprintf("%d%%", acc)) + "\n\n")

	if s.mode != ModeBrowse {
		b.WriteString(SectionHeader("ratings") + "\n\n")
		totals := []struct {
			name  string
			n     int
			style lipgloss.Style
		}{
			{"Again", s.again, StyleBad},
			{"Hard", s.hard, StyleWarn},
			{"Good", s.good, StyleOK},
			{"Easy", s.easy, StyleInfo},
		}
		max := 1
		for _, t := range totals {
			if t.n > max {
				max = t.n
			}
		}
		for _, t := range totals {
			bw := t.n * (barW - 10) / max
			if bw < 0 {
				bw = 0
			}
			bar := t.style.Render(strings.Repeat("█", bw)) + StyleMuted.Render(strings.Repeat("░", (barW-10)-bw))
			b.WriteString(fmt.Sprintf("  %s  %s  %s\n",
				t.style.Render(PadRight(t.name, 6)),
				bar,
				StyleSubtle.Render(fmt.Sprintf("%d", t.n)),
			))
		}
	}

	if s.mode != ModeBrowse {
		nextDue := r.nextDueIn(s.deck)
		if nextDue != "" {
			b.WriteString("\n" + StyleSubtle.Render("Next review in this deck: ") + StyleAccent2.Render(nextDue) + "\n")
		}
	}

	body := StyleCard.Width(innerW).Height(r.mainContentHeight()).Render(b.String())
	hints := []Hint{{"⏎", "home"}, {"q", "quit"}}
	return r.layout([]string{s.deck.Name, "summary"}, s.deck.Name, body, hints)
}

func (r *Root) nextDueIn(d *deck.Deck) string {
	now := time.Now()
	var earliest time.Time
	for _, c := range d.Cards {
		st := r.store.Get(store.Key(d.Name, c.Hash))
		if st.Due.IsZero() {
			continue
		}
		if earliest.IsZero() || st.Due.Before(earliest) {
			earliest = st.Due
		}
	}
	if earliest.IsZero() {
		return ""
	}
	if !earliest.After(now) {
		return "now"
	}
	return shortDuration(earliest.Sub(now))
}

// ---------- HELP ----------

func (r *Root) viewHelp() string {
	var b strings.Builder
	b.WriteString(StyleAccent.Bold(true).Render("✦ Help") + "\n\n")
	sections := [][2]string{
		{"Home", "↑/↓ or j/k move · g/G top/bottom · enter open · a add card · r reload · q quit"},
		{"Deck menu", "←/→ or tab switch mode · enter or 1-4 start · esc back"},
		{"Recall card", "enter reveal · 1 again · 2 hard · 3 good · 4 easy · esc end session"},
		{"MCQ card", "1-9 pick · enter next · esc end session"},
		{"Browse", "enter / n next · p previous · esc end"},
		{"Add", "tab move field · ctrl+s save · esc cancel · n toggle new deck"},
		{"Anywhere", "? help · ctrl+c quit immediately"},
	}
	for _, s := range sections {
		b.WriteString(StyleAccent3.Render("› "+s[0]) + "\n")
		b.WriteString("  " + StyleText.Render(s[1]) + "\n\n")
	}
	b.WriteString(StyleSubtle.Render("Decks   ") + StyleAccent2.Render(r.cfg.DeckDir) + "\n")
	b.WriteString(StyleSubtle.Render("State   ") + StyleAccent2.Render(r.cfg.StatePath) + "\n")
	body := StyleCard.Width(r.mainContentWidth()).Height(r.mainContentHeight()).Render(b.String())
	hints := []Hint{{"any", "back"}}
	return r.layout([]string{"help"}, "", body, hints)
}

// ---------- Markdown ----------

func (r *Root) renderMD(s string) string {
	if s == "" {
		return ""
	}
	if cached, ok := r.mdCache[s]; ok {
		return cached
	}
	var out string
	if r.renderer == nil {
		out = StyleText.Render(s) + "\n"
	} else {
		rendered, err := r.renderer.Render(s)
		if err != nil {
			out = StyleText.Render(s) + "\n"
		} else {
			out = strings.TrimRight(rendered, "\n") + "\n"
		}
	}
	r.mdCache[s] = out
	return out
}

// ---------- Helpers ----------

func keysForDeck(d *deck.Deck) []string {
	keys := make([]string, len(d.Cards))
	for i, c := range d.Cards {
		owner := c.SourceDeck
		if owner == "" {
			owner = d.Name
		}
		keys[i] = store.Key(owner, c.Hash)
	}
	return keys
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func clamp(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func shuffleInts(a []int) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := len(a) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		a[i], a[j] = a[j], a[i]
	}
}

func shortDuration(d time.Duration) string {
	if d < time.Minute {
		return "<1m"
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	days := int(d.Hours()) / 24
	return fmt.Sprintf("%dd", days)
}

// Run is a thin entrypoint used by main.
func Run(cfg Config) error {
	root, err := New(cfg)
	if err != nil {
		return err
	}
	p := tea.NewProgram(root, tea.WithAltScreen())
	_, err = p.Run()
	return err
}

func EnsureDir(p string) error { return os.MkdirAll(p, 0o755) }

func DeckFilePath(dir, name string) string {
	return filepath.Join(dir, name+".md")
}
