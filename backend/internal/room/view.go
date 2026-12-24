package room

import (
	"encoding/json"
	"log"
	"slices"
	"time"

	"bombs/internal/game"
)

// The types below are the messages sent to clients, mirrored in the web client
// by src/net/protocol.ts. Each player gets their own view of the room: the bomb
// for the defuser, their pages of the manual for an expert.

type view struct {
	Type    string       `json:"type"`
	Code    string       `json:"code"`
	Phase   Phase        `json:"phase"`
	You     string       `json:"you"`
	Host    string       `json:"host"`
	Defuser string       `json:"defuser"`
	Players []playerView `json:"players"`
	Level   game.Level   `json:"level"`
	Levels  []game.Level `json:"levels,omitempty"` // only in the lobby
	Streak  int          `json:"streak"`
	Status  *statusView  `json:"status,omitempty"`
	Bomb    *bombView    `json:"bomb,omitempty"`
	Manual  []pageView   `json:"manual,omitempty"`
	Glitch  *glitch      `json:"glitch,omitempty"`
	Result  *Result      `json:"result,omitempty"`
}

type playerView struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Color  int       `json:"color"`
	Online bool      `json:"online"`
	Pages  []pageRef `json:"pages,omitempty"`
}

type statusView struct {
	LeftMs  int64   `json:"leftMs"`
	Rate    float64 `json:"rate"`
	Strikes int     `json:"strikes"`
	Max     int     `json:"max"` // how many strikes blow the bomb up
	Solved  int     `json:"solved"`
	Total   int     `json:"total"`
}

type bombView struct {
	Edgework game.Edgework `json:"edgework"`
	Slots    []slotView    `json:"slots"`
	Needies  []needyView   `json:"needies"`
}

type needyView struct {
	Kind   game.Kind `json:"kind"`
	Awake  bool      `json:"awake"`
	LeftMs int64     `json:"leftMs,omitempty"` // before it loses patience
	Cry    string    `json:"cry,omitempty"`
}

type slotView struct {
	Kind   game.Kind `json:"kind"`
	Solved bool      `json:"solved"`
	View   any       `json:"view"`
}

type pageView struct {
	pageRef
	Page any `json:"page"`
	// Notes are exceptions to the rules of the page. A blind manual has them on
	// a page of their own.
	Notes []game.Note `json:"notes,omitempty"`
}

// Result sums a finished game up, for everybody.
type Result struct {
	Level   game.Level  `json:"level"` // the one just played
	Won     bool        `json:"won"`
	LeftMs  int64       `json:"leftMs"`
	Strikes int         `json:"strikes"`
	Solved  int         `json:"solved"`
	Total   int         `json:"total"`
	Fatal   *game.Fatal `json:"fatal,omitempty"`
	Awards  []award     `json:"awards"`
}

type award struct {
	Player string `json:"player"`
	Kind   string `json:"kind"`
	Value  int    `json:"value"`
}

func (r *Room) broadcast() {
	base := view{
		Type: "state", Code: r.Code, Phase: r.phase, Host: r.host.id(), Defuser: r.defuser.id(),
		Level: r.level, Streak: r.streak, Glitch: r.glitch, Result: r.result,
	}
	if r.phase == Lobby {
		daily, _ := game.Daily(r.now())
		base.Levels = append(slices.Clone(game.Levels), daily)
	}
	for _, p := range r.players {
		base.Players = append(base.Players, playerView{p.ID, p.name, p.color, p.conn != nil, p.pages})
	}
	if r.phase == Playing {
		base.Status = &statusView{
			LeftMs: r.bomb.Clock.Left(r.now()).Milliseconds(), Rate: r.bomb.Clock.Rate(),
			Strikes: r.bomb.Strikes, Max: r.level.Strikes, Solved: r.bomb.SolvedCount(), Total: len(r.bomb.Slots),
		}
	}
	for _, p := range r.players {
		if p.conn == nil {
			continue
		}
		v := base
		v.You = p.ID
		if r.phase == Playing {
			if p == r.defuser {
				v.Bomb = r.bombView(r.now())
			}
			for _, ref := range p.pages {
				v.Manual = append(v.Manual, r.page(ref))
			}
		}
		message, err := json.Marshal(v)
		if err != nil {
			log.Printf("room %s: encoding the state: %v", r.Code, err)
			return
		}
		p.conn.Send(message)
	}
}

func (p *Player) id() string {
	if p == nil {
		return ""
	}
	return p.ID
}

func (r *Room) bombView(now time.Time) *bombView {
	b := &bombView{Edgework: r.bomb.Edgework, Needies: []needyView{}}
	for _, s := range r.bomb.Slots {
		b.Slots = append(b.Slots, slotView{s.Module.Kind(), s.Solved, s.Module.View()})
	}
	for _, n := range r.bomb.Needies {
		v := needyView{Kind: n.Kind, Awake: n.Awake, Cry: n.Cry}
		if n.Awake {
			v.LeftMs = n.Until.Sub(now).Milliseconds()
		}
		b.Needies = append(b.Needies, v)
	}
	return b
}

func (r *Room) newResult() *Result {
	b := r.bomb
	return &Result{
		Level: r.level,
		Won:   b.State == game.Defused, LeftMs: b.Clock.Left(r.now()).Milliseconds(),
		Strikes: b.Strikes, Solved: b.SolvedCount(), Total: len(b.Slots), Fatal: b.Fatal, Awards: r.awards(),
	}
}

// awards only states what happened in the game: experts are judged on the
// modules that their pages explain.
func (r *Room) awards() []award {
	var calm, lost award
	for _, p := range r.players {
		clean, strikes := 0, 0
		for _, s := range r.bomb.Slots {
			if !p.reads(s.Module.Kind()) {
				continue
			}
			strikes += s.Strikes
			if s.Solved && s.Strikes == 0 {
				clean++
			}
		}
		if clean > calm.Value {
			calm = award{p.ID, "calm", clean}
		}
		if strikes > lost.Value {
			lost = award{p.ID, "lost", strikes}
		}
	}
	var out []award
	if calm.Value > 0 {
		out = append(out, calm)
	}
	if r.bomb.Strikes == 0 {
		out = append(out, award{r.defuser.ID, "steady", 0})
	} else {
		out = append(out, award{r.defuser.ID, "nervous", r.bomb.Strikes})
	}
	if lost.Value > 0 && lost.Player != calm.Player {
		out = append(out, lost)
	}
	if fastest := r.fastest(); fastest > 0 {
		out = append(out, award{r.defuser.ID, "fastest", int(fastest.Round(time.Second) / time.Second)})
	}
	return out
}

// fastest is the shortest time between two solved modules.
func (r *Room) fastest() (best time.Duration) {
	times := []time.Time{r.started}
	for _, s := range r.bomb.Slots {
		if s.Solved {
			times = append(times, s.SolvedAt)
		}
	}
	slices.SortFunc(times, time.Time.Compare)
	for i := 1; i < len(times); i++ {
		if d := times[i].Sub(times[i-1]); best == 0 || d < best {
			best = d
		}
	}
	return best
}
