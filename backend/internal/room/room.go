// Package room runs the games: who plays, who sees what, and when.
package room

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	mathrand "math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"bombs/internal/game"
)

const (
	maxPlayers = 8
	maxName    = 14

	// absence is how long a disconnected player keeps their seat in the lobby,
	// and the host their powers.
	absence = 30 * time.Second
	// abandon is how long a room survives with nobody connected.
	abandon = 10 * time.Minute
)

var ErrFull = errors.New("room is full")

// Phase is the stage a room is in.
type Phase string

const (
	Lobby   Phase = "lobby"
	Playing Phase = "playing"
	Ended   Phase = "ended"
)

// Conn is a player's connection. Neither method may block.
type Conn interface {
	Send(message []byte)
	// Close ends the connection because the player opened another one, or left.
	Close()
}

// Player is a seat in a room. It outlives connections: whoever holds the token
// gets the same seat, with the same role, back.
type Player struct {
	ID    string
	token string // secret: never sent to other players
	name  string
	color int
	conn  Conn
	gone  time.Time // when conn was lost
	pages []pageRef
}

// Room is safe for concurrent use.
type Room struct {
	Code string

	mu       sync.Mutex
	phase    Phase
	level    game.Level
	streak   int // bombs defused in a row
	players  []*Player
	host     *Player
	defuser  *Player
	bomb     *game.Bomb
	started  time.Time
	expiry   *time.Timer
	result   *Result
	glitch   *glitch   // in progress, or nil
	glitches int       // how many have started
	idle     time.Time // since when nobody is connected, zero if somebody is
	now      func() time.Time
}

func newRoom(code string, now func() time.Time) *Room {
	return &Room{Code: code, phase: Lobby, level: game.Levels[0], idle: now(), now: now}
}

// Join adds a player and returns their secret token.
func (r *Room) Join(name string) (token string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.players) >= maxPlayers {
		return "", ErrFull
	}
	p := &Player{ID: randomHex(4), token: randomHex(16), color: r.freeColor(), gone: r.now()}
	if p.name = cleanName(name); p.name == "" {
		p.name = r.freeName()
	}
	r.players = append(r.players, p)
	if r.host == nil {
		r.host = p
	}
	if r.defuser == nil {
		r.defuser = p
	}
	r.broadcast()
	return p.token, nil
}

// Connect attaches a connection to the player who holds the token. A previous
// connection of that player is closed.
func (r *Room) Connect(token string, conn Conn) (*Player, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.IndexFunc(r.players, func(p *Player) bool { return p.token == token })
	if i < 0 {
		return nil, false
	}
	p := r.players[i]
	if p.conn != nil {
		p.conn.Close()
	}
	p.conn, r.idle = conn, time.Time{}
	r.broadcast()
	return p, true
}

// Disconnect detaches conn, unless the player has already replaced it.
func (r *Room) Disconnect(p *Player, conn Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p.conn != conn {
		return
	}
	p.conn, p.gone = nil, r.now()
	if r.phase == Playing && p == r.defuser {
		r.bomb.Cancel()
	}
	if r.connected() == 0 {
		r.idle = r.now()
	}
	r.broadcast()
}

// Command is a message from a player. Only the fields its type needs are set.
type Command struct {
	Type   string          `json:"type"`
	Name   string          `json:"name"`
	Player string          `json:"player"`
	Level  string          `json:"level"`
	Custom game.Level      `json:"custom"`
	Slot   int             `json:"slot"`
	Needy  int             `json:"needy"`
	Gift   string          `json:"gift"` // for the needy module
	Action json.RawMessage `json:"action"`
}

// Handle runs a command of p. Commands that p may not give now are ignored:
// the client does not offer them, so they come from a race or a cheat.
func (r *Room) Handle(p *Player, c Command) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.run(p, c) {
		r.broadcast()
	}
}

func (r *Room) run(p *Player, c Command) (changed bool) {
	if !slices.Contains(r.players, p) {
		return false
	}
	hostInLobby := p == r.host && r.phase == Lobby
	switch c.Type {
	case "leave":
		r.remove(p)
		return true
	case "rename":
		name := cleanName(c.Name)
		if name == "" {
			return false
		}
		p.name = name
		return true
	case "setLevel":
		l, ok := game.FindLevel(c.Level, r.now())
		if c.Level == game.CustomID {
			l, ok = game.Custom(c.Custom)
		}
		if !hostInLobby || !ok {
			return false
		}
		r.level = l
		return true
	case "setDefuser":
		i := slices.IndexFunc(r.players, func(q *Player) bool { return q.ID == c.Player })
		if !hostInLobby || i < 0 {
			return false
		}
		r.defuser = r.players[i]
		return true
	case "start":
		return hostInLobby && r.start()
	case "act":
		if r.phase != Playing || p != r.defuser {
			return false
		}
		if r.bomb.Act(c.Slot, c.Action, r.now()) == game.Ignored && r.bomb.State == game.Armed {
			return false
		}
		r.settle()
		return true
	case "tend":
		if r.phase != Playing || p != r.defuser {
			return false
		}
		if r.bomb.Tend(c.Needy, c.Gift, r.now()) == game.Ignored && r.bomb.State == game.Armed {
			return false
		}
		r.settle()
		return true
	case "wipe":
		return r.wipe(p)
	case "toLobby": // also stops a game in progress
		if p != r.host || r.phase == Lobby {
			return false
		}
		r.toLobby()
		return true
	}
	return false
}

