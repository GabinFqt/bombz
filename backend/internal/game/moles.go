package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

const moleHoles, molesToSpare = 9, 4

var moleHats, moleFaces = []string{"helmet", "crown", "mohawk"}, []string{"glasses", "bow", "mustache"}

// Outfit is what a mole wears: one thing, or a hat and something on the face.
type Outfit []string

// outfits lists all of them. On harder bombs, it takes both things to choose.
func outfits(g Grade) (out []Outfit) {
	if g == 1 {
		for _, thing := range slices.Concat(moleHats, moleFaces) {
			out = append(out, Outfit{thing})
		}
		return out
	}
	for _, hat := range moleHats {
		for _, face := range moleFaces {
			out = append(out, Outfit{hat, face})
		}
	}
	return out
}

// MolesPage says which moles to hit. All others are to be left alone, unless a
// note turns it the other way around.
type MolesPage struct {
	Hit   []Outfit `json:"hit"`
	Spare []Outfit `json:"spare"`
	noted
}

func newMolesPage(rng *rand.Rand, g Grade) MolesPage {
	all := outfits(g)
	all = sample(rng, all, len(all))
	p := MolesPage{Hit: all[:len(all)/2], Spare: all[len(all)/2:]}
	if g == maxGrade {
		p.noted = annotate(rng, Note{Effect: Invert})
	}
	return p
}

type mole struct {
	Hole   int    `json:"hole"`
	Outfit Outfit `json:"outfit"`
	target bool
}

type molesModule struct {
	targets []Outfit
	moles   []mole // they come out one after the other, in a loop
	hit     []bool
	goal    int
	pace    int // time between two moles, in milliseconds
}

func newMoles(page MolesPage, edge Edgework, g Grade, rng *rand.Rand) *molesModule {
	hit, spare := page.Hit, page.Spare
	if page.holds(Invert, edge) {
		hit, spare = spare, hit
	}
	m := &molesModule{targets: hit, goal: g.of(4, 4, 5), pace: g.of(1000, 900, 750)}
	for i := range m.goal {
		m.moles = append(m.moles, mole{Outfit: hit[i%len(hit)], target: true})
	}
	for i := range molesToSpare {
		m.moles = append(m.moles, mole{Outfit: spare[i%len(spare)]})
	}
	m.moles = sample(rng, m.moles, len(m.moles))
	for i, hole := range rng.Perm(moleHoles)[:len(m.moles)] {
		m.moles[i].Hole = hole
	}
	m.hit = make([]bool, len(m.moles))
	return m
}

func (m *molesModule) Kind() Kind { return KindMoles }

func (m *molesModule) View() any {
	return map[string]any{"holes": moleHoles, "moles": m.moles, "hit": m.hit, "goal": m.goal, "pace": m.pace}
}

func (m *molesModule) Answer() any { return map[string]any{"hit": m.targets} }

func (m *molesModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Mole *int }
	if json.Unmarshal(action, &a) != nil || a.Mole == nil || *a.Mole < 0 || *a.Mole >= len(m.moles) || m.hit[*a.Mole] {
		return Ignored
	}
	if !m.moles[*a.Mole].target {
		return Strike
	}
	m.hit[*a.Mole] = true
	n := 0
	for _, hit := range m.hit {
		if hit {
			n++
		}
	}
	if n == m.goal {
		return Solved
	}
	return Progress
}
