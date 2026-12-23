package game

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
)

var toppings = []string{"olive", "mushroom", "pepperoni", "pineapple", "anchovy"}

// PizzaPage guesses what customers want from their face: each feature gives the
// topping of one slice. Half a page has two of the tables.
type PizzaPage struct {
	Eyes  map[string]string `json:"eyes,omitempty"`
	Top   map[string]string `json:"top,omitempty"`
	Mouth map[string]string `json:"mouth,omitempty"`
	Skin  map[string]string `json:"skin,omitempty"`
}

func newPizzaPage(rng *rand.Rand) PizzaPage {
	table := func(features []string) map[string]string {
		out := map[string]string{}
		for i, t := range sample(rng, toppings, len(features)) {
			out[features[i]] = t
		}
		return out
	}
	return PizzaPage{Eyes: table([]string{"1", "2", "3"}), Top: table(faceTops), Mouth: table(faceMouths), Skin: table(faceSkins)}
}

type pizzaModule struct {
	face   Face
	color  string
	slices []string
}

func newPizza(page PizzaPage, rng *rand.Rand) *pizzaModule {
	f := Face{pick(rng, faceEyes), pick(rng, faceTops), pick(rng, faceMouths), pick(rng, faceSkins)}
	return &pizzaModule{f, pick(rng, faceColors), []string{page.Eyes[fmt.Sprint(f.Eyes)], page.Top[f.Top], page.Mouth[f.Mouth], page.Skin[f.Skin]}}
}

func (m *pizzaModule) Kind() Kind { return KindPizza }

func (m *pizzaModule) View() any { return map[string]any{"face": m.face, "color": m.color} }

func (m *pizzaModule) Answer() any { return map[string]any{"slices": m.slices} }

func (m *pizzaModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Slices []string }
	if json.Unmarshal(action, &a) != nil {
		return Ignored
	}
	return judgeList(a.Slices, m.slices, toppings)
}
