package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

const discoRounds, discoFirst = 3, 2 // rounds of 2, 3 then 4 flashes

var discoColors = []string{"red", "blue", "yellow", "white"}

// DiscoPage translates the color that flashes into the one to press. There is
// a table for each number of strikes on the bomb.
type DiscoPage struct {
	Tables []map[string]string `json:"tables"`
}

func newDiscoPage(rng *rand.Rand) DiscoPage {
	var p DiscoPage
	used := [][]string{discoColors} // never the colors as they are, never the same table twice
	for len(p.Tables) < MaxStrikes {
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
	page    DiscoPage
	flashes []string // of the last round; each round shows one more of them
	done    int      // rounds
	entered int      // presses in this round
	// seen and want are the flash and the press of the last answer judged.
	seen, want string
}

func newDisco(page DiscoPage, rng *rand.Rand) *discoModule {
	m := &discoModule{page: page}
	for range discoFirst + discoRounds - 1 {
		m.flashes = append(m.flashes, pick(rng, discoColors))
	}
	return m
}

func (m *discoModule) round() []string {
	return m.flashes[:min(discoFirst+m.done, len(m.flashes))]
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
	m.seen = m.round()[m.entered]
	m.want = m.page.Tables[ctx.Strikes][m.seen]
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
