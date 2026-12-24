package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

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
	noted

	numbers int // on the dial
}

func newSafePage(rng *rand.Rand, g Grade) SafePage {
	p := SafePage{LeftIfEven: rng.IntN(2) == 0, numbers: g.of(12, 12, 16)}
	if g == maxGrade {
		p.noted = annotate(rng, Note{Effect: Backwards})
	}
	for _, d := range doodles(rng, g, g.of(6, 8, 10)) {
		p.Rows = append(p.Rows, SafeRow{d, p.combination(rng, g.of(3, 4, 4))})
	}
	return p
}

// combination draws numbers that all need a turn, even backwards: the dial
// starts at 0.
func (p SafePage) combination(rng *rand.Rand, turns int) []int {
	for {
		var out []int
		last := 0
		for range turns {
			last = (last + 1 + rng.IntN(p.numbers-1)) % p.numbers
			out = append(out, last)
		}
		if last != 0 {
			return out
		}
	}
}

type safeModule struct {
	glyph   Glyph
	numbers []int
	left    bool // is the first turn to the left?
	dial    int  // how many numbers it has
	done    int
}

func newSafe(page SafePage, edge Edgework, rng *rand.Rand) *safeModule {
	row := pick(rng, page.Rows)
	m := &safeModule{glyph: row.Glyph, numbers: slices.Clone(row.Numbers), left: edge.SerialEven() == page.LeftIfEven, dial: page.numbers}
	if page.holds(Backwards, edge) {
		slices.Reverse(m.numbers)
	}
	return m
}

func (m *safeModule) turn() (d Direction, number int) {
	if d = "right"; m.left == (m.done%2 == 0) {
		d = "left"
	}
	return d, m.numbers[min(m.done, len(m.numbers)-1)]
}

func (m *safeModule) Kind() Kind { return KindSafe }

func (m *safeModule) View() any {
	at := 0
	if m.done > 0 {
		at = m.numbers[m.done-1]
	}
	return map[string]any{"glyph": m.glyph, "numbers": m.dial, "at": at, "done": m.done, "rounds": len(m.numbers)}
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
	if json.Unmarshal(action, &a) != nil || a.Number == nil || *a.Number < 0 || *a.Number >= m.dial ||
		(a.Turn != "left" && a.Turn != "right") {
		return Ignored
	}
	if d, n := m.turn(); a.Turn != d || *a.Number != n {
		return Strike
	}
	if m.done++; m.done == len(m.numbers) {
		return Solved
	}
	return Progress
}
