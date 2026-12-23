package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

const cocktailRecipes, cocktailPours, glassLevels = 6, 3, 10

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

// CocktailPage lists recipes. If Edge holds, a bottle is replaced by another.
type CocktailPage struct {
	Recipes []Recipe `json:"recipes"`
	Edge    EdgeTest `json:"edge"`
	Missing string   `json:"missing"`
	Instead string   `json:"instead"`
}

func newCocktailPage(rng *rand.Rand) CocktailPage {
	swap := sample(rng, bottles, 2)
	p := CocktailPage{Edge: pick(rng, edgeTests), Missing: swap[0], Instead: swap[1]}
	for _, name := range sample(rng, cocktailNames, cocktailRecipes) {
		r, level := Recipe{Name: name}, 0
		for _, b := range sample(rng, bottles, cocktailPours) {
			level += 2 + rng.IntN(2)
			r.Pours = append(r.Pours, Pour{b, level})
		}
		p.Recipes = append(p.Recipes, r)
	}
	return p
}

type cocktailModule struct {
	name  string
	pours []Pour
	done  int
}

func newCocktail(page CocktailPage, edge Edgework, rng *rand.Rand) *cocktailModule {
	r := pick(rng, page.Recipes)
	m := &cocktailModule{name: r.Name, pours: slices.Clone(r.Pours)}
	for i := range m.pours {
		if m.pours[i].Bottle == page.Missing && page.Edge.matches(edge) {
			m.pours[i].Bottle = page.Instead
		}
	}
	return m
}

func (m *cocktailModule) Kind() Kind { return KindCocktail }

func (m *cocktailModule) View() any {
	return map[string]any{"name": m.name, "levels": glassLevels, "poured": m.pours[:m.done], "rounds": len(m.pours)}
}

func (m *cocktailModule) Answer() any { return m.pours[min(m.done, len(m.pours)-1)] }

// Act judges a pour when it ends. The client measures the level, since it is
// what the defuser sees that counts, not when the network delivers it.
func (m *cocktailModule) Act(action json.RawMessage, _ Context) Result {
	var a Pour
	if json.Unmarshal(action, &a) != nil || !slices.Contains(bottles, a.Bottle) || a.Level < 1 || a.Level > glassLevels {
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
