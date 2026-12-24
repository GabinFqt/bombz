package game

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
)

// MorseCode gives the digit of a signal. The code is made up for each game.
type MorseCode struct {
	Signal []bool `json:"signal"` // is each flash a long one?
	Digit  int    `json:"digit"`
}

type MorsePage struct {
	Codes []MorseCode `json:"codes"`
	noted
}

func newMorsePage(rng *rand.Rand, g Grade) MorsePage {
	p := MorsePage{noted: annotate(rng, Note{Effect: Backwards})}
	digits, flashes := rng.Perm(10), g.of(3, 4, 4)
	for i, n := range rng.Perm(1 << flashes)[:g.of(8, 10, 10)] {
		signal := make([]bool, flashes)
		for bit := range signal {
			signal[bit] = n>>bit&1 == 1
		}
		p.Codes = append(p.Codes, MorseCode{signal, digits[i]})
	}
	return p
}

type morseModule struct {
	signals [][]bool
	code    string
	tempo   int  // length of the flashes, in percents
	count   bool // does the module tell which digit is on?
}

func newMorse(page MorsePage, edge Edgework, g Grade, rng *rand.Rand) *morseModule {
	m := &morseModule{tempo: g.of(100, 100, 80), count: g < maxGrade}
	var digits []string
	for _, c := range sample(rng, page.Codes, g.of(3, 3, 4)) {
		m.signals = append(m.signals, c.Signal)
		digits = append(digits, fmt.Sprint(c.Digit))
	}
	if page.holds(Backwards, edge) {
		slices.Reverse(digits)
	}
	m.code = strings.Join(digits, "")
	return m
}

func (m *morseModule) Kind() Kind { return KindMorse }

func (m *morseModule) View() any {
	return map[string]any{"signals": m.signals, "tempo": m.tempo, "count": m.count}
}

func (m *morseModule) Answer() any { return map[string]any{"code": m.code} }

func (m *morseModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Code string }
	if json.Unmarshal(action, &a) != nil || len(a.Code) != len(m.code) {
		return Ignored
	}
	if a.Code != m.code {
		return Strike
	}
	return Solved
}
