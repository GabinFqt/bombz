package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

var (
	weatherIcons = []string{"sun", "cloud", "rain", "storm", "snow", "wind"}
	cityNames    = []string{"TROU-LES-BAINS", "TROU-LES-PINS", "BOUM-SUR-MER", "BOUM-SUR-MÈRE", "PLOUC-LES-OIES", "PLOUC-LES-BOIS",
		"SAINT-GLINGLIN", "SAINT-GLANDU", "MOUILLE-SUR-LOIRE", "ROUILLE-SUR-LOIRE"}
)

// Forecast is said to experts in a roundabout way: the client words it. The
// phrases of harder bombs are more far-fetched.
type Forecast struct {
	Icon   string `json:"icon"`
	Phrase int    `json:"phrase"`
}

type CityForecast struct {
	Name  string     `json:"name"`
	Times []Forecast `json:"times"` // morning, noon, evening, and night on the hardest bombs
}

type WeatherPage struct {
	Cities []CityForecast `json:"cities"`
	noted
}

func newWeatherPage(rng *rand.Rand, g Grade) WeatherPage {
	var p WeatherPage
	if g == maxGrade {
		p.noted = annotate(rng, Note{Effect: Backwards})
	}
	for _, name := range sample(rng, cityNames, g.of(6, 8, 10)) {
		city := CityForecast{Name: name}
		for _, icon := range sample(rng, weatherIcons, g.of(3, 3, 4)) {
			city.Times = append(city.Times, Forecast{icon, g.of(0, 2, 2) + rng.IntN(2)})
		}
		p.Cities = append(p.Cities, city)
	}
	return p
}

type weatherModule struct {
	city  string
	icons []string
}

func newWeather(page WeatherPage, edge Edgework, rng *rand.Rand) *weatherModule {
	city := pick(rng, page.Cities)
	m := &weatherModule{city: city.Name}
	for _, f := range city.Times {
		m.icons = append(m.icons, f.Icon)
	}
	if page.holds(Backwards, edge) {
		slices.Reverse(m.icons)
	}
	return m
}

func (m *weatherModule) Kind() Kind { return KindWeather }

func (m *weatherModule) View() any { return map[string]any{"city": m.city, "times": len(m.icons)} }

func (m *weatherModule) Answer() any { return map[string]any{"icons": m.icons} }

func (m *weatherModule) Act(action json.RawMessage, _ Context) Result {
	var a struct{ Icons []string }
	if json.Unmarshal(action, &a) != nil {
		return Ignored
	}
	return judgeList(a.Icons, m.icons, weatherIcons)
}

// judgeList compares a full list of choices with the right one.
func judgeList(got, want, allowed []string) Result {
	if len(got) != len(want) || slices.ContainsFunc(got, func(s string) bool { return !slices.Contains(allowed, s) }) {
		return Ignored
	}
	if !slices.Equal(got, want) {
		return Strike
	}
	return Solved
}
