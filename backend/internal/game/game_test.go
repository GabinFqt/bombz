package game

import (
	"encoding/json"
	"fmt"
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
	case KindWord:
		wheels := recode[struct{ Wheels []string }](e.t, m.View()).Wheels
		var found []string
		for _, w := range recode[struct{ Words []string }](e.t, page).Words {
			if strings.Contains(wheels[0], w[:1]) && strings.Contains(wheels[1], w[1:2]) &&
				strings.Contains(wheels[2], w[2:3]) && strings.Contains(wheels[3], w[3:]) {
				found = append(found, w)
			}
		}
		if len(found) != 1 {
			e.t.Fatalf("wheels %v spell %v, want one word", wheels, found)
		}
		act(`{"word":%q}`, found[0])
	}
	return now
}

// The old game had bombs that struck players who followed the manual.
func TestFollowingTheManualAlwaysDefuses(t *testing.T) {
	for seed := range uint64(5000) {
		b := NewBomb(seed, Missions[seed%uint64(len(Missions))], t0)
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

func TestMissionsGiveTheirModuleCount(t *testing.T) {
	for _, m := range Missions {
		if got := len(NewBomb(1, m, t0).Slots); got != m.Modules {
			t.Errorf("%s: %d modules, want %d", m.ID, got, m.Modules)
		}
	}
}

func TestThreeStrikesExplode(t *testing.T) {
	b := NewBomb(1, Missions[2], t0)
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
	b := NewBomb(1, Missions[0], t0)
	b.Tick(t0.Add(Missions[0].Limit))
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
		c.m.Act(press, Context{t0, clock})
		if got := c.m.Act(release, Context{t0.Add(c.held), clock}); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestMalformedActionsAreIgnored(t *testing.T) {
	b := NewBomb(3, Missions[2], t0)
	for i := range b.Slots {
		for _, a := range []string{``, `null`, `{}`, `[]`, `{"wire":-1}`, `{"wire":99}`, `{"key":-1}`, `{"key":9}`, `{"word":"TOO LONG"}`, `{"press":false}`} {
			if r := b.Act(i, json.RawMessage(a), t0); r != Ignored {
				t.Errorf("slot %d, action %q: %v, want ignored", i, a, r)
			}
		}
	}
	b.Act(-1, nil, t0)
	b.Act(99, nil, t0)
}
