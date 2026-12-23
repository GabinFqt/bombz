package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

const moleHoles, molesToHit, molesToSpare = 9, 4, 4

var moleHats = []string{"helmet", "crown", "glasses", "bow", "mohawk", "mustache"}

// MolesPage says which moles to hit, by what they wear.
type MolesPage struct {
	Hit   []string `json:"hit"`
	Spare []string `json:"spare"`
}

func newMolesPage(rng *rand.Rand) MolesPage {
	hats := sample(rng, moleHats, len(moleHats))
	return MolesPage{Hit: hats[:3], Spare: hats[3:]}
}

type mole struct {
	Hole int    `json:"hole"`
	Hat  string `json:"hat"`
}

type molesModule struct {
	page  MolesPage
	moles []mole // they come out one after the other, in a loop
	hit   []bool
}

func newMoles(page MolesPage, rng *rand.Rand) *molesModule {
	var hats []string
	for i := range molesToHit {
		hats = append(hats, page.Hit[i%len(page.Hit)])
	}
	for i := range molesToSpare {
		hats = append(hats, page.Spare[i%len(page.Spare)])
	}
	m := &molesModule{page: page, hit: make([]bool, len(hats))}
	holes := sample(rng, []int{0, 1, 2, 3, 4, 5, 6, 7, 8}, moleHoles)
	for i, hat := range sample(rng, hats, len(hats)) {
		m.moles = append(m.moles, mole{holes[i], hat})
	}
	return m
}

func (m *molesModule) Kind() Kind { return KindMoles }

func (m *molesModule) View() any {
	return map[string]any{"holes": moleHoles, "moles": m.moles, "hit": m.hit, "goal": molesToHit}
}

func (m *molesModule) Answer() any { return map[string]any{"hit": m.page.Hit} }

func (m *molesModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Mole *int }
	if json.Unmarshal(action, &a) != nil || a.Mole == nil || *a.Mole < 0 || *a.Mole >= len(m.moles) || m.hit[*a.Mole] {
		return Ignored
	}
	if !slices.Contains(m.page.Hit, m.moles[*a.Mole].Hat) {
		return Strike
	}
	m.hit[*a.Mole] = true
	n := 0
	for _, hit := range m.hit {
		if hit {
			n++
		}
	}
	if n == molesToHit {
		return Solved
	}
	return Progress
}
