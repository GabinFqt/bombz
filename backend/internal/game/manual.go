package game

import "math/rand/v2"

// Manual holds the rules of one game, as data. Bombs are solved from it and the
// client words it, so that what experts read cannot differ from what is judged.
type Manual struct {
	Wires  WiresPage
	Button ButtonPage
	Glyphs GlyphsPage
	Word   WordPage
}

func newManual(rng *rand.Rand) *Manual {
	return &Manual{newWiresPage(rng), newButtonPage(rng), newGlyphsPage(rng), newWordPage(rng)}
}

// Page returns the page about one kind of module.
func (m *Manual) Page(kind Kind) any {
	switch kind {
	case KindWires:
		return m.Wires
	case KindButton:
		return m.Button
	case KindGlyphs:
		return m.Glyphs
	case KindWord:
		return m.Word
	}
	panic("game: no manual page for " + string(kind))
}
