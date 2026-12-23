package game

import (
	"encoding/json"
	"math/rand/v2"
)

const safeRows, safeTurns, safeNumbers = 6, 3, 12

// SafeRow gives the numbers to dial when a doodle is engraved on the safe.
type SafeRow struct {
	Glyph   Glyph `json:"glyph"`
	Numbers []int `json:"numbers"`
}

// SafePage gives the combinations. The dial turns one way, then the other.
type SafePage struct {
	Rows []SafeRow `json:"rows"`
	// LeftIfEven: start to the left if the serial number is even and to the
	// right if it is odd, or the other way around.
	LeftIfEven bool `json:"leftIfEven"`
}

func newSafePage(rng *rand.Rand) SafePage {
	p := SafePage{LeftIfEven: rng.IntN(2) == 0}
	for _, g := range sample(rng, glyphs, safeRows) {
		row := SafeRow{Glyph: g}
		last := 0 // where the dial starts: each number must need a turn
		for range safeTurns {
			last = (last + 1 + rng.IntN(safeNumbers-1)) % safeNumbers
			row.Numbers = append(row.Numbers, last)
		}
		p.Rows = append(p.Rows, row)
	}
	return p
}

type safeModule struct {
	row  SafeRow
	left bool // is the first turn to the left?
	done int
}

func newSafe(page SafePage, edge Edgework, rng *rand.Rand) *safeModule {
	return &safeModule{row: pick(rng, page.Rows), left: edge.SerialEven() == page.LeftIfEven}
}

func (m *safeModule) turn() (d Direction, number int) {
	if d = "right"; m.left == (m.done%2 == 0) {
		d = "left"
	}
	return d, m.row.Numbers[m.done]
}

func (m *safeModule) Kind() Kind { return KindSafe }

func (m *safeModule) View() any {
	at := 0
	if m.done > 0 {
		at = m.row.Numbers[m.done-1]
	}
	return map[string]any{"glyph": m.row.Glyph, "numbers": safeNumbers, "at": at, "done": m.done, "rounds": safeTurns}
}

func (m *safeModule) Answer() any {
	d, n := m.turn()
	return map[string]any{"turn": d, "number": n}
}

func (m *safeModule) Act(action json.RawMessage, _ Context) Result {
	var a struct {
		Turn   Direction
		Number *int
	}
	if json.Unmarshal(action, &a) != nil || a.Number == nil || *a.Number < 0 || *a.Number >= safeNumbers ||
		(a.Turn != "left" && a.Turn != "right") {
		return Ignored
	}
	if d, n := m.turn(); a.Turn != d || *a.Number != n {
		return Strike
	}
	if m.done++; m.done == safeTurns {
		return Solved
	}
	return Progress
}
