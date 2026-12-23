package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

const mazeSize, mazePlans, mazeMarks, mazeMinPath, mazeMaxPath = 6, 2, 2, 7, 11

// MazePlan shows the walls of a maze, which the defuser cannot see. Cells are
// numbered from left to right, then from top to bottom.
type MazePlan struct {
	East  []bool     `json:"east"`  // is there a wall on the right of the cell?
	South []bool     `json:"south"` // is there a wall below the cell?
	Marks []MazeMark `json:"marks"`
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

func newMazePage(rng *rand.Rand) MazePage {
	p := MazePage{Size: mazeSize}
	marks := sample(rng, glyphs, mazePlans*mazeMarks) // a doodle is only on one plan
	for i := range mazePlans {
		plan := newMazePlan(rng)
		cells := rng.Perm(mazeSize * mazeSize)
		for j := range mazeMarks {
			plan.Marks = append(plan.Marks, MazeMark{marks[i*mazeMarks+j], cells[j]})
		}
		p.Plans = append(p.Plans, plan)
	}
	return p
}

// newMazePlan digs a maze where exactly one path joins any two cells.
func newMazePlan(rng *rand.Rand) MazePlan {
	const cells = mazeSize * mazeSize
	p := MazePlan{East: slices.Repeat([]bool{true}, cells), South: slices.Repeat([]bool{true}, cells)}
	seen := make([]bool, cells)
	var dig func(cell int)
	dig = func(cell int) {
		seen[cell] = true
		for _, d := range sample(rng, directions, len(directions)) {
			if next, ok := step(cell, d); ok && !seen[next] {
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
func step(cell int, d Direction) (next int, ok bool) {
	x, y := cell%mazeSize, cell/mazeSize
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
	return y*mazeSize + x, x >= 0 && y >= 0 && x < mazeSize && y < mazeSize
}

// wall returns the wall on one side of a cell, which must not be the border.
func (p MazePlan) wall(cell int, d Direction) *bool {
	switch d {
	case "up":
		return &p.South[cell-mazeSize]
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
			next, ok := step(cell, d)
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

func newMaze(page MazePage, rng *rand.Rand) *mazeModule {
	m := &mazeModule{plan: pick(rng, page.Plans), bumps: []mazeBump{}}
	for {
		m.pawn, m.exit = rng.IntN(mazeSize*mazeSize), rng.IntN(mazeSize*mazeSize)
		if n := len(m.plan.path(m.pawn, m.exit)); n >= mazeMinPath && n <= mazeMaxPath {
			return m
		}
	}
}

func (m *mazeModule) Kind() Kind { return KindMaze }

func (m *mazeModule) View() any {
	return map[string]any{"size": mazeSize, "pawn": m.pawn, "exit": m.exit, "marks": m.plan.Marks, "bumps": m.bumps}
}

func (m *mazeModule) Answer() any {
	return map[string]any{"move": m.plan.path(m.pawn, m.exit)[0]}
}

func (m *mazeModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Move Direction }
	if json.Unmarshal(action, &a) != nil {
		return Ignored
	}
	next, ok := step(m.pawn, a.Move)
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
