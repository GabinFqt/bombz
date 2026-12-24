package game

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// Edgework is what is written on the sides of the bomb. Some rules need it, so
// that the defuser has to turn the bomb around.
type Edgework struct {
	Serial    string `json:"serial"`
	Batteries int    `json:"batteries"`
	Light     bool   `json:"light"`
}

func newEdgework(rng *rand.Rand) Edgework {
	const letters = "ABCDEFGHJKLMNPRSTUVWXYZ" // no I, O or Q: too close to 1 and 0
	letter := func() byte { return letters[rng.IntN(len(letters))] }
	return Edgework{
		Serial:    fmt.Sprintf("%c%d-%c%d%d", letter(), rng.IntN(10), letter(), rng.IntN(10), rng.IntN(10)),
		Batteries: rng.IntN(5),
		Light:     rng.IntN(2) == 0,
	}
}

// SerialEven reports whether the last digit of the serial number is even.
func (e Edgework) SerialEven() bool { return (e.Serial[len(e.Serial)-1]-'0')%2 == 0 }

// EdgeTest is a condition on the edgework.
type EdgeTest string

const (
	EdgeNone          EdgeTest = ""
	EdgeManyBatteries EdgeTest = "manyBatteries" // more than 2
	EdgeFewBatteries  EdgeTest = "fewBatteries"  // 2 or fewer
	EdgeSerialEven    EdgeTest = "serialEven"
	EdgeSerialOdd     EdgeTest = "serialOdd"
	EdgeLightOn       EdgeTest = "lightOn"
	EdgeLightOff      EdgeTest = "lightOff"
)

// edgeFamilies are the tests by what they look at. Exactly one test of each holds.
var edgeFamilies = [][]EdgeTest{
	{EdgeManyBatteries, EdgeFewBatteries}, {EdgeSerialEven, EdgeSerialOdd}, {EdgeLightOn, EdgeLightOff},
}

var edgeTests = slices.Concat(edgeFamilies...)

func (t EdgeTest) matches(e Edgework) bool {
	switch t {
	case EdgeManyBatteries:
		return e.Batteries > 2
	case EdgeFewBatteries:
		return e.Batteries <= 2
	case EdgeSerialEven:
		return e.SerialEven()
	case EdgeSerialOdd:
		return !e.SerialEven()
	case EdgeLightOn:
		return e.Light
	case EdgeLightOff:
		return !e.Light
	}
	return true
}
