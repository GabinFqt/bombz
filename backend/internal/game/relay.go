package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

const relayRounds, relayLevers, relayRows = 2, 4, 6

// codeNames are hard to tell apart over a noisy table.
var codeNames = []string{"CANARD", "CAFARD", "CAVIAR", "CANICHE", "CORNICHE", "CORNICHON", "CASTOR", "CARTON", "CHATON", "CHAPON"}

// RelayCode and RelayPattern are the two legs of the relay: from a doodle to a
// code name, then from the code name to the levers.
type RelayCode struct {
	Glyph Glyph  `json:"glyph"`
	Name  string `json:"name"`
}

type RelayPattern struct {
	Name string `json:"name"`
	Up   []bool `json:"up"`
}

// RelayPage is made to be cut in two: neither half is of any use alone.
type RelayPage struct {
	Codes    []RelayCode    `json:"codes,omitempty"`
	Patterns []RelayPattern `json:"patterns,omitempty"`
	// Invert: every lever goes the other way if this holds.
	Invert EdgeTest `json:"invert,omitempty"`
}

func newRelayPage(rng *rand.Rand) RelayPage {
	p := RelayPage{Invert: pick(rng, edgeTests)}
	names := sample(rng, codeNames, relayRows)
	for i, g := range sample(rng, glyphs, relayRows) {
		p.Codes = append(p.Codes, RelayCode{g, names[i]})
	}
	patterns := rng.Perm(1 << relayLevers)
	for i, name := range sample(rng, names, relayRows) {
		up := make([]bool, relayLevers)
		for bit := range up {
			up[bit] = patterns[i]>>bit&1 == 1
		}
		p.Patterns = append(p.Patterns, RelayPattern{name, up})
	}
	return p
}

type relayModule struct {
	glyphs  []Glyph
	answers [][]bool
	done    int
}

func newRelay(page RelayPage, edge Edgework, rng *rand.Rand) *relayModule {
	m := &relayModule{}
	for _, c := range sample(rng, page.Codes, relayRounds) {
		i := slices.IndexFunc(page.Patterns, func(p RelayPattern) bool { return p.Name == c.Name })
		up := slices.Clone(page.Patterns[i].Up)
		for j := range up {
			up[j] = up[j] != page.Invert.matches(edge)
		}
		m.glyphs, m.answers = append(m.glyphs, c.Glyph), append(m.answers, up)
	}
	return m
}

func (m *relayModule) round() int { return min(m.done, relayRounds-1) }

func (m *relayModule) Kind() Kind { return KindRelay }

func (m *relayModule) View() any {
	return map[string]any{"glyph": m.glyphs[m.round()], "levers": relayLevers, "done": m.done, "rounds": relayRounds}
}

func (m *relayModule) Answer() any { return map[string]any{"up": m.answers[m.round()]} }

func (m *relayModule) Act(action json.RawMessage, _ Context) Result {
	var a struct {
		Round *int
		Up    []bool
	}
	if json.Unmarshal(action, &a) != nil || a.Round == nil || *a.Round != m.done || len(a.Up) != relayLevers {
		return Ignored
	}
	if !slices.Equal(a.Up, m.answers[m.done]) {
		return Strike
	}
	if m.done++; m.done == relayRounds {
		return Solved
	}
	return Progress
}
