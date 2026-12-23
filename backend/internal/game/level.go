package game

import (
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

	maxModules  = 6
	maxGlitches = 4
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
var Levels = []Level{
	{ID: "1-1", Modules: 1, Seconds: 180, Kinds: easyKinds},
	{ID: "1-2", Modules: 2, Seconds: 240, Kinds: easyKinds},
	{ID: "1-3", Modules: 3, Seconds: 300, Kinds: easyKinds},

	{ID: "2-1", Modules: 3, Seconds: 330, Kinds: join(easyKinds, mediumKinds), Fresh: mediumKinds},
	{ID: "2-2", Modules: 4, Seconds: 390, Kinds: join(easyKinds, mediumKinds), Fresh: mediumKinds},
	{ID: "2-3", Modules: 4, Seconds: 330, Kinds: join(easyKinds, mediumKinds), Fresh: mediumKinds},

	{ID: "3-1", Modules: 4, Seconds: 390, Kinds: Kinds, Fresh: hardKinds},
	{ID: "3-2", Modules: 5, Seconds: 420, Kinds: Kinds, Fresh: hardKinds},
	{ID: "3-3", Modules: 5, Seconds: 360, Kinds: Kinds, Fresh: hardKinds},

	{ID: "4-1", Modules: 4, Seconds: 390, Kinds: Kinds, Glitches: 1},
	{ID: "4-2", Modules: 5, Seconds: 420, Kinds: Kinds, Glitches: 2},
	{ID: "4-3", Modules: 5, Seconds: 390, Kinds: Kinds, Glitches: 3},

	{ID: "5-1", Modules: 5, Seconds: 390, Kinds: join(mediumKinds, hardKinds), Glitches: 2, Split: true, Hurry: true},
	{ID: "5-2", Modules: 6, Seconds: 420, Kinds: join(mediumKinds, hardKinds), Glitches: 3, Split: true, Hurry: true},
	{ID: "5-3", Modules: 6, Seconds: 360, Kinds: join(mediumKinds, hardKinds), Glitches: 4, Split: true, Hurry: true},
}

func join(baskets ...[]Kind) []Kind { return slices.Concat(baskets...) }

// Daily returns the bomb of the day and its seed: everybody gets the same one.
func Daily(now time.Time) (Level, uint64) {
	day := now.UTC()
	seed := uint64(day.Year()*10000 + int(day.Month())*100 + day.Day())
	return Level{ID: DailyID, Modules: 4, Seconds: 360, Glitches: 1, Kinds: Kinds, Date: day.Format(time.DateOnly)}, seed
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
