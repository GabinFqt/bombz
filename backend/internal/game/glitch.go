package game

import (
	"math/rand/v2"
	"time"
)

// GlitchKind is a nuisance that happens to the players, not to the modules.
type GlitchKind string

const (
	GlitchSoot   GlitchKind = "soot"   // the defuser has to wipe their screen
	GlitchClock  GlitchKind = "clock"  // the countdown is hidden for a while
	GlitchCoffee GlitchKind = "coffee" // an expert has to wipe their manual
	GlitchSwap   GlitchKind = "swap"   // two experts exchange their pages
)

var glitchKinds = []GlitchKind{GlitchSoot, GlitchClock, GlitchCoffee, GlitchSwap}

// Glitch is planned when the bomb is built.
type Glitch struct {
	Kind GlitchKind
	At   time.Duration // since the start
}

// newGlitches spreads n glitches over the middle of the game.
func newGlitches(rng *rand.Rand, n int, limit time.Duration) []Glitch {
	var out []Glitch
	start, span := limit*15/100, limit*60/100
	for i, kind := range sample(rng, glitchKinds, n) {
		slot := span / time.Duration(n)
		out = append(out, Glitch{kind, start + slot*time.Duration(i) + time.Duration(rng.Int64N(int64(slot)/2))})
	}
	return out
}
