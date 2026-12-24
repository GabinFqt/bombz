package game

import (
	"math/rand/v2"
	"time"
)

// Needy modules are never solved: they wake up now and then, and must be dealt
// with before they lose patience.
const (
	KindCooker Kind = "cooker" // asks for nothing but a hand
	KindBaby   Kind = "baby"   // cries, and only the manual knows why
)

var needyKinds = []Kind{KindCooker, KindBaby}

const (
	needyNap      = 30 * time.Second // at least
	needyNapMore  = 15 * time.Second // at most, on top of it
	needyPatience = 25 * time.Second
)

var (
	babyCries = []string{"OUIN", "OUAH", "BOUH", "BEUH", "GNIA", "GNÉ"}
	babyWants = []string{"bottle", "teddy", "rattle", "diaper"}
)

// BabyPage tells what the baby wants when it cries.
type BabyPage struct {
	Wants map[string]string `json:"wants"`
}

func newBabyPage(rng *rand.Rand) BabyPage {
	p := BabyPage{map[string]string{}}
	wants := append(sample(rng, babyWants, len(babyWants)), sample(rng, babyWants, len(babyCries)-len(babyWants))...)
	for i, cry := range sample(rng, babyCries, len(babyCries)) {
		p.Wants[cry] = wants[i]
	}
	return p
}

// Needy is a module that wants attention.
type Needy struct {
	Kind  Kind
	Awake bool
	Until time.Time // when it wakes up, or else loses patience
	Cry   string    // of the baby
}

func (n *Needy) sleep(rng *rand.Rand, now time.Time) {
	n.Awake, n.Cry = false, ""
	n.Until = now.Add(needyNap + time.Duration(rng.Int64N(int64(needyNapMore))))
}

func (n *Needy) wake(rng *rand.Rand, now time.Time) {
	n.Awake, n.Until = true, now.Add(needyPatience)
	if n.Kind == KindBaby {
		n.Cry = pick(rng, babyCries)
	}
}

// need is what calms it down.
func (n *Needy) need(m *Manual) string {
	if n.Kind == KindBaby {
		return m.Baby.Wants[n.Cry]
	}
	return "vent"
}
