package game

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// expert is a second, independent reading of the manual: it only sees what the
// players see, decoded from the JSON that the server sends them.
type expert struct {
	t    *testing.T
	b    *Bomb
	edge Edgework
}

func recode[T any](t *testing.T, v any) (out T) {
	t.Helper()
	data, err := json.Marshal(v)
	if err == nil {
		err = json.Unmarshal(data, &out)
	}
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (e expert) edgeOK(test string) bool {
	last := int(e.edge.Serial[len(e.edge.Serial)-1] - '0')
	return map[string]bool{
		"": true, "manyBatteries": e.edge.Batteries >= 3, "fewBatteries": e.edge.Batteries < 3,
		"serialEven": last%2 == 0, "serialOdd": last%2 == 1, "lightOn": e.edge.Light, "lightOff": !e.edge.Light,
	}[test]
}

// solve defuses a slot by the book and returns the time at the end.
func (e expert) solve(slot int, now time.Time) time.Time {
	m := e.b.Slots[slot].Module
	act := func(format string, args ...any) Result {
		return e.b.Act(slot, json.RawMessage(fmt.Sprintf(format, args...)), now)
	}
	page := e.b.Manual.Page(m.Kind())
	switch m.Kind() {
	case KindWires:
		v := recode[struct{ Colors []string }](e.t, m.View())
		rules := recode[map[string][]struct {
			Test, Color, Edge, CutColor string
			Cut                         int
		}](e.t, page)[fmt.Sprint(len(v.Colors))]
		for _, r := range rules {
			n := strings.Count(strings.Join(v.Colors, " ")+" ", r.Color+" ")
			ok := map[string]bool{"none": n == 0, "many": n > 1, "first": v.Colors[0] == r.Color,
				"last": v.Colors[len(v.Colors)-1] == r.Color, "else": true}[r.Test]
			if !ok || !e.edgeOK(r.Edge) {
				continue
			}
			wire := r.Cut - 1
			if r.Cut == 0 {
				wire = len(v.Colors) - 1
				for r.CutColor != "" && v.Colors[wire] != r.CutColor {
					wire--
				}
			}
			act(`{"wire":%d}`, wire)
			return now
		}
	case KindButton:
		v := recode[struct{ Label, Color string }](e.t, m.View())
		p := recode[struct {
			Rules []struct {
				Label, Color, Edge string
				Hold               bool
			}
			Release map[string]int
		}](e.t, page)
		for _, r := range p.Rules {
			if (r.Label != "" && r.Label != v.Label) || (r.Color != "" && r.Color != v.Color) || !e.edgeOK(r.Edge) {
				continue
			}
			act(`{"press":true}`)
			strip := recode[struct{ Strip string }](e.t, m.View()).Strip
			now = now.Add(100 * time.Millisecond)
			if r.Hold {
				now = now.Add(time.Second)
				for !e.b.Clock.Shows(p.Release[strip], now) {
					now = now.Add(100 * time.Millisecond)
				}
			}
			act(`{"press":false}`)
			return now
		}
	case KindGlyphs:
		keys := recode[struct{ Keys []string }](e.t, m.View()).Keys
		p := recode[struct {
			Columns    [][]string
			DownIfEven bool
		}](e.t, page)
		found := 0
		for _, col := range p.Columns {
			var order []int
			for _, g := range col {
				if i := slices.Index(keys, g); i >= 0 {
					order = append(order, i)
				}
			}
			if len(order) < len(keys) {
				continue
			}
			found++
			if e.edgeOK("serialEven") != p.DownIfEven {
				slices.Reverse(order)
			}
			for _, i := range order {
				act(`{"key":%d}`, i)
			}
		}
		if found != 1 {
			e.t.Fatalf("%d columns contain %v, want 1", found, keys)
		}
	case KindMixup:
		type view struct {
			Screen       string
			Keys         []string
			Done, Rounds int
		}
		entries := recode[struct {
			Entries []struct {
				Screen string
				Order  []string
			}
		}](e.t, page).Entries
		for v := recode[view](e.t, m.View()); v.Done < v.Rounds; {
			for _, entry := range entries {
				if entry.Screen != v.Screen {
					continue
				}
				i := slices.IndexFunc(entry.Order, func(w string) bool { return slices.Contains(v.Keys, w) })
				if i < 0 {
					e.t.Fatalf("no key of %v is in %v", v.Keys, entry.Order)
				}
				act(`{"round":%d,"key":%q}`, v.Done, entry.Order[i])
			}
			next := recode[view](e.t, m.View())
			if next.Done != v.Done+1 {
				e.t.Fatalf("screen %q, keys %v: the manual is wrong", v.Screen, v.Keys)
			}
			v = next
		}
	case KindMaze:
		type mark struct {
			Glyph string
			Cell  int
		}
		v := recode[struct {
			Size, Pawn, Exit int
			Marks            []mark
		}](e.t, m.View())
		p := recode[struct {
			Plans []struct {
				East, South []bool
				Marks       []mark
			}
		}](e.t, page)
		for _, plan := range p.Plans {
			if !slices.Equal(plan.Marks, v.Marks) {
				continue
			}
			// Flood from the exit, then walk downhill.
			far := map[int]int{v.Exit: 0}
			open := func(c int) map[string]int {
				out := map[string]int{}
				if c%v.Size < v.Size-1 && !plan.East[c] {
					out["right"] = c + 1
				}
				if c%v.Size > 0 && !plan.East[c-1] {
					out["left"] = c - 1
				}
				if c/v.Size < v.Size-1 && !plan.South[c] {
					out["down"] = c + v.Size
				}
				if c/v.Size > 0 && !plan.South[c-v.Size] {
					out["up"] = c - v.Size
				}
				return out
			}
			for queue := []int{v.Exit}; len(queue) > 0; queue = queue[1:] {
				for _, n := range open(queue[0]) {
					if _, seen := far[n]; !seen {
						far[n] = far[queue[0]] + 1
						queue = append(queue, n)
					}
				}
			}
			for at := v.Pawn; at != v.Exit; {
				for d, n := range open(at) {
					if far[n] < far[at] {
						act(`{"move":%q}`, d)
						at = n
						break
					}
				}
			}
		}
	case KindSuspect:
		face := recode[struct{ Face Face }](e.t, m.View()).Face
		var codes []string
		for _, s := range recode[SuspectPage](e.t, page).Suspects {
			if s.Face == face {
				codes = append(codes, s.Code)
			}
		}
		if len(codes) != 1 {
			e.t.Fatalf("%d suspects look like %+v, want 1", len(codes), face)
		}
		act(`{"code":%q}`, codes[0])
	case KindDisco:
		for range 3 {
			for _, c := range recode[struct{ Flashes []string }](e.t, m.View()).Flashes {
				act(`{"color":%q}`, recode[DiscoPage](e.t, page).Tables[e.b.Strikes][c])
			}
		}
	case KindSafe:
		glyph := recode[struct{ Glyph Glyph }](e.t, m.View()).Glyph
		p := recode[SafePage](e.t, page)
		for _, row := range p.Rows {
			for i, n := range row.Numbers {
				turn := []string{"right", "left", "right", "left"}[i:]
				if e.edgeOK("serialEven") == p.LeftIfEven {
					turn = turn[1:]
				}
				if row.Glyph == glyph {
					act(`{"turn":%q,"number":%d}`, turn[0], n)
				}
			}
		}
	case KindMoles:
		hit := recode[MolesPage](e.t, page).Hit
		for i, mole := range recode[struct{ Moles []struct{ Hat string } }](e.t, m.View()).Moles {
			if slices.Contains(hit, mole.Hat) {
				act(`{"mole":%d}`, i)
			}
		}
	case KindScale:
		kilos := map[string]int{}
		for _, w := range recode[ScalePage](e.t, page).Weights {
			kilos[w.Name] = w.Kilos
		}
		v := recode[struct{ Left, Choices []string }](e.t, m.View())
		for set := 1; set < 1<<len(v.Choices); set++ {
			total, objects := -kilos[v.Left[0]]-kilos[v.Left[1]], []string{}
			for i, name := range v.Choices {
				if set>>i&1 == 1 {
					total, objects = total+kilos[name], append(objects, name)
				}
			}
			if total == 0 {
				data, _ := json.Marshal(objects)
				act(`{"objects":%s}`, data)
				break
			}
		}
	case KindWeather:
		city := recode[struct{ City string }](e.t, m.View()).City
		for _, c := range recode[WeatherPage](e.t, page).Cities {
			if c.Name == city {
				act(`{"icons":[%q,%q,%q]}`, c.Times[0].Icon, c.Times[1].Icon, c.Times[2].Icon)
			}
		}
	case KindPizza:
		f, p := recode[struct{ Face Face }](e.t, m.View()).Face, recode[PizzaPage](e.t, page)
		act(`{"slices":[%q,%q,%q,%q]}`, p.Eyes[fmt.Sprint(f.Eyes)], p.Top[f.Top], p.Mouth[f.Mouth], p.Skin[f.Skin])
	case KindPhone:
		numbers := map[string]string{}
		for _, c := range recode[PhonePage](e.t, page).Callers {
			numbers[c.Name] = c.Number
		}
		for call := range 3 {
			caller := recode[struct{ Caller string }](e.t, m.View()).Caller
			if numbers[caller] != "" {
				act(`{"call":%d,"pick":"answer"}`, call)
				act(`{"number":%q}`, numbers[caller])
				break
			}
			act(`{"call":%d,"pick":"reject"}`, call)
		}
	case KindPipes:
		v := recode[struct {
			Valve   string
			Inlet   int
			Outlets []Glyph
			Tiles   []string
		}](e.t, m.View())
		for _, r := range recode[PipesPage](e.t, page).Routes {
			if r.Color != v.Valve {
				continue
			}
			goal := r.Odd
			if e.edgeOK("serialEven") {
				goal = r.Even
			}
			turns := make([]int, 16)
			// Walk with (dx, dy), turning at bends, until out by the right outlet.
			var walk func(x, y, dx, dy int, seen [16]bool) bool
			walk = func(x, y, dx, dy int, seen [16]bool) bool {
				if x == 4 {
					return v.Outlets[y] == goal
				}
				if x < 0 || y < 0 || y > 3 || seen[y*4+x] {
					return false
				}
				seen[y*4+x] = true
				if v.Tiles[y*4+x] == "straight" {
					turns[y*4+x] = dx & 1
					return walk(x+dx, y+dy, dx, dy, seen)
				}
				for _, s := range []int{1, -1} {
					nx, ny := s*dy, s*dx
					// The bend joins the side we come from and the side we leave by.
					turns[y*4+x] = map[[2]int]int{{1, -1}: 0, {1, 1}: 1, {-1, 1}: 2, {-1, -1}: 3}[[2]int{nx - dx, ny - dy}]
					if walk(x+nx, y+ny, nx, ny, seen) {
						return true
					}
				}
				return false
			}
			if !walk(0, v.Inlet, 1, 0, [16]bool{}) {
				e.t.Fatalf("no way to %s", goal)
			}
			data, _ := json.Marshal(turns)
			act(`{"turns":%s}`, data)
		}
	case KindMorse:
		p, code := recode[MorsePage](e.t, page), ""
		for _, signal := range recode[struct{ Signals [][]bool }](e.t, m.View()).Signals {
			for _, c := range p.Codes {
				if !slices.Equal(c.Signal, signal) {
					continue
				}
				if digit := fmt.Sprint(c.Digit); e.edgeOK(string(p.Backwards)) {
					code = digit + code
				} else {
					code += digit
				}
			}
		}
		act(`{"code":%q}`, code)
	case KindTwister:
		for round := range 3 {
			text := recode[struct{ Text string }](e.t, m.View()).Text
			for _, p := range recode[TwisterPage](e.t, page).Phrases {
				if p.Text == text {
					act(`{"round":%d,"word":%q}`, round, p.Word)
					break
				}
			}
		}
	case KindRelay:
		p := recode[RelayPage](e.t, page)
		for round := range 2 {
			glyph := recode[struct{ Glyph Glyph }](e.t, m.View()).Glyph
			for _, c := range p.Codes {
				for _, pattern := range p.Patterns {
					if c.Glyph != glyph || pattern.Name != c.Name {
						continue
					}
					for i := range pattern.Up {
						if e.edgeOK(string(p.Invert)) {
							pattern.Up[i] = !pattern.Up[i]
						}
					}
					up, _ := json.Marshal(pattern.Up)
					act(`{"round":%d,"up":%s}`, round, up)
				}
			}
		}
	case KindCocktail:
		name := recode[struct{ Name string }](e.t, m.View()).Name
		p := recode[CocktailPage](e.t, page)
		for _, r := range p.Recipes {
			for _, pour := range r.Pours {
				if pour.Bottle == p.Missing && e.edgeOK(string(p.Edge)) {
					pour.Bottle = p.Instead
				}
				if r.Name == name {
					act(`{"bottle":%q,"level":%d}`, pour.Bottle, pour.Level)
				}
			}
		}
	}
	return now
}

// The old game had bombs that struck players who followed the manual.
func TestFollowingTheManualAlwaysDefuses(t *testing.T) {
	for seed := range uint64(5000) {
		b := NewBomb(seed, Levels[seed%uint64(len(Levels))], t0)
		e, now := expert{t, b, b.Edgework}, t0
		for i, s := range b.Slots {
			if now = e.solve(i, now); !s.Solved || b.Strikes > 0 {
				t.Fatalf("seed %d: %s module: solved %v, strikes %d", seed, s.Module.Kind(), s.Solved, b.Strikes)
			}
		}
		if b.State != Defused {
			t.Fatalf("seed %d: state %s, want defused", seed, b.State)
		}
	}
}

func TestLevelsDrawTheirModules(t *testing.T) {
	for _, l := range Levels {
		for seed := range uint64(50) {
			b := NewBomb(seed, l, t0)
			kinds, fresh := b.Kinds(), 0
			for _, k := range kinds {
				if !slices.Contains(l.Kinds, k) {
					t.Fatalf("%s: a %s module does not belong there", l.ID, k)
				}
				if slices.Contains(l.Fresh, k) {
					fresh++
				}
			}
			if len(kinds) != l.Modules || len(b.Glitches) != l.Glitches || fresh < min(len(l.Fresh), (l.Modules+1)/2) {
				t.Fatalf("%s: %d kinds, %d of them new, %d glitches", l.ID, len(kinds), fresh, len(b.Glitches))
			}
		}
	}
}

func TestCustomLevelsAreMadeValid(t *testing.T) {
	l, ok := Custom(Level{Modules: 99, Seconds: -5, Glitches: 50, Kinds: []Kind{"nope", KindWires, KindWires}})
	if !ok || l.ID != CustomID || l.Modules != 6 || l.Seconds != 60 || l.Glitches != 4 || len(l.Kinds) != 1 {
		t.Fatalf("got %+v", l)
	}
	if got := len(NewBomb(1, l, t0).Slots); got != 6 {
		t.Errorf("%d modules, want 6 of the only kind", got)
	}
	if _, ok := Custom(Level{Kinds: []Kind{"nope"}}); ok {
		t.Error("a level without modules was accepted")
	}
}

func TestTheDailyBombIsTheSameForEverybody(t *testing.T) {
	see := func(now time.Time) string {
		l, seed := Daily(now)
		b := NewBomb(seed, l, now)
		out := fmt.Sprintf("%+v %+v", b.Edgework, b.Glitches)
		for _, s := range b.Slots {
			view, _ := json.Marshal(s.Module.View())
			page, _ := json.Marshal(b.Manual.Page(s.Module.Kind()))
			out += string(view) + string(page)
		}
		return out
	}
	if see(t0) != see(t0.Add(23*time.Hour)) {
		t.Error("the bomb changed during the day")
	}
	if see(t0) == see(t0.Add(24*time.Hour)) {
		t.Error("the bomb did not change on the next day")
	}
}

func TestTwoHalvesMakeAPage(t *testing.T) {
	m := NewBomb(1, Levels[0], t0).Manual
	size := func(v any) int {
		data, _ := json.Marshal(v)
		return len(data)
	}
	for _, k := range Kinds {
		a, b, whole := m.Half(k, 1), m.Half(k, 2), size(m.Page(k))
		if a == nil {
			continue
		}
		if size(a) >= whole || size(b) >= whole || size(a)+size(b) < whole {
			t.Errorf("%s: halves of %d and %d bytes for a page of %d", k, size(a), size(b), whole)
		}
	}
}

func TestThreeStrikesExplode(t *testing.T) {
	b := NewBomb(1, Level{Modules: 6, Seconds: 300, Kinds: Kinds}, t0)
	b.Slots = []*Slot{{Module: &wiresModule{colors: make([]WireColor, 5), cut: make([]bool, 5), answer: 4}}}
	for i := range 3 {
		if r := b.Act(0, json.RawMessage(fmt.Sprintf(`{"wire":%d}`, i)), t0); r != Strike {
			t.Fatalf("wire %d: result %v, want a strike", i, r)
		}
		if r := b.Act(0, json.RawMessage(fmt.Sprintf(`{"wire":%d}`, i)), t0); r != Ignored {
			t.Fatalf("cutting wire %d again must be ignored, got %v", i, r)
		}
	}
	if b.State != Exploded || b.Fatal != 0 {
		t.Fatalf("state %s, fatal %d", b.State, b.Fatal)
	}
}

func TestClockSpeedsUpAndRunsOut(t *testing.T) {
	c := newClock(t0, time.Minute)
	c.setRate(t0.Add(20*time.Second), 2)
	if got := c.Left(t0.Add(30 * time.Second)); got != 20*time.Second {
		t.Errorf("left %v, want 20s", got)
	}
	if got := c.Until(t0.Add(30 * time.Second)); got != 10*time.Second {
		t.Errorf("until %v, want 10s", got)
	}
	b := NewBomb(1, Levels[0], t0)
	b.Tick(t0.Add(time.Duration(Levels[0].Seconds) * time.Second))
	if b.State != Exploded || b.Fatal != -1 {
		t.Errorf("state %s, fatal %d after the time limit", b.State, b.Fatal)
	}
}

func TestButtonJudgesTheHold(t *testing.T) {
	press, release := json.RawMessage(`{"press":true}`), json.RawMessage(`{"press":false}`)
	// 4:58 after two seconds, 4:57 after three
	for _, c := range []struct {
		name string
		m    buttonModule
		held time.Duration
		want Result
	}{
		{"tap", buttonModule{}, 200 * time.Millisecond, Solved},
		{"held instead of tapped", buttonModule{}, 2 * time.Second, Strike},
		{"right digit", buttonModule{hold: true, digit: 8}, 2 * time.Second, Solved},
		{"digit that has just gone", buttonModule{hold: true, digit: 8}, 3*time.Second + 200*time.Millisecond, Solved},
		{"digit gone for good", buttonModule{hold: true, digit: 8}, 3*time.Second + 500*time.Millisecond, Strike},
		{"wrong digit", buttonModule{hold: true, digit: 1}, 2 * time.Second, Strike},
		{"tapped instead of held", buttonModule{hold: true, digit: 5}, 200 * time.Millisecond, Strike},
	} {
		clock := newClock(t0, 5*time.Minute)
		c.m.Act(press, Context{Now: t0, Clock: clock})
		if got := c.m.Act(release, Context{Now: t0.Add(c.held), Clock: clock}); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestMalformedActionsAreIgnored(t *testing.T) {
	b := NewBomb(3, Level{Modules: len(Kinds), Seconds: 60, Kinds: Kinds}, t0)
	for i := range b.Slots {
		for _, a := range []string{``, `null`, `{}`, `[]`, `{"wire":-1}`, `{"wire":99}`, `{"key":-1}`, `{"key":9}`, `{"round":0,"key":"NOPE"}`, `{"press":false}`,
			`{"move":"nowhere"}`, `{"code":"12"}`, `{"color":"pink"}`, `{"restart":true}`, `{"turn":"left"}`, `{"turn":"up","number":1}`,
			`{"turn":"left","number":12}`, `{"bottle":"beer","level":3}`, `{"bottle":"mint"}`, `{"bottle":"mint","level":11}`, `{"round":0,"up":[true]}`, `{"mole":8}`, `{"objects":["LUNE"]}`,
			`{"icons":["sun"]}`, `{"slices":["olive","olive","olive","glue"]}`, `{"number":"1234"}`, `{"call":0,"pick":"eat"}`, `{"turns":[0]}`,
			`{"turns":[9,9,9,9,9,9,9,9,9,9,9,9,9,9,9,9]}`, `{"round":0,"word":"NOPE"}`} {
			if r := b.Act(i, json.RawMessage(a), t0); r != Ignored {
				t.Errorf("slot %d, action %q: %v, want ignored", i, a, r)
			}
		}
	}
	b.Act(-1, nil, t0)
	b.Act(99, nil, t0)
}

func TestMixupDoubleTapDoesNotPlayTheNextRound(t *testing.T) {
	m := &mixupModule{rounds: []mixupRound{
		{"VERT", []string{"VER", "OUI"}, "VER"},
		{"", []string{"VER", "OUI"}, "OUI"},
	}}
	tap := json.RawMessage(`{"round":0,"key":"VER"}`)
	for i, want := range []Result{Progress, Ignored} {
		if got := m.Act(tap, Context{}); got != want {
			t.Errorf("tap %d: %v, want %v", i+1, got, want)
		}
	}
	if got := m.Act(json.RawMessage(`{"round":1,"key":"VER"}`), Context{}); got != Strike {
		t.Errorf("wrong key: %v, want a strike", got)
	}
}

func TestDiscoTranslationFollowsTheStrikes(t *testing.T) {
	m := &discoModule{flashes: []string{"red", "red", "red", "red"}, page: DiscoPage{Tables: []map[string]string{
		{"red": "blue"}, {"red": "white"}, {"red": "yellow"},
	}}}
	for i, c := range []struct {
		color   string
		strikes int
		want    Result
	}{{"blue", 0, Progress}, {"red", 0, Strike}, {"blue", 1, Strike}, {"yellow", 2, Progress}, {"yellow", 2, Progress}} {
		if got := m.Act(json.RawMessage(fmt.Sprintf(`{"color":%q}`, c.color)), Context{Strikes: c.strikes}); got != c.want {
			t.Fatalf("press %d: %v, want %v", i+1, got, c.want)
		}
	}
	if m.done != 1 {
		t.Errorf("%d rounds done, want 1", m.done)
	}
}

func TestMazeWallsStrikeOnceAndShow(t *testing.T) {
	bumps := 0
	for seed := range uint64(20) {
		rng := rand.New(rand.NewPCG(seed, 0))
		m := newMaze(newMazePage(rng), rng)
		start := m.pawn
		for _, d := range directions {
			if _, ok := step(start, d); !ok || !*m.plan.wall(start, d) {
				continue
			}
			for i, want := range []Result{Strike, Ignored} {
				if got := m.Act(json.RawMessage(fmt.Sprintf(`{"move":%q}`, d)), Context{}); got != want || m.pawn != start {
					t.Errorf("seed %d, %s, try %d: %v, want %v without moving", seed, d, i+1, got, want)
				}
			}
		}
		bumps += len(m.bumps)
	}
	if bumps == 0 {
		t.Error("no wall was tried")
	}
}
