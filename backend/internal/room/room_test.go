package room

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"bombs/internal/game"
)

type fakeConn struct {
	mu     sync.Mutex
	last   string
	closed bool
}

func (c *fakeConn) Send(m []byte) { c.mu.Lock(); c.last = string(m); c.mu.Unlock() }
func (c *fakeConn) Close()        { c.mu.Lock(); c.closed = true; c.mu.Unlock() }
func (c *fakeConn) state(t *testing.T) (v view) {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := json.Unmarshal([]byte(c.last), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

type table struct {
	hub    *Hub
	room   *Room
	time   time.Time
	tokens []string
	seats  []*Player
	conns  []*fakeConn
}

// sit opens a room with n connected players. The first one is the host.
func sit(t *testing.T, n int) *table {
	t.Helper()
	tb := &table{hub: NewHub(), time: time.Now()}
	tb.hub.now = func() time.Time { return tb.time }
	var err error
	if tb.room, err = tb.hub.Create(); err != nil {
		t.Fatal(err)
	}
	for range n {
		token, err := tb.room.Join("")
		if err != nil {
			t.Fatal(err)
		}
		conn := &fakeConn{}
		p, _ := tb.room.Connect(token, conn)
		tb.tokens, tb.seats, tb.conns = append(tb.tokens, token), append(tb.seats, p), append(tb.conns, conn)
	}
	return tb
}

func (tb *table) do(i int, c Command) { tb.room.Handle(tb.seats[i], c) }

// startWith starts games until the bomb has a module of that kind.
func (tb *table) startWith(kind game.Kind) (slot int) {
	tb.do(0, Command{Type: "setLevel", Level: "3-3"})
	for {
		tb.do(0, Command{Type: "start"})
		slot = slices.IndexFunc(tb.room.bomb.Slots, func(s *game.Slot) bool { return s.Module.Kind() == kind })
		if slot >= 0 {
			return slot
		}
		tb.do(0, Command{Type: "toLobby"})
	}
}

func TestRolesSeeOnlyTheirSide(t *testing.T) {
	tb := sit(t, 4)
	tb.do(0, Command{Type: "start"})
	d := tb.conns[0].state(t)
	if d.Bomb == nil || d.Manual != nil {
		t.Error("the defuser must see the bomb and no manual")
	}
	pages := 0
	for i := 1; i < 4; i++ {
		e := tb.conns[i].state(t)
		if e.Bomb != nil || len(e.Manual) == 0 {
			t.Errorf("expert %d must see pages and no bomb", i)
		}
		pages += len(e.Manual)
	}
	if pages < 3 {
		t.Errorf("%d pages dealt, want one each at least", pages)
	}
	for i, c := range tb.conns {
		for j, token := range tb.tokens {
			if strings.Contains(c.last, token) {
				t.Errorf("player %d received the token of player %d", i, j)
			}
		}
		if strings.Contains(c.last, "answer") {
			t.Errorf("player %d received an answer during the game", i)
		}
	}
}

// In the old game, an expert who reloaded the page became a second defuser.
func TestReconnectingKeepsTheRole(t *testing.T) {
	tb := sit(t, 2)
	tb.do(0, Command{Type: "start"})
	before := tb.conns[1].state(t)
	tb.room.Disconnect(tb.seats[1], tb.conns[1])
	conn := &fakeConn{}
	if p, ok := tb.room.Connect(tb.tokens[1], conn); !ok || p != tb.seats[1] {
		t.Fatal("the token must give the seat back")
	}
	after := conn.state(t)
	if after.Bomb != nil || len(after.Manual) != len(before.Manual) || after.You != before.You {
		t.Error("the expert must find the same pages again")
	}
	// A late goodbye from the old connection must not cut the new one.
	tb.room.Disconnect(tb.seats[1], tb.conns[1])
	if tb.seats[1].conn == nil {
		t.Error("the new connection was dropped")
	}
	if _, ok := tb.room.Connect(tb.seats[0].ID, &fakeConn{}); ok {
		t.Error("a public id must not open a seat")
	}
}

func TestOnlyTheRightPlayerCommands(t *testing.T) {
	tb := sit(t, 3)
	tb.do(1, Command{Type: "setLevel", Level: "5-3"})
	tb.do(1, Command{Type: "setDefuser", Player: tb.seats[1].ID})
	tb.do(1, Command{Type: "start"})
	if s := tb.conns[1].state(t); s.Phase != Lobby || s.Level.ID != "1-1" || s.Defuser != tb.seats[0].ID {
		t.Fatalf("a guest changed the room: %+v", s)
	}
	tb.do(0, Command{Type: "setDefuser", Player: tb.seats[2].ID})
	slot := tb.startWith(game.KindWires)
	if s := tb.conns[2].state(t); s.Phase != Playing || len(s.Bomb.Slots) != 5 {
		t.Fatal("the host must be able to set the game up")
	}
	// Only one wire is right: cutting two would give a strike.
	tb.do(0, Command{Type: "act", Slot: slot, Action: json.RawMessage(`{"wire":0}`)})
	tb.do(0, Command{Type: "act", Slot: slot, Action: json.RawMessage(`{"wire":1}`)})
	if s := tb.conns[2].state(t); s.Status.Strikes != 0 {
		t.Error("an expert acted on the bomb")
	}
}

func TestTheGameEndsAndTheBombMovesOn(t *testing.T) {
	tb := sit(t, 2)
	slot := tb.startWith(game.KindMixup)
	mixup := tb.room.bomb.Slots[slot].Module
	right := mixup.Answer().(map[string]any)["key"]
	for _, key := range mixup.View().(map[string]any)["keys"].([]string) {
		if key != right {
			action, _ := json.Marshal(map[string]any{"round": 0, "key": key})
			tb.do(0, Command{Type: "act", Slot: slot, Action: action})
		}
	}
	s := tb.conns[1].state(t)
	if s.Phase != Ended || s.Result == nil || s.Result.Won || s.Result.Fatal == nil {
		t.Fatalf("three strikes must end the game with an explanation: %+v", s.Result)
	}
	if s.Defuser != tb.seats[1].ID {
		t.Error("the next player must get the bomb")
	}
	tb.do(1, Command{Type: "toLobby"})
	if tb.conns[1].state(t).Phase != Ended {
		t.Error("only the host goes back to the lobby")
	}
	tb.do(0, Command{Type: "toLobby"})
	if tb.conns[1].state(t).Phase != Lobby {
		t.Error("the host must be able to go back to the lobby")
	}
}

func TestTimeRunsOutByItself(t *testing.T) {
	tb := sit(t, 2)
	tb.hub.now, tb.room.now = time.Now, time.Now
	tb.room.level.Seconds = 1
	tb.do(0, Command{Type: "start"})
	for range 200 {
		if s := tb.conns[1].state(t); s.Phase == Ended {
			if s.Result.Won || s.Result.LeftMs != 0 {
				t.Errorf("result %+v", s.Result)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the bomb never exploded")
}

func TestAbsentPlayersLoseTheirSeat(t *testing.T) {
	tb := sit(t, 3)
	tb.room.Disconnect(tb.seats[0], tb.conns[0])
	tb.time = tb.time.Add(absence - time.Second)
	tb.hub.sweep()
	if s := tb.conns[1].state(t); len(s.Players) != 3 || s.Host != tb.seats[0].ID {
		t.Fatal("a short absence must change nothing")
	}
	tb.time = tb.time.Add(2 * time.Second)
	tb.hub.sweep()
	if s := tb.conns[1].state(t); len(s.Players) != 2 || s.Host != tb.seats[1].ID || s.Defuser != tb.seats[1].ID {
		t.Fatalf("host and defuser must be replaced: %+v", s)
	}
	tb.do(1, Command{Type: "leave"})
	if s := tb.conns[2].state(t); len(s.Players) != 1 || s.Host != tb.seats[2].ID || !tb.conns[1].closed {
		t.Fatal("leaving must free the seat")
	}
	tb.do(2, Command{Type: "leave"})
	tb.time = tb.time.Add(abandon + time.Second)
	tb.hub.sweep()
	if tb.hub.Find(tb.room.Code) != nil {
		t.Error("an abandoned room must be deleted")
	}
}

func TestNamesAreCleaned(t *testing.T) {
	for in, want := range map[string]string{"  Léa \n B ": "Léa B", "": "", " \t": "", strings.Repeat("é", 40): strings.Repeat("é", maxName)} {
		if got := cleanName(in); got != want {
			t.Errorf("cleanName(%q) = %q, want %q", in, got, want)
		}
	}
}

// Every module must be explained in full, whatever the number of experts.
func TestPagesAreDealtInFull(t *testing.T) {
	for experts := 1; experts <= 7; experts++ {
		for _, level := range []string{"1-1", "2-3", "4-1", "5-3"} {
			tb := sit(t, experts+1)
			tb.do(0, Command{Type: "setLevel", Level: level})
			tb.do(0, Command{Type: "start"})
			got := map[pageRef]bool{}
			for i, p := range tb.seats[1:] {
				if len(p.pages) == 0 {
					t.Errorf("%s: expert %d of %d has nothing to read", level, i+1, experts)
				}
				halves := map[game.Kind]int{}
				for _, ref := range p.pages {
					got[pageRef{Kind: ref.Kind, Half: ref.Half}] = true
					halves[ref.Kind]++
					if ref.Half > 0 && experts == 1 {
						t.Errorf("%s: an expert alone got half a %s page", level, ref.Kind)
					}
				}
				for k, n := range halves {
					if n > 1 {
						t.Errorf("%s: one expert of %d has both halves of %s", level, experts, k)
					}
				}
			}
			for _, k := range tb.room.bomb.Kinds() {
				if !got[pageRef{Kind: k}] && !(got[pageRef{Kind: k, Half: 1}] && got[pageRef{Kind: k, Half: 2}]) {
					t.Errorf("%s: %d experts do not have the whole %s page", level, experts, k)
				}
			}
		}
	}
}

// A blind manual says nothing about which pages matter.
func TestABlindManualHidesWhatItIsAbout(t *testing.T) {
	for _, experts := range []int{1, 3} {
		tb := sit(t, experts+1)
		tb.do(0, Command{Type: "setLevel", Level: "4-3"})
		tb.do(0, Command{Type: "start"})
		numbers, useless, notes := map[int]pageRef{}, 0, 0
		for i := 1; i <= experts; i++ {
			for _, page := range tb.conns[i].state(t).Manual {
				if other, ok := numbers[page.Number]; page.Number == 0 || ok && other != page.pageRef {
					t.Errorf("%+v and %+v have the same number", page.pageRef, other)
				}
				numbers[page.Number] = page.pageRef
				if len(page.Notes) > 0 {
					t.Errorf("the %s page tells its exceptions", page.Kind)
				}
				if page.Kind == kindNotes {
					notes++
				}
				if slices.Contains(tb.room.bomb.Decoys, page.Kind) {
					useless++
				}
			}
		}
		if useless != 4 || notes != 1 {
			t.Errorf("%d experts: %d useless pages and %d pages of notes", experts, useless, notes)
		}
	}
}

func TestNeedyModulesWakeUpByThemselves(t *testing.T) {
	tb := sit(t, 2)
	tb.do(0, Command{Type: "setLevel", Level: "5-2"})
	tb.do(0, Command{Type: "start"})
	if s := tb.conns[0].state(t); len(s.Bomb.Needies) != 2 || s.Bomb.Needies[0].Awake {
		t.Fatalf("needy modules must start asleep: %+v", s.Bomb.Needies)
	}
	move := func(at time.Duration) {
		tb.room.mu.Lock()
		defer tb.room.mu.Unlock()
		tb.time = tb.room.started.Add(at)
		tb.room.settle()
		tb.room.broadcast()
	}
	move(46 * time.Second)
	for i, n := range tb.conns[0].state(t).Bomb.Needies {
		if !n.Awake || n.LeftMs != 25000 {
			t.Fatalf("not awake: %+v", n)
		}
		gift := "vent"
		if n.Kind == game.KindBaby {
			gift = tb.room.bomb.Manual.Baby.Wants[n.Cry]
		}
		tb.do(1, Command{Type: "tend", Needy: i, Gift: gift})
		if !tb.conns[0].state(t).Bomb.Needies[i].Awake {
			t.Error("only the defuser can calm it down")
		}
		tb.do(0, Command{Type: "tend", Needy: i, Gift: gift})
		if s := tb.conns[0].state(t); s.Bomb.Needies[i].Awake || s.Status.Strikes != 0 {
			t.Errorf("the right gift must calm it down: %+v", s.Bomb.Needies[i])
		}
	}
	move(100 * time.Second)
	move(130 * time.Second)
	if s := tb.conns[1].state(t); s.Phase != Ended || s.Result.Strikes != 2 || s.Result.Fatal == nil {
		t.Errorf("two neglected modules are fatal in chapter 5: %+v", s.Result)
	}
}

func TestGlitchesComeAndGo(t *testing.T) {
	for _, experts := range []int{1, 3} {
		tb := sit(t, experts+1)
		tb.do(0, Command{Type: "setLevel", Level: "4-1"})
		tb.do(0, Command{Type: "start"})
		// move plays what the timer does, at a chosen time.
		move := func(at time.Duration) *glitch {
			tb.room.mu.Lock()
			defer tb.room.mu.Unlock()
			tb.time = tb.room.started.Add(at)
			tb.room.settle()
			tb.room.broadcast()
			return tb.room.glitch
		}
		tb.room.bomb.Glitches = []game.Glitch{
			{Kind: game.GlitchSoot, At: 10 * time.Second}, {Kind: game.GlitchClock, At: 20 * time.Second}, {Kind: game.GlitchSwap, At: 50 * time.Second},
		}
		if g := move(9 * time.Second); g != nil {
			t.Fatalf("too early: %+v", g)
		}
		if g := move(10 * time.Second); g == nil || g.Kind != game.GlitchSoot || g.Player != tb.seats[0].ID {
			t.Fatalf("soot must hit the defuser: %+v", g)
		}
		if g := move(25 * time.Second); g.Kind != game.GlitchSoot {
			t.Error("a glitch must wait for the end of the one before")
		}
		tb.do(1, Command{Type: "wipe"})
		if tb.conns[1].state(t).Glitch == nil {
			t.Error("only the player concerned can wipe")
		}
		tb.do(0, Command{Type: "wipe"})
		if g := tb.conns[1].state(t).Glitch; g == nil || g.Kind != game.GlitchClock {
			t.Errorf("the late glitch must follow: %+v", g)
		}
		if g := move(46 * time.Second); g != nil {
			t.Errorf("the clock must be back: %+v", g)
		}
		before := make([]*Player, 0, experts)
		pages := map[*Player][]pageRef{}
		for _, p := range tb.seats[1:] {
			before, pages[p] = append(before, p), p.pages
		}
		g := move(50 * time.Second)
		if experts == 1 {
			if g.Kind != game.GlitchCoffee || g.Player != before[0].ID {
				t.Errorf("an expert alone gets coffee instead: %+v", g)
			}
			continue
		}
		changed := 0
		for _, p := range before {
			if !slices.Equal(p.pages, pages[p]) {
				changed++
			}
		}
		if g.Kind != game.GlitchSwap || changed != 2 {
			t.Errorf("%+v changed the pages of %d experts, want 2", g, changed)
		}
	}
}

func TestWinningLeadsToTheNextLevel(t *testing.T) {
	tb := sit(t, 2)
	finish := func(state game.State) view {
		tb.do(0, Command{Type: "start"})
		tb.room.mu.Lock()
		tb.room.bomb.State = state
		tb.room.settle()
		tb.room.broadcast()
		tb.room.mu.Unlock()
		s := tb.conns[0].state(t)
		tb.do(0, Command{Type: "toLobby"})
		tb.do(0, Command{Type: "setDefuser", Player: tb.seats[0].ID})
		return s
	}
	for i, c := range []struct {
		state  game.State
		played string
		next   string
		streak int
	}{{game.Defused, "1-1", "1-2", 1}, {game.Defused, "1-2", "1-3", 2}, {game.Exploded, "1-3", "1-3", 0}} {
		if s := finish(c.state); s.Result.Level.ID != c.played || s.Level.ID != c.next || s.Streak != c.streak {
			t.Errorf("game %d: played %s, next %s, streak %d, want %+v", i+1, s.Result.Level.ID, s.Level.ID, s.Streak, c)
		}
	}
}

// Meant for go test -race: the old server changed bombs without any lock.
func TestConcurrentUse(t *testing.T) {
	tb := sit(t, 4)
	tb.room.now = time.Now
	tb.do(0, Command{Type: "setLevel", Level: "5-3"})
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range 200 {
				tb.do(i, Command{Type: "start"})
				tb.do(i, Command{Type: "act", Slot: n % 6, Action: json.RawMessage(fmt.Sprintf(`{"wire":%d,"key":%d,"press":%t}`, n%3, n%4, n%2 == 0))})
				tb.do(i, Command{Type: "tend", Needy: n % 2, Gift: "vent"})
				tb.do(i, Command{Type: "toLobby"})
				conn := &fakeConn{}
				tb.room.Connect(tb.tokens[i], conn)
				tb.room.Disconnect(tb.seats[i], conn)
				tb.room.sweep()
				tb.room.Connect(tb.tokens[i], conn)
			}
		}()
	}
	wg.Wait()
}
