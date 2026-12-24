package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

const mazeMarks = 2

// MazePlan shows the walls of a maze, which the defuser cannot see. Cells are
// numbered from left to right, then from top to bottom.
type MazePlan struct {
	East  []bool     `json:"east"`  // is there a wall on the right of the cell?
	South []bool     `json:"south"` // is there a wall below the cell?
	Marks []MazeMark `json:"marks"`

	size int
}

// MazeMark is a doodle that both sides see: it tells which plan is the right
// one, and helps players to agree on where they are.
type MazeMark struct {
	Glyph Glyph `json:"glyph"`
	Cell  int   `json:"cell"`
}

type MazePage struct {
	Size  int        `json:"size"`
	Plans []MazePlan `json:"plans"`
}

func newMazePage(rng *rand.Rand, g Grade) MazePage {
	p := MazePage{Size: g.of(6, 6, 7)}
	plans := g.of(2, 3, 5)
	marks := doodles(rng, g, plans*mazeMarks) // a doodle is only on one plan
	if g == maxGrade {
		marks = alikeMarks(rng, plans)
	}
	cells := rng.Perm(p.Size * p.Size)
	for i := range plans {
		plan := newMazePlan(rng, p.Size)
		if g < maxGrade {
			cells = rng.Perm(len(cells))
		}
		for j := range mazeMarks {
			plan.Marks = append(plan.Marks, MazeMark{marks[i*mazeMarks+j], cells[j]})
		}
		p.Plans = append(p.Plans, plan)
	}
	return p
}

// alikeMarks makes different pairs out of four doodles: it takes both of them
// to tell which plan is the right one.
func alikeMarks(rng *rand.Rand, plans int) (out []Glyph) {
	four := doodles(rng, maxGrade, 4)
	var pairs [][]Glyph
	for _, a := range four {
		for _, b := range four {
			if a != b {
				pairs = append(pairs, []Glyph{a, b})
			}
		}
	}
	return slices.Concat(sample(rng, pairs, plans)...)
}

// newMazePlan digs a maze where exactly one path joins any two cells.
func newMazePlan(rng *rand.Rand, size int) MazePlan {
	cells := size * size
	p := MazePlan{size: size, East: slices.Repeat([]bool{true}, cells), South: slices.Repeat([]bool{true}, cells)}
	seen := make([]bool, cells)
	var dig func(cell int)
	dig = func(cell int) {
		seen[cell] = true
		for _, d := range sample(rng, directions, len(directions)) {
			if next, ok := p.step(cell, d); ok && !seen[next] {
				*p.wall(cell, d) = false
				dig(next)
			}
		}
	}
	dig(rng.IntN(cells))
	return p
}

type Direction string

var directions = []Direction{"up", "down", "left", "right"}

// step returns the cell next to another one, unless it is out of the maze.
func (p MazePlan) step(cell int, d Direction) (next int, ok bool) {
	x, y := cell%p.size, cell/p.size
	switch d {
	case "up":
		y--
	case "down":
		y++
	case "left":
		x--
	case "right":
		x++
	default:
		return 0, false
	}
	return y*p.size + x, x >= 0 && y >= 0 && x < p.size && y < p.size
}

// wall returns the wall on one side of a cell, which must not be the border.
func (p MazePlan) wall(cell int, d Direction) *bool {
	switch d {
	case "up":
		return &p.South[cell-p.size]
	case "down":
		return &p.South[cell]
	case "left":
		return &p.East[cell-1]
	default:
		return &p.East[cell]
	}
}

// path returns the only way from a cell to another.
func (p MazePlan) path(from, to int) []Direction {
	var walk func(cell, previous int) ([]Direction, bool)
	walk = func(cell, previous int) ([]Direction, bool) {
		if cell == to {
			return nil, true
		}
		for _, d := range directions {
			next, ok := p.step(cell, d)
			if !ok || next == previous || *p.wall(cell, d) {
				continue
			}
			if rest, found := walk(next, cell); found {
				return append([]Direction{d}, rest...), true
			}
		}
		return nil, false
	}
	way, _ := walk(from, -1)
	return way
}

// mazeBump is a wall that the defuser has run into: it is visible from then on.
type mazeBump struct {
	Cell int       `json:"cell"`
	Side Direction `json:"side"`
}

type mazeModule struct {
	plan       MazePlan
	pawn, exit int
	bumps      []mazeBump
}

func newMaze(page MazePage, g Grade, rng *rand.Rand) *mazeModule {
	m := &mazeModule{plan: pick(rng, page.Plans), bumps: []mazeBump{}}
	for {
		m.pawn, m.exit = rng.IntN(page.Size*page.Size), rng.IntN(page.Size*page.Size)
		if n := len(m.plan.path(m.pawn, m.exit)); n >= g.of(7, 9, 11) && n <= g.of(11, 14, 18) {
			return m
		}
	}
}

func (m *mazeModule) Kind() Kind { return KindMaze }

func (m *mazeModule) View() any {
	return map[string]any{"size": m.plan.size, "pawn": m.pawn, "exit": m.exit, "marks": m.plan.Marks, "bumps": m.bumps}
}

func (m *mazeModule) Answer() any {
	return map[string]any{"move": m.plan.path(m.pawn, m.exit)[0]}
}

func (m *mazeModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Move Direction }
	if json.Unmarshal(action, &a) != nil {
		return Ignored
	}
	next, ok := m.plan.step(m.pawn, a.Move)
	if !ok {
		return Ignored
	}
	if *m.plan.wall(m.pawn, a.Move) {
		bump := mazeBump{m.pawn, a.Move}
		if slices.Contains(m.bumps, bump) {
			return Ignored // this wall is on display: not worth another strike
		}
		m.bumps = append(m.bumps, bump)
		return Strike
	}
	if m.pawn = next; m.pawn == m.exit {
		return Solved
	}
	return Progress
}
