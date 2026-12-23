package game

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
)

const phoneCallers, phoneTrusted, phoneDigits = 8, 4, 4

var callerNames = []string{"MAMIE JO", "PAPY JO", "TATA JO", "TONTON JO", "LE PLOMBIER", "LA PLOMBIÈRE", "LE POMPIER", "LA POMPIÈRE",
	"INCONNU", "MASQUÉ", "LE PATRON", "LE PARRAIN"}

// Caller is somebody who may call. Without a number, hang up on them.
type Caller struct {
	Name   string `json:"name"`
	Number string `json:"number,omitempty"`
}

type PhonePage struct {
	Callers []Caller `json:"callers"`
}

func newPhonePage(rng *rand.Rand) PhonePage {
	var p PhonePage
	for i, name := range sample(rng, callerNames, phoneCallers) {
		c := Caller{Name: name}
		if i < phoneTrusted {
			c.Number = fmt.Sprintf("%04d", rng.IntN(10000))
		}
		p.Callers = append(p.Callers, c)
	}
	p.Callers = sample(rng, p.Callers, len(p.Callers))
	return p
}

type phoneModule struct {
	calls    []Caller // only the last one is to be answered
	at       int
	answered bool
}

func newPhone(page PhonePage, rng *rand.Rand) *phoneModule {
	m := &phoneModule{}
	var trusted []Caller
	unwanted := 1 + rng.IntN(2)
	for _, c := range sample(rng, page.Callers, len(page.Callers)) {
		if c.Number != "" {
			trusted = append(trusted, c)
		} else if len(m.calls) < unwanted {
			m.calls = append(m.calls, c)
		}
	}
	m.calls = append(m.calls, trusted[0])
	return m
}

func (m *phoneModule) Kind() Kind { return KindPhone }

func (m *phoneModule) View() any {
	return map[string]any{"caller": m.calls[m.at].Name, "call": m.at, "answered": m.answered}
}

func (m *phoneModule) Answer() any {
	c := m.calls[m.at]
	return map[string]any{"caller": c.Name, "number": c.Number, "answered": m.answered}
}

func (m *phoneModule) Act(action json.RawMessage, _ Context) Result {
	var a struct {
		Call   *int
		Pick   string
		Number string
	}
	if json.Unmarshal(action, &a) != nil {
		return Ignored
	}
	c := m.calls[m.at]
	switch {
	case m.answered && len(a.Number) == phoneDigits:
		if a.Number != c.Number {
			return Strike
		}
		return Solved
	case !m.answered && a.Call != nil && *a.Call == m.at && (a.Pick == "answer" || a.Pick == "reject"):
		if (a.Pick == "answer") != (c.Number != "") {
			return Strike
		}
		if a.Pick == "answer" {
			m.answered = true
		} else {
			m.at++
		}
		return Progress
	}
	return Ignored
}
