package game

import "math/rand/v2"

// Grade is how hard the modules of a bomb are, from 1 to 3.
type Grade int

const maxGrade Grade = 3

// of picks the setting that goes with the grade.
func (g Grade) of(one, two, three int) int { return [...]int{one, two, three}[g-1] }

// ManualStyle is how much the manual helps its readers.
type ManualStyle string

const (
	Guided ManualStyle = "guided" // with advice on what to ask, and in which order
	Bare   ManualStyle = "bare"   // only the rules
	Blind  ManualStyle = "blind"  // pages have no name, some are useless, and notes are apart
)

// Effect is what a note changes in the rules.
type Effect string

const (
	Backwards Effect = "backwards" // from the last one to the first one
	Invert    Effect = "invert"    // do the opposite
	Swap      Effect = "swap"      // To replaces From
	Heavier   Effect = "heavier"   // From weighs more Kilos
)

// Note is an exception to the rules of a page, if Edge holds.
type Note struct {
	Edge   EdgeTest `json:"edge"`
	Effect Effect   `json:"effect"`
	From   string   `json:"from,omitempty"`
	To     string   `json:"to,omitempty"`
	Kilos  int      `json:"kilos,omitempty"`
}

// noted is embedded by the pages that have notes. These are not part of the
// JSON of the page: they may end up in the hands of another expert.
type noted struct{ all []Note }

func (n noted) notes() []Note { return n.all }

// annotate gives each note its own condition: none implies another.
func annotate(rng *rand.Rand, notes ...Note) noted {
	for i, family := range sample(rng, edgeFamilies, len(notes)) {
		notes[i].Edge = pick(rng, family)
	}
	return noted{notes}
}

// holds tells whether a note with that effect is to be followed.
func (n noted) holds(effect Effect, edge Edgework) bool {
	for _, note := range n.all {
		if note.Effect == effect && note.Edge.matches(edge) {
			return true
		}
	}
	return false
}

// swapped returns what replaces something, or itself.
func (n noted) swapped(from string, edge Edgework) string {
	for _, note := range n.all {
		if note.Effect == Swap && note.From == from && note.Edge.matches(edge) {
			return note.To
		}
	}
	return from
}

// swaps makes n notes about different things of a list.
func swaps(rng *rand.Rand, things []string, n int) (out []Note) {
	two := sample(rng, things, 2*n)
	for i := range n {
		out = append(out, Note{Effect: Swap, From: two[2*i], To: two[2*i+1]})
	}
	return out
}