func (r *Room) start() bool {
	if r.connected() < 2 || r.defuser.conn == nil {
		return false
	}
	var experts []*Player
	for _, p := range r.players {
		if p.pages = nil; p != r.defuser && p.conn != nil {
			experts = append(experts, p)
		}
	}
	r.started = r.now()
	seed := mathrand.Uint64()
	if r.level.ID == game.DailyID {
		r.level, seed = game.Daily(r.started) // the day may have changed since it was chosen
	}
	r.bomb = game.NewBomb(seed, r.level, r.started)
	r.glitch, r.glitches = nil, 0
	r.deal(experts)
	r.phase = Playing
	r.settle()
	return true
}

// settle ends the game if the bomb is no longer armed, or else plans the next
// moment when something happens by itself: a glitch, a needy module, or the end
// of the time.
func (r *Room) settle() {
	if r.expiry != nil {
		r.expiry.Stop()
	}
	now := r.now()
	if r.bomb.Tick(now); r.bomb.State == game.Armed {
		r.runGlitches(now)
		bomb, wait := r.bomb, r.bomb.Next(now)
		if d, ok := r.nextGlitch(now); ok {
			wait = min(wait, d)
		}
		r.expiry = time.AfterFunc(wait+time.Millisecond, func() {
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.phase == Playing && r.bomb == bomb {
				r.settle()
				r.broadcast()
			}
		})
		return
	}
	if r.streak++; r.bomb.State != game.Defused {
		r.streak = 0
	}
	r.result = r.newResult()
	r.glitch = nil
	r.phase = Ended
	if r.result.Won {
		r.level = r.level.Next()
	}
	r.rotateDefuser()
}

// rotateDefuser hands the bomb to the next connected player.
func (r *Room) rotateDefuser() {
	i := slices.Index(r.players, r.defuser)
	for n := 1; n <= len(r.players); n++ {
		if next := r.players[(i+n)%len(r.players)]; next.conn != nil {
			r.defuser = next
			return
		}
	}
}

func (r *Room) toLobby() {
	if r.expiry != nil {
		r.expiry.Stop()
	}
	r.phase, r.bomb, r.result = Lobby, nil, nil
	for _, p := range r.players {
		p.pages = nil
	}
}

func (r *Room) remove(p *Player) {
	if r.phase == Playing && p == r.defuser {
		r.toLobby()
	}
	r.players = slices.DeleteFunc(r.players, func(q *Player) bool { return q == p })
	if r.glitch != nil && r.glitch.Player == p.ID {
		r.glitch = nil
	}
	if p.conn != nil {
		p.conn.Close()
		p.conn = nil
	}
	if r.connected() == 0 && r.idle.IsZero() {
		r.idle = r.now()
	}
	if p == r.host {
		r.host = r.stand()
	}
	if p == r.defuser {
		r.defuser = r.stand()
	}
}

// stand returns a player to take over a role, connected if possible.
func (r *Room) stand() *Player {
	for _, p := range r.players {
		if p.conn != nil {
			return p
		}
	}
	if len(r.players) > 0 {
		return r.players[0]
	}
	return nil
}

// sweep drops players who have been gone for too long. It returns false when
// the room itself is abandoned.
func (r *Room) sweep() (alive bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now, changed := r.now(), false
	if r.connected() == 0 {
		if now.Sub(r.idle) < abandon {
			return true // keep all seats: everybody may be coming back
		}
		if r.expiry != nil {
			r.expiry.Stop()
		}
		return false
	}
	for _, p := range slices.Clone(r.players) {
		if p.conn != nil || now.Sub(p.gone) < absence {
			continue
		}
		if r.phase != Playing {
			r.remove(p)
			changed = true
		} else if p == r.host {
			r.host, changed = r.stand(), true
		}
	}
	if changed {
		r.broadcast()
	}
	return true
}

func (r *Room) connected() (n int) {
	for _, p := range r.players {
		if p.conn != nil {
			n++
		}
	}
	return n
}

func (r *Room) freeColor() int {
	for c := range maxPlayers {
		if !slices.ContainsFunc(r.players, func(p *Player) bool { return p.color == c }) {
			return c
		}
	}
	return 0
}

var defaultNames = []string{"Pétard", "Mèche", "Boulon", "Pince", "Fusible", "Étincelle", "Ressort", "Tournevis"}

func (r *Room) freeName() string {
	for _, i := range mathrand.Perm(len(defaultNames)) {
		if !slices.ContainsFunc(r.players, func(p *Player) bool { return p.name == defaultNames[i] }) {
			return defaultNames[i]
		}
	}
	return defaultNames[0]
}

func cleanName(s string) string {
	runes := []rune(strings.Join(strings.Fields(strings.ToValidUTF8(s, "")), " "))
	return strings.TrimSpace(string(runes[:min(len(runes), maxName)]))
}

func randomHex(bytes int) string {
	b := make([]byte, bytes)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func randomCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		panic(err)
	}
	return n.Add(n, big.NewInt(1000)).String()
}
