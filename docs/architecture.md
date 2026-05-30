# Architecture

## Packages

```
main.go                  CLI entrypoint, subcommand routing, first-run seeding
internal/deck/           Markdown parser, loader, Card / Deck types
internal/store/          Per-card review state (SM-2) + append-only review log
internal/tui/            Bubble Tea models — root, sidebar, dashboard, card view
internal/importer/       External-format adapters: CSV, Anki TSV, SAT PDF
decks/                   Bundled decks shipped with the binary (seeded on first run)
```

## Data flow

```
   user                          ~/.pracq/decks/                ~/.pracq/state.json
    │                                  │                              │
    │  edit *.md                       │                              │
    ├─────────────────────────────────►│                              │
    │                                  │                              │
    │  r / launch                      │                              │
    │                                  │                              │
    ▼                                  ▼                              ▼
  TUI ◄──── deck.LoadAll ──────────────┘                              │
   │                                                                   │
   │  rate card  ─►  store.Apply (SM-2)  ─►  store.AddReview  ─►  Save │
   │                                                                   │
   └──────────────────────────────────────────────────────────────────►│
```

## TUI screens

- **Splash** — block-letter logo, auto-dismisses after 1.5s.
- **Home** — dashboard with greeting, streak, activity heatmap, deck spotlight,
  "next up" queue, daily reminder. Sidebar = persistent deck list.
- **Deck menu** — mode tabs (Study / Cram / Test / Browse), recommendation,
  due-by-bucket breakdown, mastery bar, sample cards.
- **Card** — meta strip with kind/difficulty/mode/position/streak/time, progress
  bar, question, then answer/choices, rating chips with next-interval previews,
  live session footer.
- **Summary** — accuracy bar, ratings histogram, next-review estimate.
- **Add** — in-app form (deck picker, question textinput, answer textarea).
- **Help** — keymap reference per screen.

The `layout()` function in `internal/tui/app.go` composes every non-splash
screen: top breadcrumb, optional sidebar + main panel, bottom hint bar.

## Bubble Tea wiring

```
type Root struct { … }

func (r *Root) Init() tea.Cmd { … }            // initial cmds (spinner tick, clock tick, splash timer)
func (r *Root) Update(msg) (Model, Cmd) { … }  // routes per-screen
func (r *Root) View() string { … }             // routes per-screen
```

Per-screen `update*` and `view*` methods. Sub-models (textinput, textarea,
spinner, progress) come from `charmbracelet/bubbles`.

## Subdeck mechanics

1. `deck.LoadAll(dir)` walks `dir` and one level of subdirectories.
2. Decks loaded from subdirs get `Group = <subdir-name>`.
3. Each card's `SourceDeck = parent deck.Name` is set during load.
4. `tui.loadDecks()` synthesizes a virtual `<Group> · all` deck per group;
   its Cards = union of all subdeck cards (still carrying their SourceDeck).
5. `keysForDeck` and `applyRating` resolve the store key from
   `card.SourceDeck` rather than the deck currently being studied, so the
   combined deck and the individual subdeck share review state.

## Difficulty

`Card.Difficulty` is parsed from a `[air|easy|medium|hard]` prefix on the
heading. Default is `medium`. It's purely an indicator — the SM-2 scheduler
ignores it. Renders as a colored pill in the card meta strip.

## Persistence schema

`~/.pracq/state.json`:

```json
{
  "state": {
    "Linux Commands:f1a2b3c4d5e6f7a8": {
      "ease": 2.5,
      "interval": 2.4,
      "reps": 3,
      "due": "2025-06-01T15:00:00Z",
      "last": "2025-05-30T15:00:00Z"
    },
    …
  },
  "reviews": [
    {"k": "Linux Commands:f1a2…", "t": "2025-05-30T15:00:00Z", "r": 3},
    …
  ]
}
```

- `state` keys are `deckName:cardHash`. Hash is SHA-1 of normalized front.
- `reviews` is append-only and trimmed at 5000 events. Drives streak +
  heatmap + today/this-week counters.
- v0 format (raw map without wrapper) is auto-detected and upgraded.

## SM-2 lite

In `internal/store/sm2.go`. Per-card state: `ease` (1.3–∞, default 2.5),
`interval` (days), `reps`, `due`. Rating effect:

- **Again** (1): reps=0, interval=0 (re-show this session), ease −= 0.2
- **Hard** (2): interval *= 1.2, ease −= 0.15
- **Good** (3): interval *= ease (or = 1 day on first review)
- **Easy** (4): interval *= ease * 1.3, ease += 0.15

Ease floors at 1.3. `due = now + interval days`.
