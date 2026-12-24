package room

import (
	mathrand "math/rand/v2"
	"slices"
	"time"

	"bombs/internal/game"
)

// glitchTime is how long a glitch lasts, if nobody wipes it away before.
var glitchTime = map[game.GlitchKind]time.Duration{
	game.GlitchSoot:   60 * time.Second,
	game.GlitchCoffee: 60 * time.Second,
	game.GlitchClock:  20 * time.Second,
	game.GlitchSwap:   6 * time.Second, // the time to tell everybody
}

type glitch struct {
	Kind game.GlitchKind `json:"kind"`
	// Player has to deal with it. Empty if it hits everybody.
	Player string `json:"player,omitempty"`
	// Other is who Player has exchanged pages with.
	Other string `json:"other,omitempty"`
	ID    int    `json:"id"`

	until time.Time
}

// runGlitches ends the current glitch and starts the next one, when it is time.
// There is never more than one at once.
func (r *Room) runGlitches(now time.Time) {
	if r.glitch != nil && !now.Before(r.glitch.until) {
		r.glitch = nil
	}
	if r.glitch == nil && r.glitches < len(r.bomb.Glitches) {
		if next := r.bomb.Glitches[r.glitches]; now.Sub(r.started) >= next.At {
			r.glitches++
			r.startGlitch(next.Kind, now)
		}
	}
}

// nextGlitch returns the time before runGlitches has something to do.
func (r *Room) nextGlitch(now time.Time) (wait time.Duration, ok bool) {
	if r.glitch != nil {
		return r.glitch.until.Sub(now), true
	}
	if r.glitches < len(r.bomb.Glitches) {
		return r.started.Add(r.bomb.Glitches[r.glitches].At).Sub(now), true
	}
	return 0, false
}

func (r *Room) startGlitch(kind game.GlitchKind, now time.Time) {
	var experts []*Player
	for _, i := range mathrand.Perm(len(r.players)) {
		if p := r.players[i]; p.conn != nil && len(p.pages) > 0 {
			experts = append(experts, p)
		}
	}
	g := &glitch{Kind: kind, ID: r.glitches}
	if kind == game.GlitchSwap {
		if a, b := swappable(experts); a != nil {
			a.pages, b.pages = b.pages, a.pages
			g.Player, g.Other = a.ID, b.ID
		} else {
			g.Kind = game.GlitchCoffee // an expert alone has nobody to swap with
		}
	}
	switch g.Kind {
	case game.GlitchSoot:
		g.Player = r.defuser.ID
	case game.GlitchCoffee:
		if len(experts) == 0 {
			return
		}
		g.Player = experts[0].ID
	}
	g.until = now.Add(glitchTime[g.Kind])
	r.glitch = g
}

func swappable(experts []*Player) (a, b *Player) {
	for i, a := range experts {
		for _, b := range experts[i+1:] {
			if !slices.Equal(a.pages, b.pages) {
				return a, b
			}
		}
	}
	return nil, nil
}

// wipe is what the player hit by soot or coffee does to get rid of it.
func (r *Room) wipe(p *Player) bool {
	if r.phase != Playing || r.glitch == nil || r.glitch.Player != p.ID ||
		(r.glitch.Kind != game.GlitchSoot && r.glitch.Kind != game.GlitchCoffee) {
		return false
	}
	r.glitch = nil
	r.settle()
	return true
}
