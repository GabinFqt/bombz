package game

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"time"
)

// Level says what kind of bomb to build. Its id is "chapter-number" in the
// story, or DailyID or CustomID.
type Level struct {
	ID       string `json:"id"`
	Modules  int    `json:"modules"`
	Seconds  int    `json:"seconds"`
	Glitches int    `json:"glitches"`
	// Needies is the number of modules that wake up now and then.
	Needies int `json:"needies"`
	// Strikes is the number of mistakes that blows the bomb up.
	Strikes int         `json:"strikes"`
	Grade   Grade       `json:"grade"`
	Manual  ManualStyle `json:"manual"`
	// Hurry makes the countdown run faster after each strike.
	Hurry bool `json:"hurry"`
	// Split cuts the manual pages in halves, if there are several experts.
	Split bool `json:"split"`
	// Kinds are the modules to draw from. Fresh ones are new in the chapter:
	// they make up at least half of the bomb.
	Kinds []Kind `json:"kinds"`
	Fresh []Kind `json:"fresh,omitempty"`
	// Date of the daily bomb.
	Date string `json:"date,omitempty"`
}

const (
	DailyID  = "daily"
	CustomID = "custom"

	maxModules  = 8
	maxGlitches = 4
	maxStrikes  = 3
	minSeconds  = 60
	maxSeconds  = 15 * 60
)

// Baskets of modules, from the simplest to the hardest.
var (
	easyKinds   = []Kind{KindWires, KindButton, KindGlyphs, KindSuspect, KindMoles, KindScale, KindWeather}
	mediumKinds = []Kind{KindMixup, KindMaze, KindSafe, KindRelay, KindPizza, KindPhone, KindPipes}
	hardKinds   = []Kind{KindDisco, KindCocktail, KindMorse, KindTwister}
)

// Levels is the story, in order.
var Levels = slices.Concat(
	chapter(1, Level{Kinds: easyKinds, Strikes: 3, Grade: 1, Manual: Guided},
		Level{Modules: 1, Seconds: 180},
		Level{Modules: 2, Seconds: 240},
		Level{Modules: 3, Seconds: 300},
	),
	chapter(2, Level{Kinds: join(easyKinds, mediumKinds), Fresh: mediumKinds, Strikes: 3, Grade: 1, Manual: Guided},
		Level{Modules: 3, Seconds: 330},
		Level{Modules: 4, Seconds: 390},
		Level{Modules: 4, Seconds: 330},
	),
	chapter(3, Level{Kinds: Kinds, Fresh: hardKinds, Strikes: 3, Grade: 2, Manual: Bare},
		Level{Modules: 4, Seconds: 390},
		Level{Modules: 5, Seconds: 450},
		Level{Modules: 5, Seconds: 390},
	),
	chapter(4, Level{Kinds: Kinds, Strikes: 3, Grade: 2, Manual: Blind},
		Level{Modules: 5, Seconds: 450, Glitches: 1},
		Level{Modules: 6, Seconds: 510, Glitches: 2, Needies: 1},
		Level{Modules: 6, Seconds: 450, Glitches: 3, Needies: 1},
	),
	chapter(5, Level{Kinds: Kinds, Strikes: 2, Grade: 3, Manual: Blind, Split: true, Hurry: true},
		Level{Modules: 6, Seconds: 510, Glitches: 2, Needies: 1},
		Level{Modules: 7, Seconds: 570, Glitches: 3, Needies: 2},
		Level{Modules: 8, Seconds: 600, Glitches: 4, Needies: 2},
	),
	chapter(6, Level{Kinds: Kinds, Strikes: 1, Grade: 3, Manual: Blind, Split: true},
		Level{Modules: 6, Seconds: 480, Glitches: 3, Needies: 1},
		Level{Modules: 7, Seconds: 510, Glitches: 4, Needies: 2},
		Level{Modules: 8, Seconds: 540, Glitches: 4, Needies: 2},
	),
)

// chapter numbers its levels, and gives them what they share.
func chapter(number int, shared Level, levels ...Level) (out []Level) {
	for i, l := range levels {
		next := shared
		next.ID = fmt.Sprintf("%d-%d", number, i+1)
		next.Modules, next.Seconds, next.Glitches, next.Needies = l.Modules, l.Seconds, l.Glitches, l.Needies
		out = append(out, next)
	}
	return out
}

func join(baskets ...[]Kind) []Kind { return slices.Concat(baskets...) }

// Daily returns the bomb of the day and its seed: everybody gets the same one.
func Daily(now time.Time) (Level, uint64) {
	day := now.UTC()
	seed := uint64(day.Year()*10000 + int(day.Month())*100 + day.Day())
	return Level{
		ID: DailyID, Date: day.Format(time.DateOnly), Kinds: Kinds,
		Modules: 5, Seconds: 420, Glitches: 1, Strikes: 3, Grade: 2, Manual: Bare,
	}, seed
}

// FindLevel returns the level of the story, or the daily one, with that id.
func FindLevel(id string, now time.Time) (Level, bool) {
	if id == DailyID {
		l, _ := Daily(now)
		return l, true
	}
	if i := levelIndex(id); i >= 0 {
		return Levels[i], true
	}
	return Level{}, false
}

// Next returns the level that follows in the story, or l itself if none does.
func (l Level) Next() Level {
	if i := levelIndex(l.ID); i >= 0 && i+1 < len(Levels) {
		return Levels[i+1]
	}
	return l
}

func levelIndex(id string) int {
	return slices.IndexFunc(Levels, func(l Level) bool { return l.ID == id })
}

// Custom turns the wishes of a player into a valid level.
func Custom(wish Level) (Level, bool) {
	l := Level{
		ID: CustomID, Hurry: wish.Hurry, Split: wish.Split,
		Modules:  min(max(wish.Modules, 1), maxModules),
		Seconds:  min(max(wish.Seconds, minSeconds), maxSeconds),
		Glitches: min(max(wish.Glitches, 0), maxGlitches),
		Needies:  min(max(wish.Needies, 0), len(needyKinds)),
		Strikes:  min(max(wish.Strikes, 1), maxStrikes),
		Grade:    min(max(wish.Grade, 1), maxGrade),
		Manual:   Guided,
	}
	if wish.Manual == Bare || wish.Manual == Blind {
		l.Manual = wish.Manual
	}
	for _, k := range Kinds {
		if slices.Contains(wish.Kinds, k) {
			l.Kinds = append(l.Kinds, k)
		}
	}
	return l, len(l.Kinds) > 0
}

// draw picks the modules of a bomb. None repeats unless there are too few kinds.
func (l Level) draw(rng *rand.Rand) []Kind {
	kinds := sample(rng, l.Fresh, min(len(l.Fresh), (l.Modules+1)/2))
	for _, k := range sample(rng, l.Kinds, len(l.Kinds)) {
		if !slices.Contains(kinds, k) {
			kinds = append(kinds, k)
		}
	}
	for len(kinds) < l.Modules {
		kinds = append(kinds, sample(rng, l.Kinds, len(l.Kinds))...)
	}
	return sample(rng, kinds[:l.Modules], l.Modules)
}
