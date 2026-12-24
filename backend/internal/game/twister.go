package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

// twisters are French tongue twisters with a hole, and what may fill it. Each
// one has a twin that only sounds the same if the reader is in a hurry.
var twisters = []struct {
	text, twin string
	words      []string
}{
	{"Un chasseur sachant chasser sans son … est un bon chasseur", "Un chasseur sachant chasser sans son … sait chasser sans chien",
		[]string{"CHIEN", "CHAT", "CHOUCHOU", "CHAUSSON", "SACHET"}},
	{"Les chaussettes de l’archiduchesse sont-elles …", "Les chaussettes de l’archiduc sont-elles …",
		[]string{"SÈCHES", "ARCHISÈCHES", "SANS TACHE", "CHICHES", "CHOUETTES"}},
	{"Six saucissons suisses séchaient sous six …", "Six saucissons suisses séchaient sous seize …",
		[]string{"CHAISES", "CHÂSSIS", "SIÈGES", "CHALETS", "CHÊNES"}},
	{"Ton thé t’a-t-il ôté ta …", "Ton thé t’a-t-il tôt ôté ta …",
		[]string{"TOUX", "TOUFFE", "TOQUE", "TÊTE", "TATA"}},
	{"Trois tortues têtues trottaient sur trois …", "Trois tortues trapues trottaient sur trois …",
		[]string{"TOITS", "TROTTOIRS", "TRÔNES", "TIROIRS", "TROUS"}},
	{"Cinq gros rats grillent dans la grosse …", "Cinq gras rats grillent dans la grosse …",
		[]string{"GRAISSE", "GRANGE", "GRILLE", "GRAPPE", "GROTTE"}},
	{"Didier dit-il qu’il doit deux … à Dédé", "Didier dit-il qu’il doit douze … à Dédé",
		[]string{"DINDONS", "DENTIERS", "DOUDOUS", "DRAPS", "DIADÈMES"}},
	{"Fruits frais, fruits frits, fruits cuits, fruits …", "Fruits frits, fruits frais, fruits cuits, fruits …",
		[]string{"CRUS", "FLÉTRIS", "FRIPÉS", "FROIDS", "FROISSÉS"}},
	{"Un dragon gradé dégrade un gradé …", "Un dragon dégradé dégrade un gradé …",
		[]string{"DRAGON", "DRAGUEUR", "GROGNON", "GRINCHEUX", "GRANDIOSE"}},
	{"Je veux et j’exige d’exquises …", "J’exige et je veux d’exquises …",
		[]string{"EXCUSES", "ÉCLUSES", "ÉCLIPSES", "ÉCHARPES", "ÉCREVISSES"}},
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

func newTwisterPage(rng *rand.Rand, g Grade) TwisterPage {
	var p TwisterPage
	for _, t := range sample(rng, twisters, g.of(8, 10, 6)) {
		words := sample(rng, t.words, 2)
		p.Phrases = append(p.Phrases, Twister{t.text, words[0], t.words})
		if g == maxGrade {
			p.Phrases = append(p.Phrases, Twister{t.twin, words[1], t.words})
		}
	}
	p.Phrases = sample(rng, p.Phrases, len(p.Phrases))
	return p
}

type twisterModule struct {
	phrases []Twister
	choices [][]string
	done    int
}

func newTwister(page TwisterPage, g Grade, rng *rand.Rand) *twisterModule {
	m := &twisterModule{phrases: sample(rng, page.Phrases, g.of(3, 4, 4))}
	for _, p := range m.phrases {
		others := slices.DeleteFunc(slices.Clone(p.words), func(w string) bool { return w == p.Word })
		choices := append(sample(rng, others, g.of(3, 3, 4)), p.Word) // 4 is all of them
		m.choices = append(m.choices, sample(rng, choices, len(choices)))
	}
	return m
}

func (m *twisterModule) round() int { return min(m.done, len(m.phrases)-1) }

func (m *twisterModule) Kind() Kind { return KindTwister }

func (m *twisterModule) View() any {
	i := m.round()
	return map[string]any{"text": m.phrases[i].Text, "choices": m.choices[i], "done": m.done, "rounds": len(m.phrases)}
}

func (m *twisterModule) Answer() any { return m.phrases[m.round()] }

func (m *twisterModule) Act(action json.RawMessage, _ Context) Result {
	var a struct {
		Round *int
		Word  string
	}
	if json.Unmarshal(action, &a) != nil || a.Round == nil || *a.Round != m.done || !slices.Contains(m.choices[m.round()], a.Word) {
		return Ignored
	}
	if a.Word != m.phrases[m.done].Word {
		return Strike
	}
	if m.done++; m.done == len(m.phrases) {
		return Solved
	}
	return Progress
}
