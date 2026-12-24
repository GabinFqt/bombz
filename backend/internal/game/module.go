// Package game holds the rules of Bombz: bombs, modules and the manual.
// It knows nothing about players, rooms or the network, and it is not safe for
// concurrent use: callers serialize access.
package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"time"
)

// Kind identifies a type of module, and the manual page that explains it.
type Kind string

const (
	KindWires    Kind = "wires"
	KindButton   Kind = "button"
	KindGlyphs   Kind = "glyphs"
	KindMixup    Kind = "mixup"
	KindMaze     Kind = "maze"
	KindSuspect  Kind = "suspect"
	KindDisco    Kind = "disco"
	KindSafe     Kind = "safe"
	KindCocktail Kind = "cocktail"
	KindRelay    Kind = "relay"
	KindMoles    Kind = "moles"
	KindScale    Kind = "scale"
	KindWeather  Kind = "weather"
	KindPizza    Kind = "pizza"
	KindPhone    Kind = "phone"
	KindPipes    Kind = "pipes"
	KindMorse    Kind = "morse"
	KindTwister  Kind = "twister"
)

// Kinds lists every kind, in manual page order.
var Kinds = slices.Concat(easyKinds, mediumKinds, hardKinds)

// Result is what an action did to a module.
type Result int

const (
	Ignored  Result = iota // invalid or irrelevant: nothing changed
	Progress               // the module changed, but is not solved yet
	Strike                 // the defuser made a mistake
	Solved                 // the module has just been solved
)

// Context is what a module may look at when the defuser acts on it.
type Context struct {
	Now     time.Time
	Clock   Clock
	Strikes int // on the whole bomb, so far
}

// Module is one puzzle on the bomb. To add one: implement this interface, give
// it a Kind and a manual page, and register both in newModule and Manual.
type Module interface {
	Kind() Kind
	// View is sent to the defuser. It must never contain the solution.
	View() any
	// Act applies an action sent by the defuser.
	Act(action json.RawMessage, ctx Context) Result
	// Answer describes what should have been done. It is only sent once the
	// game is over.
	Answer() any
}

// canceler is implemented by modules with an action that spans time, such as
// holding a button, which must be dropped if the defuser disconnects.
type canceler interface{ Cancel() }

func newModule(kind Kind, m *Manual, edge Edgework, g Grade, rng *rand.Rand) Module {
	switch kind {
	case KindWires:
		return newWires(m.Wires, edge, rng)
	case KindButton:
		return newButton(m.Button, edge, g, rng)
	case KindGlyphs:
		return newGlyphs(m.Glyphs, edge, rng)
	case KindMixup:
		return newMixup(m.Mixup, g, rng)
	case KindMaze:
		return newMaze(m.Maze, g, rng)
	case KindSuspect:
		return newSuspect(m.Suspect, rng)
	case KindDisco:
		return newDisco(m.Disco, edge, g, rng)
	case KindSafe:
		return newSafe(m.Safe, edge, rng)
	case KindCocktail:
		return newCocktail(m.Cocktail, edge, g, rng)
	case KindRelay:
		return newRelay(m.Relay, edge, rng)
	case KindMoles:
		return newMoles(m.Moles, edge, g, rng)
	case KindScale:
		return newScale(m.Scale, edge, g, rng)
	case KindWeather:
		return newWeather(m.Weather, edge, rng)
	case KindPizza:
		return newPizza(m.Pizza, edge, g, rng)
	case KindPhone:
		return newPhone(m.Phone, edge, g, rng)
	case KindPipes:
		return newPipes(m.Pipes, edge, g, rng)
	case KindMorse:
		return newMorse(m.Morse, edge, g, rng)
	case KindTwister:
		return newTwister(m.Twister, g, rng)
	}
	panic("game: unknown module kind " + string(kind))
}

func pick[T any](rng *rand.Rand, xs []T) T { return xs[rng.IntN(len(xs))] }

// sample returns n distinct elements of xs, in random order.
func sample[T any](rng *rand.Rand, xs []T, n int) []T {
	out := make([]T, n)
	for i, j := range rng.Perm(len(xs))[:n] {
		out[i] = xs[j]
	}
	return out
}
