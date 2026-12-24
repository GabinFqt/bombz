package game

import (
	"encoding/json"
	"math/rand/v2"
	"time"
)

type (
	ButtonLabel string
	ButtonColor string
)

var (
	buttonLabels = []ButtonLabel{"BOUM", "STOP", "APPUIE", "TIENS"}
	buttonColors = []ButtonColor{"red", "blue", "yellow", "white"}
)

// tapLimit separates a tap from a hold. It leaves room for network jitter.
const tapLimit = 700 * time.Millisecond

// displayGrace accepts a digit that has just left the display: the defuser saw
// it before the network delivered the release.
const displayGrace = 350 * time.Millisecond

// ButtonRule says whether to tap or hold. Empty conditions always match.
type ButtonRule struct {
	Label ButtonLabel `json:"label,omitempty"`
	Color ButtonColor `json:"color,omitempty"`
	Edge  EdgeTest    `json:"edge,omitempty"`
	Hold  bool        `json:"hold"`
}

func (r ButtonRule) matches(label ButtonLabel, color ButtonColor, edge Edgework) bool {
	return (r.Label == "" || r.Label == label) && (r.Color == "" || r.Color == color) && r.Edge.matches(edge)
}

// ButtonPage explains when to tap or hold, and when to release a held button.
type ButtonPage struct {
	Rules []ButtonRule `json:"rules"`
	// Release gives, for each strip color, the digit that must be on display.
	// If there are two tables, the second one is for when Edge does not hold.
	Release []map[ButtonColor]int `json:"release"`
	Edge    EdgeTest              `json:"edge,omitempty"`
}

func newButtonPage(rng *rand.Rand, g Grade) ButtonPage {
	l, c := sample(rng, buttonLabels, len(buttonLabels)), sample(rng, buttonColors, len(buttonColors))
	edge := func() EdgeTest { return pick(rng, edgeTests) }
	p := ButtonPage{Rules: [][]ButtonRule{
		{{Label: l[0], Edge: edge()}, {Color: c[0]}, {Label: l[1]}, {}},
		{{Label: l[0], Color: c[0]}, {Color: c[1], Edge: edge()}, {Label: l[1]}, {Color: c[2]}, {}},
		{{Label: l[0], Color: c[0]}, {Label: l[1], Edge: edge()}, {Label: l[2], Color: c[1]}, {Color: c[2], Edge: edge()}, {Label: l[0]}, {Color: c[3]}, {}},
	}[g-1]}
	hold := rng.IntN(2) == 0
	for i := range p.Rules { // actions alternate, so that every rule matters
		p.Rules[i].Hold = hold == (i%2 == 0)
	}
	if g > 1 {
		p.Edge = edge()
	}
	for range g.of(1, 2, 2) {
		table, digits := map[ButtonColor]int{}, sample(rng, []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, len(buttonColors))
		for i, c := range buttonColors {
			table[c] = digits[i]
		}
		p.Release = append(p.Release, table)
	}
	return p
}

func (p ButtonPage) digit(strip ButtonColor, edge Edgework) int {
	if p.Edge.matches(edge) {
		return p.Release[0][strip]
	}
	return p.Release[1][strip]
}

func (p ButtonPage) solve(label ButtonLabel, color ButtonColor, edge Edgework) (rule int, hold bool) {
	for i, r := range p.Rules {
		if r.matches(label, color, edge) {
			return i, r.Hold
		}
	}
	panic("game: button rules must end with a catch-all rule")
}

type buttonRound struct {
	label ButtonLabel
	color ButtonColor
	strip ButtonColor
	hold  bool
	digit int
}

type buttonModule struct {
	rounds  []buttonRound
	done    int
	pressed time.Time // zero when the button is up
}

func newButton(page ButtonPage, edge Edgework, g Grade, rng *rand.Rand) *buttonModule {
	m := &buttonModule{}
	for range g.of(1, 2, 2) {
		wanted := rng.IntN(len(page.Rules))
		r := buttonRound{strip: pick(rng, buttonColors)}
		for range 200 {
			r.label, r.color = pick(rng, buttonLabels), pick(rng, buttonColors)
			var rule int
			if rule, r.hold = page.solve(r.label, r.color, edge); rule == wanted {
				break
			}
		}
		r.digit = page.digit(r.strip, edge)
		m.rounds = append(m.rounds, r)
	}
	return m
}

// current is the round in progress, or the last one once solved.
func (m *buttonModule) current() buttonRound { return m.rounds[min(m.done, len(m.rounds)-1)] }

func (m *buttonModule) Kind() Kind { return KindButton }

func (m *buttonModule) View() any {
	r := m.current()
	v := map[string]any{"label": r.label, "color": r.color, "pressed": !m.pressed.IsZero(), "done": m.done, "rounds": len(m.rounds)}
	if !m.pressed.IsZero() {
		v["strip"] = r.strip
	}
	return v
}

func (m *buttonModule) Answer() any {
	r := m.current()
	if !r.hold {
		return map[string]any{"hold": false}
	}
	return map[string]any{"hold": true, "digit": r.digit, "strip": r.strip}
}

func (m *buttonModule) Act(action json.RawMessage, ctx Context) Result {
	var a struct{ Press *bool }
	if json.Unmarshal(action, &a) != nil || a.Press == nil || *a.Press == !m.pressed.IsZero() {
		return Ignored
	}
	if *a.Press {
		m.pressed = ctx.Now
		return Progress
	}
	held, r := ctx.Now.Sub(m.pressed), m.current()
	m.pressed = time.Time{}
	if held < tapLimit != !r.hold {
		return Strike
	}
	if r.hold && !ctx.Clock.Shows(r.digit, ctx.Now) && !ctx.Clock.Shows(r.digit, ctx.Now.Add(-displayGrace)) {
		return Strike
	}
	if m.done++; m.done < len(m.rounds) {
		return Progress
	}
	return Solved
}

// Cancel lets go of the button without judging the release.
func (m *buttonModule) Cancel() { m.pressed = time.Time{} }
