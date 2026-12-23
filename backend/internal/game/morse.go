package game

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
)

const morseFlashes, morseDigits = 3, 3

// MorseCode gives the digit of a signal. The code is made up for each game.
type MorseCode struct {
	Signal []bool `json:"signal"` // is each flash a long one?
	Digit  int    `json:"digit"`
}

type MorsePage struct {
	Codes []MorseCode `json:"codes"`
	// Backwards: enter the digits in reverse order if this holds.
	Backwards EdgeTest `json:"backwards"`
}

func newMorsePage(rng *rand.Rand) MorsePage {
	p := MorsePage{Backwards: pick(rng, edgeTests)}
	digits := rng.Perm(10)
	for i, n := range rng.Perm(1 << morseFlashes) {
		signal := make([]bool, morseFlashes)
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
}

func newMorse(page MorsePage, edge Edgework, rng *rand.Rand) *morseModule {
	m := &morseModule{}
	var digits []string
	for _, c := range sample(rng, page.Codes, morseDigits) {
		m.signals = append(m.signals, c.Signal)
		digits = append(digits, fmt.Sprint(c.Digit))
	}
	if page.Backwards.matches(edge) {
		slices.Reverse(digits)
	}
	m.code = strings.Join(digits, "")
	return m
}

func (m *morseModule) Kind() Kind { return KindMorse }

func (m *morseModule) View() any { return map[string]any{"signals": m.signals} }

func (m *morseModule) Answer() any { return map[string]any{"code": m.code} }

func (m *morseModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Code string }
	if json.Unmarshal(action, &a) != nil || len(a.Code) != morseDigits {
		return Ignored
	}
	if a.Code != m.code {
		return Strike
	}
	return Solved
}
