package game

import (
	"encoding/json"
	"maps"
	"math/rand/v2"
	"slices"
)

type WireColor string

var wireColors = []WireColor{"red", "white", "blue", "yellow", "black"}

// WireTest is a condition on the colors of the wires.
type WireTest string

const (
	WireNone  WireTest = "none"  // no wire of that color
	WireMany  WireTest = "many"  // more than one wire of that color
	WireFirst WireTest = "first" // the first wire has that color
	WireLast  WireTest = "last"  // the last wire has that color
	WireElse  WireTest = "else"  // always true: ends each list of rules
)

var wireTests = []WireTest{WireNone, WireMany, WireFirst, WireLast}

func (t WireTest) matches(color WireColor, wires []WireColor) bool {
	n := 0
	for _, w := range wires {
		if w == color {
			n++
		}
	}
	switch t {
	case WireNone:
		return n == 0
	case WireMany:
		return n > 1
	case WireFirst:
		return wires[0] == color
	case WireLast:
		return wires[len(wires)-1] == color
	}
	return true
}

// WireRule says which wire to cut when its conditions hold.
type WireRule struct {
	Test  WireTest  `json:"test"`
	Color WireColor `json:"color,omitempty"`
	// Also and AlsoColor make a second condition, on harder bombs.
	Also      WireTest  `json:"also,omitempty"`
	AlsoColor WireColor `json:"alsoColor,omitempty"`
	Edge      EdgeTest  `json:"edge,omitempty"`
	// Cut is the position of the wire to cut, counted from 1. Zero stands for
	// the last wire, or for the last wire of that color if CutColor is set.
	Cut      int       `json:"cut"`
	CutColor WireColor `json:"cutColor,omitempty"`
}

func (r WireRule) matches(wires []WireColor, edge Edgework) bool {
	return r.Test.matches(r.Color, wires) && r.Also.matches(r.AlsoColor, wires) && r.Edge.matches(edge)
}

// target returns the index of the wire to cut.
func (r WireRule) target(wires []WireColor) int {
	if r.Cut > 0 {
		return r.Cut - 1
	}
	if r.CutColor != "" {
		for i := len(wires) - 1; i >= 0; i-- {
			if wires[i] == r.CutColor {
				return i
			}
		}
	}
	return len(wires) - 1
}

// WiresPage gives, for each number of wires, rules to read from top to bottom:
// the first one that matches wins, and the last one always matches.
type WiresPage map[int][]WireRule

func newWiresPage(rng *rand.Rand, g Grade) WiresPage {
	page := WiresPage{}
	for n := g.of(3, 4, 6); n <= g.of(6, 7, 8); n++ {
		colors := sample(rng, wireColors, g.of(3, 4, 5))
		order := rng.Perm(len(colors))
		edgeRules := order[:g.of(1, 1, 2)] // these need a look at the edgework
		doubleRules := order[len(order)-g.of(0, 2, 3):]
		var rules []WireRule
		for i, color := range colors {
			r := WireRule{Test: pick(rng, wireTests), Color: color, Cut: rng.IntN(n)}
			if r.Test == WireMany && rng.IntN(2) == 0 {
				r.Cut, r.CutColor = 0, color
			}
			if slices.Contains(edgeRules, i) {
				r.Edge = pick(rng, edgeTests)
			}
			if slices.Contains(doubleRules, i) {
				// Neither the same test nor the same color: both can be true.
				r.Also = pick(rng, slices.DeleteFunc(slices.Clone(wireTests), func(t WireTest) bool { return t == r.Test }))
				r.AlsoColor = pick(rng, slices.DeleteFunc(slices.Clone(wireColors), func(c WireColor) bool { return c == color }))
			}
			rules = append(rules, r)
		}
		// The rule before the last must matter: it never cuts the same wire.
		otherwise := (rules[len(rules)-1].Cut + 1 + rng.IntN(n-1)) % n
		page[n] = append(rules, WireRule{Test: WireElse, Cut: otherwise})
	}
	return page
}

// counts returns the numbers of wires that the page is about, in order.
func (p WiresPage) counts() []int { return slices.Sorted(maps.Keys(p)) }

func (p WiresPage) solve(wires []WireColor, edge Edgework) (rule, wire int) {
	rules := p[len(wires)]
	for i, r := range rules {
		if r.matches(wires, edge) {
			return i, r.target(wires)
		}
	}
	panic("game: wire rules must end with an else rule")
}

type wiresModule struct {
	colors []WireColor
	cut    []bool
	answer int
}

func newWires(page WiresPage, edge Edgework, rng *rand.Rand) *wiresModule {
	n := pick(rng, page.counts())
	wanted := rng.IntN(len(page[n])) // so that every rule gets its chance
	m := &wiresModule{colors: make([]WireColor, n), cut: make([]bool, n)}
	for range 500 { // the wanted rule may be impossible with this edgework
		for i := range m.colors {
			m.colors[i] = pick(rng, wireColors)
		}
		var rule int
		if rule, m.answer = page.solve(m.colors, edge); rule == wanted {
			break
		}
	}
	return m
}

func (m *wiresModule) Kind() Kind { return KindWires }

func (m *wiresModule) View() any {
	return map[string]any{"colors": m.colors, "cut": m.cut}
}

func (m *wiresModule) Answer() any {
	return map[string]any{"wire": m.answer, "color": m.colors[m.answer]}
}

func (m *wiresModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Wire *int }
	if json.Unmarshal(action, &a) != nil || a.Wire == nil || *a.Wire < 0 || *a.Wire >= len(m.cut) || m.cut[*a.Wire] {
		return Ignored
	}
	m.cut[*a.Wire] = true
	if *a.Wire == m.answer {
		return Solved
	}
	return Strike
}
