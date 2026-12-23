package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

const twisterPhrases, twisterRounds, twisterChoices = 8, 3, 4

// twisters are French tongue twisters with a hole, and what may fill it.
var twisters = []struct {
	text  string
	words []string
}{
	{"Un chasseur sachant chasser sans son … est un bon chasseur", []string{"CHIEN", "CHAT", "CHOUCHOU", "CHAUSSON", "SACHET"}},
	{"Les chaussettes de l’archiduchesse sont-elles …", []string{"SÈCHES", "ARCHISÈCHES", "SANS TACHE", "CHICHES", "CHOUETTES"}},
	{"Six saucissons suisses séchaient sous six …", []string{"CHAISES", "CHÂSSIS", "SIÈGES", "CHALETS", "CHÊNES"}},
	{"Ton thé t’a-t-il ôté ta …", []string{"TOUX", "TOUFFE", "TOQUE", "TÊTE", "TATA"}},
	{"Trois tortues têtues trottaient sur trois …", []string{"TOITS", "TROTTOIRS", "TRÔNES", "TIROIRS", "TROUS"}},
	{"Cinq gros rats grillent dans la grosse …", []string{"GRAISSE", "GRANGE", "GRILLE", "GRAPPE", "GROTTE"}},
	{"Didier dit-il qu’il doit deux … à Dédé", []string{"DINDONS", "DENTIERS", "DOUDOUS", "DRAPS", "DIADÈMES"}},
	{"Fruits frais, fruits frits, fruits cuits, fruits …", []string{"CRUS", "FLÉTRIS", "FRIPÉS", "FROIDS", "FROISSÉS"}},
	{"Un dragon gradé dégrade un gradé …", []string{"DRAGON", "DRAGUEUR", "GROGNON", "GRINCHEUX", "GRANDIOSE"}},
	{"Je veux et j’exige d’exquises …", []string{"EXCUSES", "ÉCLUSES", "ÉCLIPSES", "ÉCHARPES", "ÉCREVISSES"}},
}

// Twister is a phrase, where … stands for the word.
type Twister struct {
	Text string `json:"text"`
	Word string `json:"word"`

	words []string
}

type TwisterPage struct {
	Phrases []Twister `json:"phrases"`
}

func newTwisterPage(rng *rand.Rand) TwisterPage {
	var p TwisterPage
	for _, t := range sample(rng, twisters, twisterPhrases) {
		p.Phrases = append(p.Phrases, Twister{t.text, pick(rng, t.words), t.words})
	}
	return p
}

type twisterModule struct {
	phrases []Twister
	choices [][]string
	done    int
}

func newTwister(page TwisterPage, rng *rand.Rand) *twisterModule {
	m := &twisterModule{phrases: sample(rng, page.Phrases, twisterRounds)}
	for _, p := range m.phrases {
		others := slices.DeleteFunc(slices.Clone(p.words), func(w string) bool { return w == p.Word })
		choices := append(sample(rng, others, twisterChoices-1), p.Word)
		m.choices = append(m.choices, sample(rng, choices, twisterChoices))
	}
	return m
}

func (m *twisterModule) round() int { return min(m.done, twisterRounds-1) }

func (m *twisterModule) Kind() Kind { return KindTwister }

func (m *twisterModule) View() any {
	i := m.round()
	return map[string]any{"text": m.phrases[i].Text, "choices": m.choices[i], "done": m.done, "rounds": twisterRounds}
}

func (m *twisterModule) Answer() any { return m.phrases[m.round()] }

func (m *twisterModule) Act(action json.RawMessage, _ Context) Result {
	var a struct {
		Round *int
		Word  string
	}
	if json.Unmarshal(action, &a) != nil || a.Round == nil || *a.Round != m.done || !slices.Contains(m.choices[m.done], a.Word) {
		return Ignored
	}
	if a.Word != m.phrases[m.done].Word {
		return Strike
	}
	if m.done++; m.done == twisterRounds {
		return Solved
	}
	return Progress
}
