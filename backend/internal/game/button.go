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
	Release map[ButtonColor]int `json:"release"`
}

func newButtonPage(rng *rand.Rand) ButtonPage {
	labels, colors := sample(rng, buttonLabels, 2), sample(rng, buttonColors, 2)
	hold := rng.IntN(2) == 0
	rules := []ButtonRule{
		{Label: labels[0], Edge: pick(rng, edgeTests), Hold: hold},
		{Color: colors[0], Hold: !hold},
		{Label: labels[1], Hold: rng.IntN(2) == 0},
		{Color: colors[1], Edge: pick(rng, edgeTests), Hold: hold},
	}
	last := rules[len(rules)-1]
	p := ButtonPage{Rules: append(rules, ButtonRule{Hold: !last.Hold}), Release: map[ButtonColor]int{}}
	digits := sample(rng, []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, len(buttonColors))
	for i, c := range buttonColors {
		p.Release[c] = digits[i]
	}
	return p
}

func (p ButtonPage) solve(label ButtonLabel, color ButtonColor, edge Edgework) (rule int, hold bool) {
	for i, r := range p.Rules {
		if r.matches(label, color, edge) {
			return i, r.Hold
		}
	}
	panic("game: button rules must end with a catch-all rule")
}

type buttonModule struct {
	label   ButtonLabel
	color   ButtonColor
	strip   ButtonColor
	hold    bool
	digit   int
	pressed time.Time // zero when the button is up
}

func newButton(page ButtonPage, edge Edgework, rng *rand.Rand) *buttonModule {
	wanted := rng.IntN(len(page.Rules))
	m := &buttonModule{strip: pick(rng, buttonColors)}
	for range 200 {
		m.label, m.color = pick(rng, buttonLabels), pick(rng, buttonColors)
		var rule int
		if rule, m.hold = page.solve(m.label, m.color, edge); rule == wanted {
			break
		}
	}
	m.digit = page.Release[m.strip]
	return m
}

func (m *buttonModule) Kind() Kind { return KindButton }

func (m *buttonModule) View() any {
	v := map[string]any{"label": m.label, "color": m.color, "pressed": !m.pressed.IsZero()}
	if !m.pressed.IsZero() {
		v["strip"] = m.strip
	}
	return v
}

func (m *buttonModule) Answer() any {
	if !m.hold {
		return map[string]any{"hold": false}
	}
	return map[string]any{"hold": true, "digit": m.digit, "strip": m.strip}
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
	held := ctx.Now.Sub(m.pressed)
	m.pressed = time.Time{}
	if held < tapLimit != !m.hold {
		return Strike
	}
	if m.hold && !ctx.Clock.Shows(m.digit, ctx.Now) && !ctx.Clock.Shows(m.digit, ctx.Now.Add(-displayGrace)) {
		return Strike
	}
	return Solved
}

// Cancel lets go of the button without judging the release.
func (m *buttonModule) Cancel() { m.pressed = time.Time{} }
