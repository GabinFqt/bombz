package room

import (
	"slices"

	"bombs/internal/game"
)

// pageRef is a page of the manual in the hands of an expert: the whole of it,
// or its half 1 or 2.
type pageRef struct {
	Kind game.Kind `json:"kind"`
	Half int       `json:"half,omitempty"`
}

func (p *Player) reads(kind game.Kind) bool {
	return slices.ContainsFunc(p.pages, func(ref pageRef) bool { return ref.Kind == kind })
}

// deal shares the pages of the modules on the bomb between the experts. Pages
// are cut in halves so that nobody is idle, but never for an expert alone.
func (r *Room) deal(experts []*Player) {
	kinds := r.bomb.Kinds()
	cuttable := func(k game.Kind) bool { return r.bomb.Manual.Half(k, 1) != nil }
	cut := map[game.Kind]bool{}
	if parts := len(kinds); len(experts) > 1 {
		for _, k := range kinds { // the relay is made for two
			if cuttable(k) && (r.level.Split || k == game.KindRelay) {
				cut[k], parts = true, parts+1
			}
		}
		for _, k := range kinds {
			if parts < len(experts) && cuttable(k) && !cut[k] {
				cut[k], parts = true, parts+1
			}
		}
	}
	var refs []pageRef
	for _, k := range kinds {
		if cut[k] {
			refs = append(refs, pageRef{k, 1}, pageRef{k, 2}) // in a row: never in the same hands
		} else {
			refs = append(refs, pageRef{Kind: k})
		}
	}
	for i := range max(len(experts), len(refs)) {
		e := experts[i%len(experts)]
		e.pages = append(e.pages, refs[i%len(refs)])
	}
}

func (r *Room) page(ref pageRef) any {
	if ref.Half == 0 {
		return r.bomb.Manual.Page(ref.Kind)
	}
	return r.bomb.Manual.Half(ref.Kind, ref.Half)
}
