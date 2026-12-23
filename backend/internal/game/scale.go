package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

const scaleObjects, scaleMaxKilos, scaleChoices = 8, 12, 4

var scaleNames = []string{"ENCLUME", "MAMIE", "PASTÈQUE", "NAIN DE JARDIN", "RACLETTE", "BOULET", "CHAT VEXÉ", "GRILLE-PAIN",
	"CITROUILLE", "TROMBONE", "BOTTE", "PARPAING"}

// Weight is an object and how heavy it is in this game.
type Weight struct {
	Name  string `json:"name"`
	Kilos int    `json:"kilos"`
}

type ScalePage struct {
	Weights []Weight `json:"weights"`
}

func newScalePage(rng *rand.Rand) ScalePage {
	var p ScalePage
	kilos := rng.Perm(scaleMaxKilos)
	for i, name := range sample(rng, scaleNames, scaleObjects) {
		p.Weights = append(p.Weights, Weight{name, kilos[i] + 1})
	}
	return p
}

type scaleModule struct {
	left    []Weight
	choices []Weight
	answer  []string
}

// newScale finds two pairs of the same weight. There always are: 8 objects make
// 28 pairs, for 21 possible sums, and pairs that share an object cannot be equal.
func newScale(page ScalePage, rng *rand.Rand) *scaleModule {
	for {
		w := sample(rng, page.Weights, len(page.Weights))
		if w[0].Kilos+w[1].Kilos == w[2].Kilos+w[3].Kilos {
			choices := w[2 : 2+scaleChoices]
			return &scaleModule{left: w[:2], choices: sample(rng, choices, len(choices)), answer: names(w[2:4])}
		}
	}
}

func names(weights []Weight) (out []string) {
	for _, w := range weights {
		out = append(out, w.Name)
	}
	return out
}

func (m *scaleModule) Kind() Kind { return KindScale }

func (m *scaleModule) View() any {
	return map[string]any{"left": names(m.left), "choices": names(m.choices)}
}

func (m *scaleModule) Answer() any { return map[string]any{"objects": m.answer} }

// Act accepts any set of objects that balances the scale.
func (m *scaleModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Objects []string }
	if json.Unmarshal(action, &a) != nil || len(a.Objects) == 0 {
		return Ignored
	}
	total := 0
	for i, name := range a.Objects {
		at := slices.IndexFunc(m.choices, func(w Weight) bool { return w.Name == name })
		if at < 0 || slices.Contains(a.Objects[:i], name) {
			return Ignored
		}
		total += m.choices[at].Kilos
	}
	for _, w := range m.left {
		total -= w.Kilos
	}
	if total != 0 {
		return Strike
	}
	return Solved
}
