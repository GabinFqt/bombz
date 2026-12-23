package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
)

const weatherCities, weatherTimes, weatherPhrases = 6, 3, 2

var (
	weatherIcons = []string{"sun", "cloud", "rain", "storm", "snow", "wind"}
	cityNames    = []string{"TROU-LES-BAINS", "TROU-LES-PINS", "BOUM-SUR-MER", "BOUM-SUR-MÈRE", "PLOUC-LES-OIES", "PLOUC-LES-BOIS",
		"SAINT-GLINGLIN", "SAINT-GLANDU", "MOUILLE-SUR-LOIRE", "ROUILLE-SUR-LOIRE"}
)

// Forecast is said to experts in a roundabout way: the client words it.
type Forecast struct {
	Icon   string `json:"icon"`
	Phrase int    `json:"phrase"`
}

type CityForecast struct {
	Name  string     `json:"name"`
	Times []Forecast `json:"times"` // morning, noon, evening
}

type WeatherPage struct {
	Cities []CityForecast `json:"cities"`
}

func newWeatherPage(rng *rand.Rand) WeatherPage {
	var p WeatherPage
	for _, name := range sample(rng, cityNames, weatherCities) {
		city := CityForecast{Name: name}
		for _, icon := range sample(rng, weatherIcons, weatherTimes) {
			city.Times = append(city.Times, Forecast{icon, rng.IntN(weatherPhrases)})
		}
		p.Cities = append(p.Cities, city)
	}
	return p
}

type weatherModule struct {
	city  string
	icons []string
}

func newWeather(page WeatherPage, rng *rand.Rand) *weatherModule {
	city := pick(rng, page.Cities)
	m := &weatherModule{city: city.Name}
	for _, f := range city.Times {
		m.icons = append(m.icons, f.Icon)
	}
	return m
}

func (m *weatherModule) Kind() Kind { return KindWeather }

func (m *weatherModule) View() any { return map[string]any{"city": m.city} }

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
