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
	Relay    RelayPage
	Moles    MolesPage
	Scale    ScalePage
	Weather  WeatherPage
	Pizza    PizzaPage
	Phone    PhonePage
	Pipes    PipesPage
	Morse    MorsePage
	Twister  TwisterPage
	Baby     BabyPage
}

func newManual(rng *rand.Rand, g Grade, maxStrikes int) *Manual {
	return &Manual{
		Wires:    newWiresPage(rng, g),
		Button:   newButtonPage(rng, g),
		Glyphs:   newGlyphsPage(rng, g),
		Mixup:    newMixupPage(rng, g),
		Maze:     newMazePage(rng, g),
		Suspect:  newSuspectPage(rng, g),
		Disco:    newDiscoPage(rng, g, maxStrikes),
		Safe:     newSafePage(rng, g),
		Cocktail: newCocktailPage(rng, g),
		Relay:    newRelayPage(rng, g),
		Moles:    newMolesPage(rng, g),
		Scale:    newScalePage(rng, g),
		Weather:  newWeatherPage(rng, g),
		Pizza:    newPizzaPage(rng, g),
		Phone:    newPhonePage(rng, g),
		Pipes:    newPipesPage(rng, g),
		Morse:    newMorsePage(rng, g),
		Twister:  newTwisterPage(rng, g),
		Baby:     newBabyPage(rng),
	}
}

// Page returns the page about one kind of module, or nil if there is none.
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
	case KindRelay:
		return m.Relay
	case KindMoles:
		return m.Moles
	case KindScale:
		return m.Scale
	case KindWeather:
		return m.Weather
	case KindPizza:
		return m.Pizza
	case KindPhone:
		return m.Phone
	case KindPipes:
		return m.Pipes
	case KindMorse:
		return m.Morse
	case KindTwister:
		return m.Twister
	case KindBaby:
		return m.Baby
	case KindCooker: // needs no explanation
		return nil
	}
	panic("game: no manual page for " + string(kind))
}

// Notes returns the exceptions to the rules of a page.
func (m *Manual) Notes(kind Kind) []Note {
	if page, ok := m.Page(kind).(interface{ notes() []Note }); ok {
		return page.notes()
	}
	return nil
}

// Half returns one half of a page, 1 or 2, for two experts to share. It returns
// nil for the pages that cannot be cut. The notes are apart: they go with both.
func (m *Manual) Half(kind Kind, half int) any {
	switch kind {
	case KindWires:
		page := WiresPage{}
		for _, n := range everyOther(m.Wires.counts(), half) {
			page[n] = m.Wires[n]
		}
		return page
	case KindMixup:
		return MixupPage{everyOther(m.Mixup.Entries, half)}
	case KindMaze:
		return MazePage{m.Maze.Size, everyOther(m.Maze.Plans, half)}
	case KindSuspect:
		return SuspectPage{everyOther(m.Suspect.Suspects, half)}
	case KindSafe:
		return SafePage{Rows: everyOther(m.Safe.Rows, half), LeftIfEven: m.Safe.LeftIfEven}
	case KindCocktail:
		page := m.Cocktail
		page.Recipes = everyOther(page.Recipes, half)
		return page
	case KindRelay:
		if half == 1 {
			return RelayPage{Codes: m.Relay.Codes}
		}
		return RelayPage{Patterns: m.Relay.Patterns}
	case KindScale:
		return ScalePage{Weights: everyOther(m.Scale.Weights, half)}
	case KindWeather:
		return WeatherPage{Cities: everyOther(m.Weather.Cities, half)}
	case KindPizza:
		return PizzaPage{Tables: everyOther(m.Pizza.Tables, half)}
	case KindPhone:
		return PhonePage{Callers: everyOther(m.Phone.Callers, half)}
	case KindPipes:
		return PipesPage{Routes: everyOther(m.Pipes.Routes, half)}
	case KindMorse:
		return MorsePage{Codes: everyOther(m.Morse.Codes, half)}
	case KindTwister:
		return TwisterPage{everyOther(m.Twister.Phrases, half)}
	}
	return nil
}

// everyOther deals xs in two, so that look-alikes end up on both sides.
func everyOther[T any](xs []T, half int) (out []T) {
	for i := half - 1; i < len(xs); i += 2 {
		out = append(out, xs[i])
	}
	return out
}
