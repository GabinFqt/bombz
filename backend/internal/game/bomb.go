package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"time"
)

// State is the outcome of a bomb.
type State string

const (
	Armed    State = "armed"
	Defused  State = "defused"
	Exploded State = "exploded"
)

// MaxStrikes is the number of mistakes that blows the bomb up.
const MaxStrikes = 3

const hurryPerStrike = 0.25

// Slot is a module in its place on the bomb.
type Slot struct {
	Module   Module
	Solved   bool
	Strikes  int
	SolvedAt time.Time
}

// Bomb is one game, from the lit fuse to the end.
type Bomb struct {
	Edgework Edgework
	Manual   *Manual
	Slots    []*Slot
	Strikes  int
	State    State
	Clock    Clock
	// Fatal is the slot of the third strike, or -1.
	Fatal int
	// Glitches are planned, in order. It is up to the room to run them.
	Glitches []Glitch

	level Level
}

// NewBomb builds a bomb and its manual. The same seed gives the same bomb.
func NewBomb(seed uint64, level Level, now time.Time) *Bomb {
	rng := rand.New(rand.NewPCG(seed, 0))
	limit := time.Duration(level.Seconds) * time.Second
	b := &Bomb{
		Edgework: newEdgework(rng),
		Manual:   newManual(rng),
		State:    Armed,
		Clock:    newClock(now, limit),
		Fatal:    -1,
		Glitches: newGlitches(rng, level.Glitches, limit),
		level:    level,
	}
	for _, kind := range level.draw(rng) {
		b.Slots = append(b.Slots, &Slot{Module: newModule(kind, b.Manual, b.Edgework, rng)})
	}
	return b
}

// Kinds lists the kinds of modules on the bomb, in manual page order: it says
// which pages are needed, but not where the modules are.
func (b *Bomb) Kinds() (out []Kind) {
	for _, k := range Kinds {
		if slices.ContainsFunc(b.Slots, func(s *Slot) bool { return s.Module.Kind() == k }) {
			out = append(out, k)
		}
	}
	return out
}

// Act applies an action of the defuser to the module in a slot.
func (b *Bomb) Act(slot int, action json.RawMessage, now time.Time) Result {
	b.Tick(now)
	if b.State != Armed || slot < 0 || slot >= len(b.Slots) || b.Slots[slot].Solved {
		return Ignored
	}
	s := b.Slots[slot]
	result := s.Module.Act(action, Context{Now: now, Clock: b.Clock, Strikes: b.Strikes})
	switch result {
	case Strike:
		s.Strikes++
		b.Strikes++
		if b.level.Hurry {
			b.Clock.setRate(now, 1+hurryPerStrike*float64(b.Strikes))
		}
		if b.Strikes >= MaxStrikes {
			b.State, b.Fatal = Exploded, slot
			b.stop(now)
		}
	case Solved:
		s.Solved, s.SolvedAt = true, now
		if b.SolvedCount() == len(b.Slots) {
			b.State = Defused
			b.stop(now)
		}
	}
	return result
}

// Tick blows the bomb up if its time is over.
func (b *Bomb) Tick(now time.Time) {
	if b.State == Armed && b.Clock.Left(now) == 0 {
		b.State = Exploded
		b.stop(now)
	}
}

// stop freezes the countdown.
func (b *Bomb) stop(now time.Time) { b.Clock.setRate(now, 0) }

// Cancel drops actions in progress, when the defuser vanishes.
func (b *Bomb) Cancel() {
	for _, s := range b.Slots {
		if c, ok := s.Module.(canceler); ok {
			c.Cancel()
		}
	}
}

// SolvedCount is the number of modules solved so far.
func (b *Bomb) SolvedCount() (n int) {
	for _, s := range b.Slots {
		if s.Solved {
			n++
		}
	}
	return n
}
