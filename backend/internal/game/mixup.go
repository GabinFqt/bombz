package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

// soundalikes are groups of French words that sound the same, or nearly so.
var soundalikes = [][]string{
	{"VER", "VERRE", "VERS", "VERT"},
	{"CENT", "S'EN", "SANG", "SANS"},
	{"AUX", "EAU", "HAUT", "OH"},
	{"SAUT", "SCEAU", "SEAU", "SOT"},
	{"C'EST", "CES", "SAIT", "SES"},
	{"TANT", "TAON", "TEMPS", "TEND"},
	{"COU", "COUD", "COUP", "COÛT"},
}

// smallTalk is what players say anyway while they try to understand each other.
var smallTalk = []string{"QUOI", "HEIN", "RIEN", "VIDE", "ATTENDS", "PARDON", "RÉPÈTE", "OUI", "NON", "EUH"}

// MixupEntry tells, for one word on the screen, which key to press: the first
// word of Order that is on a key.
type MixupEntry struct {
	Screen string   `json:"screen"` // empty when the screen shows nothing
	Order  []string `json:"order"`
}

type MixupPage struct {
	Entries []MixupEntry `json:"entries"`
}

func newMixupPage(rng *rand.Rand, g Grade) MixupPage {
	var words []string
	for _, group := range sample(rng, soundalikes, g.of(2, 3, 3)) {
		words = append(words, group...)
	}
	words = append(words, sample(rng, smallTalk, g.of(3, 3, 4))...)
	var p MixupPage
	for _, screen := range append(slices.Clone(words), "") {
		p.Entries = append(p.Entries, MixupEntry{screen, sample(rng, words, g.of(6, 6, 8))})
	}
	return p
}

// words returns every word that can be on a key.
func (p MixupPage) words() (out []string) {
	for _, e := range p.Entries {
		if e.Screen != "" {
			out = append(out, e.Screen)
		}
	}
	return out
}

type mixupRound struct {
	screen string
	keys   []string
	answer string
}

type mixupModule struct {
	rounds []mixupRound
	done   int
}

func newMixup(page MixupPage, g Grade, rng *rand.Rand) *mixupModule {
	m := &mixupModule{}
	for _, e := range sample(rng, page.Entries, g.of(3, 4, 4)) {
		at := rng.IntN(g.of(4, 5, 6)) // how many words of the list are missing from the keys
		r := mixupRound{screen: e.Screen, answer: e.Order[at]}
		others := slices.DeleteFunc(page.words(), func(w string) bool { return slices.Contains(e.Order[:at+1], w) })
		r.keys = append(sample(rng, others, g.of(6, 6, 8)-1), r.answer)
		rng.Shuffle(len(r.keys), func(a, b int) { r.keys[a], r.keys[b] = r.keys[b], r.keys[a] })
		m.rounds = append(m.rounds, r)
	}
	return m
}

// current is the round in progress, or the last one once solved.
func (m *mixupModule) current() mixupRound { return m.rounds[min(m.done, len(m.rounds)-1)] }

func (m *mixupModule) Kind() Kind { return KindMixup }

func (m *mixupModule) View() any {
	r := m.current()
	return map[string]any{"screen": r.screen, "keys": r.keys, "done": m.done, "rounds": len(m.rounds)}
}

func (m *mixupModule) Answer() any {
	r := m.current()
	return map[string]any{"screen": r.screen, "key": r.answer}
}

// Act needs the round too, so that a double tap never plays the next one.
func (m *mixupModule) Act(action json.RawMessage, _ Context) Result {
	var a struct {
		Round *int
		Key   string
	}
	r := m.current()
	if json.Unmarshal(action, &a) != nil || a.Round == nil || *a.Round != m.done || !slices.Contains(r.keys, a.Key) {
		return Ignored
	}
	if a.Key != r.answer {
		return Strike
	}
	if m.done++; m.done < len(m.rounds) {
		return Progress
	}
	return Solved
}
