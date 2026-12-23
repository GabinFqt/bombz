package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

const pipesSize = 4

// Sides of a tile, as bits. A quarter turn clockwise shifts them by one.
const north, east, south, west = 1, 2, 4, 8

var pipeShapes = map[string]int{"straight": north | south, "bend": north | east}

// PipeRoute tells where the water must go, by the color of the valve.
type PipeRoute struct {
	Color string `json:"color"`
	Even  Glyph  `json:"even"` // outlet if the serial number is even
	Odd   Glyph  `json:"odd"`
}

type PipesPage struct {
	Routes []PipeRoute `json:"routes"`

	outlets []Glyph
}

func newPipesPage(rng *rand.Rand) PipesPage {
	p := PipesPage{outlets: sample(rng, glyphs, pipesSize)}
	for _, c := range discoColors {
		two := sample(rng, p.outlets, 2)
		p.Routes = append(p.Routes, PipeRoute{c, two[0], two[1]})
	}
	return p
}

type pipesModule struct {
	valve   string
	inlet   int      // row on the left
	outlets []Glyph  // by row, on the right
	tiles   []string // by row, then by column
	turns   []int
	answer  Glyph
}

func newPipes(page PipesPage, edge Edgework, rng *rand.Rand) *pipesModule {
	route := pick(rng, page.Routes)
	m := &pipesModule{valve: route.Color, inlet: rng.IntN(pipesSize), outlets: sample(rng, page.outlets, pipesSize), answer: route.Odd}
	if edge.SerialEven() {
		m.answer = route.Even
	}
	for {
		m.tiles, m.turns = nil, nil
		for range pipesSize * pipesSize {
			shape := "bend"
			if rng.IntN(5) < 2 {
				shape = "straight"
			}
			m.tiles, m.turns = append(m.tiles, shape), append(m.turns, rng.IntN(4))
		}
		// Every outlet must be possible, or else the grid would give the answer.
		reached := map[int]bool{}
		m.explore(m.inlet*pipesSize, west, map[int]bool{}, reached)
		if _, leaks := m.flow(m.turns); len(reached) == pipesSize && !leaks {
			return m
		}
	}
}

func opposite(side int) int { return (side<<2 | side>>2) & 15 }

// neighbor returns the cell on one side. Out on the right, it gives an outlet.
func neighbor(cell, side int) (next, outlet int) {
	row, col := cell/pipesSize, cell%pipesSize
	switch side {
	case north:
		row--
	case south:
		row++
	case west:
		col--
	case east:
		if col++; col == pipesSize {
			return -1, row
		}
	}
	if row < 0 || col < 0 || row == pipesSize {
		return -1, -1
	}
	return row*pipesSize + col, -1
}

// explore collects the outlets that some way of turning the tiles can reach.
func (m *pipesModule) explore(cell, from int, seen, reached map[int]bool) {
	seen[cell] = true
	defer delete(seen, cell)
	exits := []int{opposite(from)}
	if m.tiles[cell] == "bend" {
		exits = []int{(from<<1 | from>>3) & 15, (from>>1 | from<<3) & 15}
	}
	for _, exit := range exits {
		next, outlet := neighbor(cell, exit)
		if outlet >= 0 {
			reached[outlet] = true
		} else if next >= 0 && !seen[next] {
			m.explore(next, opposite(exit), seen, reached)
		}
	}
}

// flow follows the water and returns the outlet that it reaches, if any.
func (m *pipesModule) flow(turns []int) (outlet int, ok bool) {
	cell, from := m.inlet*pipesSize, west
	for {
		shape, turn := pipeShapes[m.tiles[cell]], turns[cell]
		open := (shape<<turn | shape>>(4-turn)) & 15
		if open&from == 0 {
			return 0, false
		}
		exit := open &^ from
		if cell, outlet = neighbor(cell, exit); outlet >= 0 {
			return outlet, true
		} else if cell < 0 {
			return 0, false
		}
		from = opposite(exit)
	}
}

func (m *pipesModule) Kind() Kind { return KindPipes }

func (m *pipesModule) View() any {
	return map[string]any{"valve": m.valve, "inlet": m.inlet, "outlets": m.outlets, "tiles": m.tiles, "turns": m.turns}
}

func (m *pipesModule) Answer() any { return map[string]any{"outlet": m.answer} }

func (m *pipesModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Turns []int }
	if json.Unmarshal(action, &a) != nil || len(a.Turns) != len(m.tiles) ||
		slices.ContainsFunc(a.Turns, func(t int) bool { return t < 0 || t > 3 }) {
		return Ignored
	}
	outlet, ok := m.flow(a.Turns)
	if !ok {
		return Ignored // the client does not open the valve on a leak
	}
	if m.outlets[outlet] != m.answer {
		return Strike
	}
	return Solved
}
