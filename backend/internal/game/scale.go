package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

var scaleNames = []string{"ENCLUME", "MAMIE", "PASTÈQUE", "NAIN DE JARDIN", "RACLETTE", "BOULET", "CHAT VEXÉ", "GRILLE-PAIN",
	"CITROUILLE", "TROMBONE", "BOTTE", "PARPAING"}

// Weight is an object and how heavy it is in this game.
type Weight struct {
	Name  string `json:"name"`
	Kilos int    `json:"kilos"`
}

type ScalePage struct {
	Weights []Weight `json:"weights"`
	noted
}

func newScalePage(rng *rand.Rand, g Grade) ScalePage {
	var p ScalePage
	kilos := rng.Perm(g.of(12, 15, 15))
	for i, name := range sample(rng, scaleNames, g.of(8, 10, 12)) {
		p.Weights = append(p.Weights, Weight{name, kilos[i] + 1})
	}
	if g == maxGrade {
		p.noted = annotate(rng, Note{Effect: Heavier, From: pick(rng, p.Weights).Name, Kilos: 3 + rng.IntN(7)})
	}
	return p
}

// real returns the weights once the notes are applied.
func (p ScalePage) real(edge Edgework) []Weight {
	out := slices.Clone(p.Weights)
	for _, n := range p.all {
		for i := range out {
			if out[i].Name == n.From && n.Edge.matches(edge) {
				out[i].Kilos += n.Kilos
			}
		}
	}
	return out
}

type scaleModule struct {
	left    []Weight
	choices []Weight
	answer  []string
}

// newScale finds two sets of the same weight. There always are for the easiest
// one: 8 objects make 28 pairs, for 21 possible sums, and pairs that share an
// object cannot be equal. There are far more sets to try on harder bombs.
func newScale(page ScalePage, edge Edgework, g Grade, rng *rand.Rand) *scaleModule {
	weights, left, right := page.real(edge), g.of(2, 3, 3), g.of(2, 2, 3)
	for {
		w := sample(rng, weights, len(weights))
		if total(w[:left]) == total(w[left:left+right]) {
			choices := w[left : left+g.of(4, 5, 6)]
			return &scaleModule{left: w[:left], choices: sample(rng, choices, len(choices)), answer: names(w[left : left+right])}
		}
	}
}

func total(weights []Weight) (kilos int) {
	for _, w := range weights {
		kilos += w.Kilos
	}
	return kilos
}

func names(weights []Weight) (out []string) {
	for _, w := range weights {
		out = append(out, w.Name)
	}
	return out
}

func (m *scaleModule) Kind() Kind { return KindScale }

func (m *scaleModule) View() any {
	return map[string]any{"left": names(m.left), "choices": names(m.choices), "count": len(m.answer)}
}

func (m *scaleModule) Answer() any { return map[string]any{"objects": m.answer} }

// Act accepts any set of objects that balances the scale.
func (m *scaleModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Objects []string }
	if json.Unmarshal(action, &a) != nil || len(a.Objects) == 0 {
		return Ignored
	}
	var right []Weight
	for i, name := range a.Objects {
		at := slices.IndexFunc(m.choices, func(w Weight) bool { return w.Name == name })
		if at < 0 || slices.Contains(a.Objects[:i], name) {
			return Ignored
		}
		right = append(right, m.choices[at])
	}
	if total(right) != total(m.left) {
		return Strike
	}
	return Solved
}
