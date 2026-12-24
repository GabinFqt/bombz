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

const (
	hurryPerStrike = 0.25
	decoys         = 4 // useless pages in a blind manual
)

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
	// Fatal is the last mistake, if it blew the bomb up.
	Fatal *Fatal
	// Glitches are planned, in order. It is up to the room to run them.
	Glitches []Glitch
	Needies  []*Needy
	// Decoys have a page in the manual, but no module on the bomb.
	Decoys []Kind

	level Level
	rng   *rand.Rand
}

// Fatal is the module that blew the bomb up, and what should have been done.
type Fatal struct {
	Kind   Kind `json:"kind"`
	Answer any  `json:"answer"`
}

// NewBomb builds a bomb and its manual. The same seed gives the same bomb.
func NewBomb(seed uint64, level Level, now time.Time) *Bomb {
	rng := rand.New(rand.NewPCG(seed, 0))
	limit := time.Duration(level.Seconds) * time.Second
	b := &Bomb{
		Edgework: newEdgework(rng),
		Manual:   newManual(rng, level.Grade, level.Strikes),
		State:    Armed,
		Clock:    newClock(now, limit),
		Glitches: newGlitches(rng, level.Glitches, limit),
		level:    level,
		rng:      rng,
	}
	for _, kind := range level.draw(rng) {
		b.Slots = append(b.Slots, &Slot{Module: newModule(kind, b.Manual, b.Edgework, level.Grade, rng)})
	}
	for _, kind := range sample(rng, needyKinds, level.Needies) {
		n := &Needy{Kind: kind}
		n.sleep(rng, now)
		b.Needies = append(b.Needies, n)
	}
	if level.Manual == Blind {
		others := slices.DeleteFunc(slices.Clone(Kinds), func(k Kind) bool { return slices.Contains(b.Kinds(), k) })
		b.Decoys = sample(rng, others, min(decoys, len(others)))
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
		b.strike(now, Fatal{s.Module.Kind(), s.Module.Answer()})
	case Solved:
		s.Solved, s.SolvedAt = true, now
		if b.SolvedCount() == len(b.Slots) {
			b.State = Defused
			b.stop(now)
		}
	}
	return result
}

func (b *Bomb) strike(now time.Time, reason Fatal) {
	b.Strikes++
	if b.level.Hurry {
		b.Clock.setRate(now, 1+hurryPerStrike*float64(b.Strikes))
	}
	if b.Strikes >= b.level.Strikes {
		b.State, b.Fatal = Exploded, &reason
		b.stop(now)
	}
}

// Tend gives something to a needy module, to calm it down.
func (b *Bomb) Tend(needy int, gift string, now time.Time) Result {
	b.Tick(now)
	if b.State != Armed || needy < 0 || needy >= len(b.Needies) || !b.Needies[needy].Awake {
		return Ignored
	}
	if n := b.Needies[needy]; gift != n.need(b.Manual) {
		b.neglect(n, now)
		return Strike
	}
	b.Needies[needy].sleep(b.rng, now)
	return Progress
}

// neglect is a mistake about a needy module. It goes back to sleep.
func (b *Bomb) neglect(n *Needy, now time.Time) {
	answer := map[string]any{"cry": n.Cry, "want": n.need(b.Manual)}
	n.sleep(b.rng, now)
	b.strike(now, Fatal{n.Kind, answer})
}

// Tick does what happens by itself: needy modules wake up or lose patience, and
// the bomb blows up if its time is over.
func (b *Bomb) Tick(now time.Time) {
	for _, n := range b.Needies {
		if b.State != Armed || now.Before(n.Until) {
			continue
		}
		if n.Awake {
			b.neglect(n, now)
		} else {
			n.wake(b.rng, now)
		}
	}
	if b.State == Armed && b.Clock.Left(now) == 0 {
		b.State = Exploded
		b.stop(now)
	}
}

// Next is the real time before Tick has something to do.
func (b *Bomb) Next(now time.Time) time.Duration {
	wait := b.Clock.Until(now)
	for _, n := range b.Needies {
		wait = min(wait, n.Until.Sub(now))
	}
	return wait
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
