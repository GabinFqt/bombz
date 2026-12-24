package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

var (
	bottles = []string{"grenadine", "pineapple", "mint", "coconut"}
	// cocktailNames are easy to mix up on purpose.
	cocktailNames = []string{"MÈCHE COURTE", "MÈCHE LONGUE", "MÈCHE ROUSSE", "SANG NEUF", "CENT NEUF", "SANS ŒUF",
		"GROS BOUM", "GRAND BOUM", "BOUM BOUM", "TATA ROSE", "TATA ROSSE", "TAS D'OS"}
)

// Pour is a bottle to pour until the glass is filled up to a level.
type Pour struct {
	Bottle string `json:"bottle"`
	Level  int    `json:"level"`
}

type Recipe struct {
	Name  string `json:"name"`
	Pours []Pour `json:"pours"`
}

// CocktailPage lists recipes. Its notes replace bottles by others.
type CocktailPage struct {
	Recipes []Recipe `json:"recipes"`
	noted

	levels int // of the glass
}

func newCocktailPage(rng *rand.Rand, g Grade) CocktailPage {
	p := CocktailPage{noted: annotate(rng, swaps(rng, bottles, g.of(1, 1, 2))...), levels: g.of(10, 10, 12)}
	for _, name := range sample(rng, cocktailNames, g.of(6, 8, 10)) {
		r, level := Recipe{Name: name}, 0
		for _, b := range sample(rng, bottles, g.of(3, 3, 4)) {
			level += g.of(2, 2, 1) + rng.IntN(g.of(2, 2, 3))
			r.Pours = append(r.Pours, Pour{b, level})
		}
		p.Recipes = append(p.Recipes, r)
	}
	return p
}

type cocktailModule struct {
	name   string
	pours  []Pour
	levels int
	flow   int // time to fill one level, in milliseconds
	done   int
}

func newCocktail(page CocktailPage, edge Edgework, g Grade, rng *rand.Rand) *cocktailModule {
	r := pick(rng, page.Recipes)
	m := &cocktailModule{name: r.Name, pours: slices.Clone(r.Pours), levels: page.levels, flow: g.of(650, 550, 450)}
	for i := range m.pours {
		m.pours[i].Bottle = page.swapped(m.pours[i].Bottle, edge)
	}
	return m
}

func (m *cocktailModule) Kind() Kind { return KindCocktail }

func (m *cocktailModule) View() any {
	return map[string]any{"name": m.name, "levels": m.levels, "flow": m.flow, "poured": m.pours[:m.done], "rounds": len(m.pours)}
}

func (m *cocktailModule) Answer() any { return m.pours[min(m.done, len(m.pours)-1)] }

// Act judges a pour when it ends. The client measures the level, since it is
// what the defuser sees that counts, not when the network delivers it.
func (m *cocktailModule) Act(action json.RawMessage, _ Context) Result {
	var a Pour
	if json.Unmarshal(action, &a) != nil || !slices.Contains(bottles, a.Bottle) || a.Level < 1 || a.Level > m.levels {
		return Ignored
	}
	if a != m.pours[m.done] {
		return Strike
	}
	if m.done++; m.done == len(m.pours) {
		return Solved
	}
	return Progress
}
