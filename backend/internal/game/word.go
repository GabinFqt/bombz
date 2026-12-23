package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
)

const wordLength, wheelLetters, wordsPerPage = 4, 5, 24

// words are French words of four letters, without accents.
var words = strings.Fields(`
	AVEC BAIN BOUM BRAS CAGE CHAT COUP CUBE DOUX DRAP DUNE FEUX FILM FLAN GANT
	GOLF GRIS HIER JEUX JUPE KIWI LAMA LION LOUP LUNE MAIN MITE MOTO NAIN NOIX
	NUIT OURS PAIN PAPA PNEU PONT QUAI RAIL ROUE SAUT TAPE TOIT TROU VASE VERT YOGA`)

// WordPage lists the possible words. The wheels can spell exactly one of them.
type WordPage struct {
	Words []string `json:"words"`
}

func newWordPage(rng *rand.Rand) WordPage {
	p := WordPage{Words: sample(rng, words, wordsPerPage)}
	slices.Sort(p.Words)
	return p
}

type wordModule struct {
	wheels []string
	answer string
}

func newWord(page WordPage, rng *rand.Rand) *wordModule {
	m := &wordModule{answer: pick(rng, page.Words)}
	for {
		m.wheels = m.wheels[:0]
		for i := range wordLength {
			m.wheels = append(m.wheels, newWheel(m.answer[i], page.Words, i, rng))
		}
		if len(m.spellable(page.Words)) == 1 {
			return m
		}
	}
}

// newWheel mixes letter with others that the listed words have at position i,
// so that no wheel gives the word away on its own.
func newWheel(letter byte, words []string, i int, rng *rand.Rand) string {
	wheel := []byte{letter}
	for _, j := range rng.Perm(len(words)) {
		if c := words[j][i]; len(wheel) < wheelLetters && !slices.Contains(wheel, c) {
			wheel = append(wheel, c)
		}
	}
	for len(wheel) < wheelLetters {
		if c := byte('A' + rng.IntN(26)); !slices.Contains(wheel, c) {
			wheel = append(wheel, c)
		}
	}
	rng.Shuffle(len(wheel), func(a, b int) { wheel[a], wheel[b] = wheel[b], wheel[a] })
	return string(wheel)
}

func (m *wordModule) spellable(words []string) (out []string) {
	for _, w := range words {
		ok := true
		for i, wheel := range m.wheels {
			ok = ok && strings.IndexByte(wheel, w[i]) >= 0
		}
		if ok {
			out = append(out, w)
		}
	}
	return out
}

func (m *wordModule) Kind() Kind { return KindWord }

func (m *wordModule) View() any { return map[string]any{"wheels": m.wheels} }

func (m *wordModule) Answer() any { return map[string]any{"word": m.answer} }

func (m *wordModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Word string }
	if json.Unmarshal(action, &a) != nil || len(a.Word) != wordLength {
		return Ignored
	}
	if a.Word == m.answer {
		return Solved
	}
	return Strike
}
