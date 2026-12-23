package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

// Glyph names a doodle. The web client draws them.
type Glyph string

var glyphs = []Glyph{"cyclops", "spiral", "cactus", "fish", "tongue", "fork", "ghost", "umbrella", "snail", "crown", "mustache", "ufo"}

const glyphColumns, glyphsPerColumn, glyphKeys = 3, 6, 4

// GlyphsPage lists columns of doodles. Exactly one column contains the four
// keys, to be pressed in the order in which they appear in it.
type GlyphsPage struct {
	Columns [][]Glyph `json:"columns"`
	// DownIfEven: read downwards if the serial number is even and upwards if
	// it is odd, or the other way around.
	DownIfEven bool `json:"downIfEven"`
}

func newGlyphsPage(rng *rand.Rand) GlyphsPage {
	p := GlyphsPage{DownIfEven: rng.IntN(2) == 0}
	for len(p.Columns) < glyphColumns {
		col := sample(rng, glyphs, glyphsPerColumn)
		if !slices.ContainsFunc(p.Columns, func(c []Glyph) bool { return shared(c, col) >= glyphKeys }) {
			p.Columns = append(p.Columns, col)
		}
	}
	return p
}

func shared(a, b []Glyph) (n int) {
	for _, g := range a {
		if slices.Contains(b, g) {
			n++
		}
	}
	return n
}

type glyphsModule struct {
	keys  []Glyph
	order []int // indices in keys, in the order in which to press them
	done  int
}

func newGlyphs(page GlyphsPage, edge Edgework, rng *rand.Rand) *glyphsModule {
	col := pick(rng, page.Columns)
	m := &glyphsModule{keys: sample(rng, col, glyphKeys)}
	for _, g := range col {
		if i := slices.Index(m.keys, g); i >= 0 {
			m.order = append(m.order, i)
		}
	}
	if edge.SerialEven() != page.DownIfEven {
		slices.Reverse(m.order)
	}
	return m
}

func (m *glyphsModule) Kind() Kind { return KindGlyphs }

func (m *glyphsModule) View() any {
	pressed := make([]bool, len(m.keys))
	for _, i := range m.order[:m.done] {
		pressed[i] = true
	}
	return map[string]any{"keys": m.keys, "pressed": pressed}
}

func (m *glyphsModule) Answer() any {
	order := make([]Glyph, len(m.order))
	for i, k := range m.order {
		order[i] = m.keys[k]
	}
	return map[string]any{"order": order}
}

func (m *glyphsModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Key *int }
	if json.Unmarshal(action, &a) != nil || a.Key == nil || *a.Key < 0 || *a.Key >= len(m.keys) ||
		slices.Contains(m.order[:m.done], *a.Key) {
		return Ignored
	}
	if m.order[m.done] != *a.Key {
		return Strike
	}
	if m.done++; m.done == len(m.order) {
		return Solved
	}
	return Progress
}
