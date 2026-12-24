package game

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
)

// Face describes a little monster. The web client draws it.
type Face struct {
	Eyes  int    `json:"eyes"`
	Top   string `json:"top"`
	Mouth string `json:"mouth"`
	Skin  string `json:"skin"`
	Extra string `json:"extra"`
}

var (
	faceEyes   = []int{1, 2, 3}
	faceTops   = []string{"horns", "hat", "hair", "antennae"}
	faceMouths = []string{"smile", "sad", "teeth", "tongue"}
	faceSkins  = []string{"plain", "spots", "stripes"}
	faceExtras = []string{"none", "monocle", "scar", "tie"} // always none on easy bombs
	// faceColors are only seen by the defuser: they lead nowhere.
	faceColors = []string{"green", "purple", "orange", "pink"}

	suspectNames = []string{"Groumpf", "Zigouille", "Mordicus", "Patapouf", "Gluon", "Bigorno", "Croquette", "Tartiflard",
		"Chouquette", "Pistache", "Moustik", "Grizouille", "Bernique", "Ploucard", "Raclette", "Zébulon", "Grumeau", "Zigoto", "Patachon", "Croqueton"}
)

type Suspect struct {
	Name string `json:"name"`
	Code string `json:"code"`
	Face Face   `json:"face"`
}

// SuspectPage is a gallery of look-alikes: each feature takes only two values
// in it, so all of them have to be described.
type SuspectPage struct {
	Suspects []Suspect `json:"suspects"`
}

func newSuspectPage(rng *rand.Rand, g Grade) SuspectPage {
	count, looks, extras := g.of(12, 16, 20), g.of(16, 32, 32), sample(rng, faceExtras, 2)
	if g == 1 {
		extras = []string{"none"}
	}
	eyes, tops := sample(rng, faceEyes, 2), sample(rng, faceTops, 2)
	mouths, skins := sample(rng, faceMouths, 2), sample(rng, faceSkins, 2)
	names, codes := sample(rng, suspectNames, count), suspectCodes(rng, g)
	var p SuspectPage
	for i, n := range rng.Perm(looks)[:count] { // each bit of n picks a feature
		p.Suspects = append(p.Suspects, Suspect{
			Name: names[i], Code: codes[i],
			Face: Face{Eyes: eyes[n&1], Top: tops[n>>1&1], Mouth: mouths[n>>2&1], Skin: skins[n>>3&1], Extra: extras[n>>4&1]},
		})
	}
	return p
}

// suspectCodes are made of only three digits on harder bombs, to sound the same.
func suspectCodes(rng *rand.Rand, g Grade) (out []string) {
	if g == 1 {
		for _, n := range rng.Perm(900) {
			out = append(out, fmt.Sprint(100+n))
		}
		return out
	}
	d := rng.Perm(10)
	for _, n := range rng.Perm(27) {
		out = append(out, fmt.Sprintf("%d%d%d", d[n%3], d[n/3%3], d[n/9]))
	}
	return out
}

type suspectModule struct {
	suspect Suspect
	color   string
}

func newSuspect(page SuspectPage, rng *rand.Rand) *suspectModule {
	return &suspectModule{pick(rng, page.Suspects), pick(rng, faceColors)}
}

func (m *suspectModule) Kind() Kind { return KindSuspect }

func (m *suspectModule) View() any { return map[string]any{"face": m.suspect.Face, "color": m.color} }

func (m *suspectModule) Answer() any {
	return map[string]any{"name": m.suspect.Name, "code": m.suspect.Code}
}

func (m *suspectModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Code string }
	if json.Unmarshal(action, &a) != nil || len(a.Code) != len(m.suspect.Code) {
		return Ignored
	}
	if a.Code != m.suspect.Code {
		return Strike
	}
	return Solved
}
