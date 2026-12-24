package game

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
)

var toppings = []string{"olive", "mushroom", "pepperoni", "pineapple", "anchovy"}

const pizzaSlices = 4

// PizzaTable gives the topping of one slice from one feature of the customer.
type PizzaTable struct {
	Slice    int               `json:"slice"`   // counted from 1
	Feature  string            `json:"feature"` // eyes, top, mouth, skin or extra
	Toppings map[string]string `json:"toppings"`
}

// PizzaPage guesses what customers want from their face. Its notes replace
// toppings by others.
type PizzaPage struct {
	Tables []PizzaTable `json:"tables"`
	noted
}

func newPizzaPage(rng *rand.Rand, g Grade) PizzaPage {
	p := PizzaPage{noted: annotate(rng, swaps(rng, toppings, g.of(0, 1, 2))...)}
	features := []string{"eyes", "top", "mouth", "skin"}
	if g > 1 { // one of them is of no use, and the order is new each time
		features = sample(rng, append(features, "extra"), pizzaSlices)
	}
	for i, feature := range features {
		table := PizzaTable{Slice: i + 1, Feature: feature, Toppings: map[string]string{}}
		values := map[string][]string{"eyes": {"1", "2", "3"}, "top": faceTops, "mouth": faceMouths, "skin": faceSkins, "extra": faceExtras}[feature]
		for j, t := range sample(rng, toppings, len(values)) {
			table.Toppings[values[j]] = t
		}
		p.Tables = append(p.Tables, table)
	}
	return p
}

type customer struct {
	face  Face
	color string
	order []string // the topping of each slice
}

type pizzaModule struct {
	customers []customer
	done      int
}

func newPizza(page PizzaPage, edge Edgework, g Grade, rng *rand.Rand) *pizzaModule {
	m := &pizzaModule{}
	for range g.of(1, 1, 2) {
		c := customer{Face{pick(rng, faceEyes), pick(rng, faceTops), pick(rng, faceMouths), pick(rng, faceSkins), "none"}, pick(rng, faceColors), nil}
		if g > 1 {
			c.face.Extra = pick(rng, faceExtras)
		}
		for _, t := range page.Tables {
			value := map[string]string{"eyes": strconv.Itoa(c.face.Eyes), "top": c.face.Top, "mouth": c.face.Mouth, "skin": c.face.Skin, "extra": c.face.Extra}[t.Feature]
			c.order = append(c.order, page.swapped(t.Toppings[value], edge))
		}
		m.customers = append(m.customers, c)
	}
	return m
}

// current is the customer to serve, or the last one once solved.
func (m *pizzaModule) current() customer { return m.customers[min(m.done, len(m.customers)-1)] }

func (m *pizzaModule) Kind() Kind { return KindPizza }

func (m *pizzaModule) View() any {
	c := m.current()
	return map[string]any{"face": c.face, "color": c.color, "done": m.done, "rounds": len(m.customers)}
}

func (m *pizzaModule) Answer() any { return map[string]any{"slices": m.current().order} }

// Act needs the round too, so that a double tap never serves the next customer.
func (m *pizzaModule) Act(action json.RawMessage, _ Context) Result {
	var a struct {
		Round  *int
		Slices []string
	}
	if json.Unmarshal(action, &a) != nil || a.Round == nil || *a.Round != m.done {
		return Ignored
	}
	result := judgeList(a.Slices, m.current().order, toppings)
	if result == Solved {
		if m.done++; m.done < len(m.customers) {
			return Progress
		}
	}
	return result
}
