package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

const discoRounds = 3 // each one shows one more flash

var discoColors = []string{"red", "blue", "yellow", "white"}

// DiscoPage translates the color that flashes into the one to press. There is
// a table for each number of strikes on the bomb, or for each round.
type DiscoPage struct {
	Tables  []map[string]string `json:"tables"`
	ByRound bool                `json:"byRound"`
	noted
}

func newDiscoPage(rng *rand.Rand, g Grade, maxStrikes int) DiscoPage {
	p, tables := DiscoPage{}, maxStrikes
	if g == maxGrade {
		p.ByRound, tables = true, discoRounds
		p.noted = annotate(rng, Note{Effect: Backwards})
	}
	used := [][]string{discoColors} // never the colors as they are, never the same table twice
	for len(p.Tables) < tables {
		colors := sample(rng, discoColors, len(discoColors))
		if slices.ContainsFunc(used, func(u []string) bool { return slices.Equal(u, colors) }) {
			continue
		}
		used = append(used, colors)
		table := map[string]string{}
		for i, c := range discoColors {
			table[c] = colors[i]
		}
		p.Tables = append(p.Tables, table)
	}
	return p
}

type discoModule struct {
	page      DiscoPage
	backwards bool
	flashes   []string // of the last round; each round shows one more of them
	done      int      // rounds
	entered   int      // presses in this round
	// seen and want are the flash and the press of the last answer judged.
	seen, want string
}

func newDisco(page DiscoPage, edge Edgework, g Grade, rng *rand.Rand) *discoModule {
	m := &discoModule{page: page, backwards: page.holds(Backwards, edge)}
	for range g.of(2, 3, 4) + discoRounds - 1 {
		m.flashes = append(m.flashes, pick(rng, discoColors))
	}
	return m
}

func (m *discoModule) round() []string {
	return m.flashes[:min(len(m.flashes)-discoRounds+1+m.done, len(m.flashes))]
}

func (m *discoModule) Kind() Kind { return KindDisco }

func (m *discoModule) View() any {
	return map[string]any{"flashes": m.round(), "entered": m.entered, "done": m.done, "rounds": discoRounds}
}

func (m *discoModule) Answer() any { return map[string]any{"flash": m.seen, "press": m.want} }

func (m *discoModule) Act(action json.RawMessage, ctx Context) Result {
	var a struct {
		Color   string
		Restart bool
	}
	if json.Unmarshal(action, &a) != nil {
		return Ignored
	}
	if a.Restart && m.entered > 0 { // to see the flashes again
		m.entered = 0
		return Progress
	}
	if !slices.Contains(discoColors, a.Color) {
		return Ignored
	}
	at, table := m.entered, ctx.Strikes
	if m.backwards {
		at = len(m.round()) - 1 - m.entered
	}
	if m.page.ByRound {
		table = m.done
	}
	m.seen = m.round()[at]
	m.want = m.page.Tables[table][m.seen]
	if a.Color != m.want {
		m.entered = 0
		return Strike
	}
	if m.entered++; m.entered < len(m.round()) {
		return Progress
	}
	if m.done++; m.done == discoRounds {
		return Solved
	}
	m.entered = 0
	return Progress
}
