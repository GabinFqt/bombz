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
}

func newManual(rng *rand.Rand) *Manual {
	return &Manual{
		newWiresPage(rng), newButtonPage(rng), newGlyphsPage(rng), newMixupPage(rng), newMazePage(rng),
		newSuspectPage(rng), newDiscoPage(rng), newSafePage(rng), newCocktailPage(rng), newRelayPage(rng),
		newMolesPage(rng), newScalePage(rng), newWeatherPage(rng), newPizzaPage(rng), newPhonePage(rng), newPipesPage(rng), newMorsePage(rng), newTwisterPage(rng),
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
	}
	panic("game: no manual page for " + string(kind))
}

// Half returns one half of a page, 1 or 2, for two experts to share. It returns
// nil for the pages that cannot be cut.
func (m *Manual) Half(kind Kind, half int) any {
	switch kind {
	case KindWires:
		page := WiresPage{}
		for n, rules := range m.Wires {
			if (n >= 5) == (half == 2) {
				page[n] = rules
			}
		}
		return page
	case KindMixup:
		return MixupPage{everyOther(m.Mixup.Entries, half)}
	case KindMaze:
		return MazePage{m.Maze.Size, everyOther(m.Maze.Plans, half)}
	case KindSuspect:
		return SuspectPage{everyOther(m.Suspect.Suspects, half)}
	case KindSafe:
		return SafePage{everyOther(m.Safe.Rows, half), m.Safe.LeftIfEven}
	case KindCocktail:
		page := m.Cocktail
		page.Recipes = everyOther(page.Recipes, half)
		return page
	case KindRelay:
		if half == 1 {
			return RelayPage{Codes: m.Relay.Codes}
		}
		return RelayPage{Patterns: m.Relay.Patterns, Invert: m.Relay.Invert}
	case KindScale:
		return ScalePage{everyOther(m.Scale.Weights, half)}
	case KindWeather:
		return WeatherPage{everyOther(m.Weather.Cities, half)}
	case KindPizza:
		if half == 1 {
			return PizzaPage{Eyes: m.Pizza.Eyes, Mouth: m.Pizza.Mouth}
		}
		return PizzaPage{Top: m.Pizza.Top, Skin: m.Pizza.Skin}
	case KindPhone:
		return PhonePage{everyOther(m.Phone.Callers, half)}
	case KindPipes:
		return PipesPage{Routes: everyOther(m.Pipes.Routes, half)}
	case KindMorse:
		return MorsePage{everyOther(m.Morse.Codes, half), m.Morse.Backwards}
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
