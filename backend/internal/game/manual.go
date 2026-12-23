package game

import "math/rand/v2"

// Manual holds the rules of one game, as data. Bombs are solved from it and the
// client words it, so that what experts read cannot differ from what is judged.
type Manual struct {
	Wires    WiresPage
	Button   ButtonPage
	Glyphs   GlyphsPage
	Mixup    MixupPage
	Maze     MazePage
	Suspect  SuspectPage
	Disco    DiscoPage
	Safe     SafePage
	Cocktail CocktailPage
}

func newManual(rng *rand.Rand) *Manual {
	return &Manual{
		newWiresPage(rng), newButtonPage(rng), newGlyphsPage(rng), newMixupPage(rng), newMazePage(rng),
		newSuspectPage(rng), newDiscoPage(rng), newSafePage(rng), newCocktailPage(rng),
	}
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
	case KindMixup:
		return m.Mixup
	case KindMaze:
		return m.Maze
	case KindSuspect:
		return m.Suspect
	case KindDisco:
		return m.Disco
	case KindSafe:
		return m.Safe
	case KindCocktail:
		return m.Cocktail
	}
	panic("game: no manual page for " + string(kind))
}
