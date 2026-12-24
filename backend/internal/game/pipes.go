package game

import (
	"cmp"
	"encoding/json"
	"math/rand/v2"
	"slices"
)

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

func newPipesPage(rng *rand.Rand, g Grade) PipesPage {
	p := PipesPage{outlets: doodles(rng, g, g.of(4, 5, 5))}
	// Two colors never lead to the same outlet with the same bomb.
	even, shift := sample(rng, p.outlets, len(p.outlets)), 1+rng.IntN(len(p.outlets)-1)
	for i, c := range discoColors {
		p.Routes = append(p.Routes, PipeRoute{c, even[i], even[(i+shift)%len(even)]})
	}
	return p
}

// valve is where the water comes in, on the left.
type valve struct {
	Color string `json:"color"`
	Row   int    `json:"row"`

	outlet Glyph
}

type pipesModule struct {
	size    int
	valves  []valve
	outlets []Glyph  // by row, on the right
	tiles   []string // by row, then by column
	turns   []int
}

func newPipes(page PipesPage, edge Edgework, g Grade, rng *rand.Rand) *pipesModule {
	m := &pipesModule{size: len(page.outlets)}
	m.outlets = sample(rng, page.outlets, m.size)
	rows := rng.Perm(m.size)
	for _, route := range sample(rng, page.Routes, g.of(1, 1, 2)) {
		outlet := route.Odd
		if edge.SerialEven() {
			outlet = route.Even
		}
		m.valves = append(m.valves, valve{Color: route.Color, outlet: outlet})
	}
	// Pipes cannot cross: the valves are in the same order as their outlets.
	slices.SortFunc(m.valves, func(a, b valve) int {
		return cmp.Compare(slices.Index(m.outlets, a.outlet), slices.Index(m.outlets, b.outlet))
	})
	slices.Sort(rows[:len(m.valves)])
	for i := range m.valves {
		m.valves[i].Row = rows[i]
	}
	for {
		m.tiles, m.turns = nil, nil
		for range m.size * m.size {
			shape := "bend"
			if rng.IntN(5) < 2 {
				shape = "straight"
			}
			m.tiles, m.turns = append(m.tiles, shape), append(m.turns, rng.IntN(4))
		}
		if m.lay(rng) && !m.telling() {
			if _, leaks := m.flow(m.turns); leaks {
				return m
			}
		}
	}
}

// lay changes tiles so that all valves can reach their outlets together. It
// walks at random, and fails if it gets stuck.
func (m *pipesModule) lay(rng *rand.Rand) bool {
	used := make([]bool, len(m.tiles))
	for _, v := range m.valves {
		used[v.Row*m.size] = true
	}
	for _, v := range m.valves {
		for cell, from := v.Row*m.size, west; cell >= 0; {
			ways := slices.DeleteFunc([]int{north, east, south, west}, func(side int) bool {
				next, outlet := m.neighbor(cell, side)
				return next < 0 && (outlet < 0 || m.outlets[outlet] != v.outlet) || next >= 0 && used[next]
			})
			if len(ways) == 0 {
				return false
			}
			exit := pick(rng, ways)
			if m.tiles[cell] = "bend"; exit == opposite(from) {
				m.tiles[cell] = "straight"
			}
			if cell, _ = m.neighbor(cell, exit); cell >= 0 {
				used[cell] = true
			}
			from = opposite(exit)
		}
	}
	return true
}

// telling is whether so few outlets are possible that the grid would give the
// answer. With two valves, half of them are enough to hesitate.
func (m *pipesModule) telling() bool {
	enough := m.size
	if len(m.valves) > 1 {
		enough = (m.size + 1) / 2
	}
	return slices.ContainsFunc(m.valves, func(v valve) bool {
		reached := map[int]bool{}
		return !m.explore(v.Row*m.size, west, map[int]bool{}, func(outlet int) bool {
			reached[outlet] = true
			return len(reached) == enough
		})
	})
}

func opposite(side int) int { return (side<<2 | side>>2) & 15 }

// neighbor returns the cell on one side. Out on the right, it gives an outlet.
func (m *pipesModule) neighbor(cell, side int) (next, outlet int) {
	row, col := cell/m.size, cell%m.size
	switch side {
	case north:
		row--
	case south:
		row++
	case west:
		col--
	case east:
		if col++; col == m.size {
			return -1, row
		}
	}
	if row < 0 || col < 0 || row == m.size {
		return -1, -1
	}
	return row*m.size + col, -1
}

// explore tries all ways of turning the tiles, and calls found with each outlet
// that it reaches until it returns true. Seen are the tiles already in use.
func (m *pipesModule) explore(cell, from int, seen map[int]bool, found func(outlet int) bool) bool {
	if seen[cell] {
		return false
	}
	seen[cell] = true
	defer delete(seen, cell)
	exits := []int{opposite(from)}
	if m.tiles[cell] == "bend" {
		exits = []int{(from<<1 | from>>3) & 15, (from>>1 | from<<3) & 15}
	}
	for _, exit := range exits {
		next, outlet := m.neighbor(cell, exit)
		if outlet >= 0 && found(outlet) || next >= 0 && m.explore(next, opposite(exit), seen, found) {
			return true
		}
	}
	return false
}

// flow follows the water from each valve and returns the outlets that it
// reaches, unless there is a leak.
func (m *pipesModule) flow(turns []int) (outlets []int, leaks bool) {
	for _, v := range m.valves {
		cell, from := v.Row*m.size, west
		for cell >= 0 {
			shape, turn := pipeShapes[m.tiles[cell]], turns[cell]
			open := (shape<<turn | shape>>(4-turn)) & 15
			if open&from == 0 {
				return nil, true
			}
			exit, outlet := open&^from, 0
			if cell, outlet = m.neighbor(cell, exit); outlet >= 0 {
				outlets = append(outlets, outlet)
			} else if cell < 0 {
				return nil, true
			}
			from = opposite(exit)
		}
	}
	return outlets, false
}

func (m *pipesModule) Kind() Kind { return KindPipes }

func (m *pipesModule) View() any {
	return map[string]any{"valves": m.valves, "outlets": m.outlets, "tiles": m.tiles, "turns": m.turns}
}

func (m *pipesModule) Answer() any {
	routes := map[string]Glyph{}
	for _, v := range m.valves {
		routes[v.Color] = v.outlet
	}
	return map[string]any{"routes": routes}
}

func (m *pipesModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Turns []int }
	if json.Unmarshal(action, &a) != nil || len(a.Turns) != len(m.tiles) ||
		slices.ContainsFunc(a.Turns, func(t int) bool { return t < 0 || t > 3 }) {
		return Ignored
	}
	outlets, leaks := m.flow(a.Turns)
	if leaks {
		return Ignored // the client does not open the valve on a leak
	}
	for i, v := range m.valves {
		if m.outlets[outlets[i]] != v.outlet {
			return Strike
		}
	}
	return Solved
}
