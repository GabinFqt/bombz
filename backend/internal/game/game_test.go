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

// note finds an exception that holds, in the page about a kind of module.
func (e expert) note(kind Kind, effect string, from ...string) (out struct {
	Edge, Effect, From, To string
	Kilos                  int
}, ok bool) {
	for _, n := range recode[[]struct {
		Edge, Effect, From, To string
		Kilos                  int
	}](e.t, e.b.Manual.Notes(kind)) {
		if n.Effect == effect && e.edgeOK(n.Edge) && (len(from) == 0 || n.From == from[0]) {
			return n, true
		}
	}
	return out, false
}

func (e expert) backwards(kind Kind) bool {
	_, ok := e.note(kind, "backwards")
	return ok
}

// swapped is what to use instead of something.
func (e expert) swapped(kind Kind, from string) string {
	if n, ok := e.note(kind, "swap", from); ok {
		return n.To
	}
	return from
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
			Test, Color, Also, AlsoColor, Edge, CutColor string
			Cut                                          int
		}](e.t, page)[fmt.Sprint(len(v.Colors))]
		for _, r := range rules {
			ok := func(test, color string) bool {
				n := strings.Count(strings.Join(v.Colors, " ")+" ", color+" ")
				return map[string]bool{"none": n == 0, "many": n > 1, "first": v.Colors[0] == color,
					"last": v.Colors[len(v.Colors)-1] == color, "else": true, "": true}[test]
			}
			if !ok(r.Test, r.Color) || !ok(r.Also, r.AlsoColor) || !e.edgeOK(r.Edge) {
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
		p := recode[struct {
			Rules []struct {
				Label, Color, Edge string
				Hold               bool
			}
			Edge    string
			Release []map[string]int
		}](e.t, page)
		release := p.Release[0]
		if !e.edgeOK(p.Edge) {
			release = p.Release[1]
		}
		rounds := recode[struct{ Rounds int }](e.t, m.View()).Rounds
		for range rounds {
			v := recode[struct{ Label, Color string }](e.t, m.View())
			for _, r := range p.Rules {
				if (r.Label != "" && r.Label != v.Label) || (r.Color != "" && r.Color != v.Color) || !e.edgeOK(r.Edge) {
					continue
				}
				act(`{"press":true}`)
				strip := recode[struct{ Strip string }](e.t, m.View()).Strip
				now = now.Add(100 * time.Millisecond)
				if r.Hold {
					now = now.Add(time.Second)
					for !e.b.Clock.Shows(release[strip], now) {
						now = now.Add(100 * time.Millisecond)
					}
				}
				act(`{"press":false}`)
				break
			}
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
		p := recode[struct {
			Tables  []map[string]string
			ByRound bool
		}](e.t, page)
		for round := range 3 {
			flashes, table := recode[struct{ Flashes []string }](e.t, m.View()).Flashes, p.Tables[e.b.Strikes]
			if p.ByRound {
				table = p.Tables[round]
			}
			if e.backwards(KindDisco) {
				slices.Reverse(flashes)
			}
			for _, c := range flashes {
				act(`{"color":%q}`, table[c])
			}
		}
	case KindSafe:
		glyph := recode[struct{ Glyph Glyph }](e.t, m.View()).Glyph
		p := recode[SafePage](e.t, page)
		for _, row := range p.Rows {
			if e.backwards(KindSafe) {
				slices.Reverse(row.Numbers)
			}
			for i, n := range row.Numbers {
				turn := []string{"right", "left", "right", "left", "right"}[i:]
				if e.edgeOK("serialEven") == p.LeftIfEven {
					turn = turn[1:]
				}
				if row.Glyph == glyph {
					act(`{"turn":%q,"number":%d}`, turn[0], n)
				}
			}
		}
	case KindMoles:
		_, invert := e.note(KindMoles, "invert")
		for i, mole := range recode[struct{ Moles []struct{ Outfit Outfit } }](e.t, m.View()).Moles {
			listed := slices.ContainsFunc(recode[MolesPage](e.t, page).Hit, func(o Outfit) bool { return slices.Equal(o, mole.Outfit) })
			if listed != invert {
				act(`{"mole":%d}`, i)
			}
		}
	case KindScale:
		kilos := map[string]int{}
		for _, w := range recode[ScalePage](e.t, page).Weights {
			kilos[w.Name] = w.Kilos
		}
		if n, ok := e.note(KindScale, "heavier"); ok {
			kilos[n.From] += n.Kilos
		}
		v := recode[struct{ Left, Choices []string }](e.t, m.View())
		for set := 1; set < 1<<len(v.Choices); set++ {
			total, objects := 0, []string{}
			for _, name := range v.Left {
				total -= kilos[name]
			}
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
			if c.Name != city {
				continue
			}
			if e.backwards(KindWeather) {
				slices.Reverse(c.Times)
			}
			var icons []string
			for _, f := range c.Times {
				icons = append(icons, f.Icon)
			}
			data, _ := json.Marshal(icons)
			act(`{"icons":%s}`, data)
		}
	case KindPizza:
		for round := range recode[struct{ Rounds int }](e.t, m.View()).Rounds {
			face := recode[struct{ Face map[string]any }](e.t, m.View()).Face
			var order []string
			for _, table := range recode[PizzaPage](e.t, page).Tables {
				order = append(order, e.swapped(KindPizza, table.Toppings[fmt.Sprint(face[table.Feature])]))
			}
			data, _ := json.Marshal(order)
			act(`{"round":%d,"slices":%s}`, round, data)
		}
	case KindPhone:
		numbers := map[string]string{}
		for _, c := range recode[PhonePage](e.t, page).Callers {
			digits := []byte(c.Number)
			if e.backwards(KindPhone) {
				slices.Reverse(digits)
			}
			numbers[c.Name] = string(digits)
		}
		for call := range 4 {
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
			Valves []struct {
				Color string
				Row   int
			}
			Outlets []Glyph
			Tiles   []string
		}](e.t, m.View())
		size, turns, seen := len(v.Outlets), make([]int, len(v.Tiles)), make([]bool, len(v.Tiles))
		goal := map[string]Glyph{}
		for _, r := range recode[PipesPage](e.t, page).Routes {
			if goal[r.Color] = r.Odd; e.edgeOK("serialEven") {
				goal[r.Color] = r.Even
			}
		}
		// Walk with (dx, dy), turning at bends, until out by the right outlet,
		// then start again from the next valve.
		var walk func(valve, x, y, dx, dy int) bool
		walk = func(valve, x, y, dx, dy int) bool {
			if x == size {
				if v.Outlets[y] != goal[v.Valves[valve].Color] {
					return false
				}
				return valve+1 == len(v.Valves) || walk(valve+1, 0, v.Valves[valve+1].Row, 1, 0)
			}
			if x < 0 || y < 0 || y == size || seen[y*size+x] {
				return false
			}
			cell := y*size + x
			seen[cell] = true
			if v.Tiles[cell] == "straight" {
				if turns[cell] = dx & 1; walk(valve, x+dx, y+dy, dx, dy) {
					return true
				}
			} else {
				for _, s := range []int{1, -1} {
					nx, ny := s*dy, s*dx
					// The bend joins the side we come from and the side we leave by.
					turns[cell] = map[[2]int]int{{1, -1}: 0, {1, 1}: 1, {-1, 1}: 2, {-1, -1}: 3}[[2]int{nx - dx, ny - dy}]
					if walk(valve, x+nx, y+ny, nx, ny) {
						return true
					}
				}
			}
			seen[cell] = false
			return false
		}
		if !walk(0, 0, v.Valves[0].Row, 1, 0) {
			e.t.Fatalf("no way to %v", goal)
		}
		data, _ := json.Marshal(turns)
		act(`{"turns":%s}`, data)
	case KindMorse:
		p, code := recode[MorsePage](e.t, page), ""
		for _, signal := range recode[struct{ Signals [][]bool }](e.t, m.View()).Signals {
			for _, c := range p.Codes {
				if !slices.Equal(c.Signal, signal) {
					continue
				}
				if digit := fmt.Sprint(c.Digit); e.backwards(KindMorse) {
					code = digit + code
				} else {
					code += digit
				}
			}
		}
		act(`{"code":%q}`, code)
	case KindTwister:
		for round := range recode[struct{ Rounds int }](e.t, m.View()).Rounds {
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
					if _, invert := e.note(KindRelay, "invert"); invert {
						for i := range pattern.Up {
							pattern.Up[i] = !pattern.Up[i]
						}
					}
					if e.backwards(KindRelay) {
						slices.Reverse(pattern.Up)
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
				if r.Name == name {
					act(`{"bottle":%q,"level":%d}`, e.swapped(KindCocktail, pour.Bottle), pour.Level)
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
		b.Needies = nil // they have their own test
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
			for _, k := range b.Decoys {
				if slices.Contains(kinds, k) {
					t.Fatalf("%s: the %s page is not useless", l.ID, k)
				}
			}
			if (len(b.Decoys) > 0) != (l.Manual == Blind) || len(b.Needies) != l.Needies {
				t.Fatalf("%s: %d useless pages, %d needy modules", l.ID, len(b.Decoys), len(b.Needies))
			}
			if len(kinds) != l.Modules || len(b.Glitches) != l.Glitches || fresh < min(len(l.Fresh), (l.Modules+1)/2) {
				t.Fatalf("%s: %d kinds, %d of them new, %d glitches", l.ID, len(kinds), fresh, len(b.Glitches))
			}
		}
	}
}

func TestCustomLevelsAreMadeValid(t *testing.T) {
	l, ok := Custom(Level{Modules: 99, Seconds: -5, Glitches: 50, Needies: 9, Grade: 7, Manual: "nope", Kinds: []Kind{"nope", KindWires, KindWires}})
	if !ok || l.ID != CustomID || l.Modules != 8 || l.Seconds != 60 || l.Glitches != 4 || l.Needies != 2 || l.Strikes != 1 || l.Grade != 3 || l.Manual != Guided || len(l.Kinds) != 1 {
		t.Fatalf("got %+v", l)
	}
	if got := len(NewBomb(1, l, t0).Slots); got != 8 {
		t.Errorf("%d modules, want 8 of the only kind", got)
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
	size := func(v any) int {
		data, _ := json.Marshal(v)
		return len(data)
	}
	for g := Grade(1); g <= maxGrade; g++ {
		m := newManual(rand.New(rand.NewPCG(1, 0)), g, 3)
		for _, k := range Kinds {
			a, b, whole := m.Half(k, 1), m.Half(k, 2), size(m.Page(k))
			if a == nil {
				continue
			}
			if size(a) >= whole || size(b) >= whole || size(a)+size(b) < whole {
				t.Errorf("grade %d, %s: halves of %d and %d bytes for a page of %d", g, k, size(a), size(b), whole)
			}
		}
	}
}

// Players would lose for no reason if an exception was not in the manual.
func TestExceptionsAreOnlyInTheNotes(t *testing.T) {
	m := newManual(rand.New(rand.NewPCG(1, 0)), maxGrade, 3)
	for _, k := range Kinds {
		page, _ := json.Marshal(m.Page(k))
		for _, n := range m.Notes(k) {
			if n.Edge == EdgeNone || n.Effect == "" {
				t.Errorf("%s: incomplete note %+v", k, n)
			}
			if strings.Contains(string(page), string(n.Effect)) {
				t.Errorf("%s: the page tells about its own notes", k)
			}
		}
	}
}

func TestNeedyModulesComeBack(t *testing.T) {
	b := NewBomb(1, Level{Modules: 1, Seconds: 600, Needies: 2, Strikes: 3, Grade: 1, Kinds: Kinds}, t0)
	gift := func(n *Needy) string {
		if n.Kind == KindBaby {
			return recode[struct{ Wants map[string]string }](t, b.Manual.Page(KindBaby)).Wants[n.Cry]
		}
		return "vent"
	}
	now, calmed := t0, 0
	for calmed < 6 { // the player is fast, at first
		now = now.Add(b.Next(now))
		b.Tick(now)
		for i, n := range b.Needies {
			if b.Tend(i, gift(n), now) == Progress {
				calmed++
			}
		}
	}
	if b.Strikes != 0 || b.State != Armed || now.Sub(t0) < 90*time.Second {
		t.Fatalf("%d strikes, %s after %v", b.Strikes, b.State, now.Sub(t0))
	}
	// Then nobody cares any more: each one is a mistake when it runs out of patience.
	for b.State == Armed {
		now = now.Add(b.Next(now))
		b.Tick(now)
	}
	if b.Strikes != 3 || b.Fatal == nil || !slices.Contains(needyKinds, b.Fatal.Kind) {
		t.Fatalf("%d strikes, fatal %+v", b.Strikes, b.Fatal)
	}
	b = NewBomb(1, Level{Modules: 1, Seconds: 600, Needies: 2, Strikes: 1, Grade: 1, Kinds: Kinds}, t0)
	if got := b.Tend(0, gift(b.Needies[0]), t0); got != Ignored {
		t.Errorf("%v: a sleeping module needs nothing", got)
	}
	b.Tick(t0.Add(46 * time.Second))
	if got := b.Tend(0, "nope", t0.Add(46*time.Second)); got != Strike || b.State != Exploded {
		t.Errorf("wrong gift: %v, bomb %s", got, b.State)
	}
}

func TestThreeStrikesExplode(t *testing.T) {
	b := NewBomb(1, Level{Modules: 6, Seconds: 300, Strikes: 3, Grade: 1, Kinds: Kinds}, t0)
	b.Slots = []*Slot{{Module: &wiresModule{colors: make([]WireColor, 5), cut: make([]bool, 5), answer: 4}}}
	for i := range 3 {
		if r := b.Act(0, json.RawMessage(fmt.Sprintf(`{"wire":%d}`, i)), t0); r != Strike {
			t.Fatalf("wire %d: result %v, want a strike", i, r)
		}
		if r := b.Act(0, json.RawMessage(fmt.Sprintf(`{"wire":%d}`, i)), t0); r != Ignored {
			t.Fatalf("cutting wire %d again must be ignored, got %v", i, r)
		}
	}
	if b.State != Exploded || b.Fatal == nil || b.Fatal.Kind != KindWires {
		t.Fatalf("state %s, fatal %v", b.State, b.Fatal)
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
	if b.State != Exploded || b.Fatal != nil {
		t.Errorf("state %s, fatal %v after the time limit", b.State, b.Fatal)
	}
}

func TestButtonJudgesTheHold(t *testing.T) {
	press, release := json.RawMessage(`{"press":true}`), json.RawMessage(`{"press":false}`)
	// 4:58 after two seconds, 4:57 after three
	for _, c := range []struct {
		name string
		m    buttonRound
		held time.Duration
		want Result
	}{
		{"tap", buttonRound{}, 200 * time.Millisecond, Solved},
		{"held instead of tapped", buttonRound{}, 2 * time.Second, Strike},
		{"right digit", buttonRound{hold: true, digit: 8}, 2 * time.Second, Solved},
		{"digit that has just gone", buttonRound{hold: true, digit: 8}, 3*time.Second + 200*time.Millisecond, Solved},
		{"digit gone for good", buttonRound{hold: true, digit: 8}, 3*time.Second + 500*time.Millisecond, Strike},
		{"wrong digit", buttonRound{hold: true, digit: 1}, 2 * time.Second, Strike},
		{"tapped instead of held", buttonRound{hold: true, digit: 5}, 200 * time.Millisecond, Strike},
	} {
		clock := newClock(t0, 5*time.Minute)
		m := buttonModule{rounds: []buttonRound{c.m}}
		m.Act(press, Context{Now: t0, Clock: clock})
		if got := m.Act(release, Context{Now: t0.Add(c.held), Clock: clock}); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestMalformedActionsAreIgnored(t *testing.T) {
	b := NewBomb(3, Level{Modules: len(Kinds), Seconds: 60, Strikes: 3, Grade: 1, Kinds: Kinds}, t0)
	for i := range b.Slots {
		for _, a := range []string{``, `null`, `{}`, `[]`, `{"wire":-1}`, `{"wire":99}`, `{"key":-1}`, `{"key":9}`, `{"round":0,"key":"NOPE"}`, `{"press":false}`,
			`{"move":"nowhere"}`, `{"code":"12"}`, `{"color":"pink"}`, `{"restart":true}`, `{"turn":"left"}`, `{"turn":"up","number":1}`,
			`{"turn":"left","number":12}`, `{"bottle":"beer","level":3}`, `{"bottle":"mint"}`, `{"bottle":"mint","level":11}`, `{"round":0,"up":[true]}`, `{"mole":8}`, `{"objects":["LUNE"]}`,
			`{"icons":["sun"]}`, `{"round":0,"slices":["olive","olive","olive","glue"]}`, `{"number":"1234"}`, `{"call":0,"pick":"eat"}`, `{"turns":[0]}`,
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
		m := newMaze(newMazePage(rng, 1), 1, rng)
		start := m.pawn
		for _, d := range directions {
			if _, ok := m.plan.step(start, d); !ok || !*m.plan.wall(start, d) {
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
