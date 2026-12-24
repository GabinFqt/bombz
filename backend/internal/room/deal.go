package room

import (
	"cmp"
	mathrand "math/rand/v2"
	"slices"

	"bombs/internal/game"
)

// kindNotes is the page with the exceptions of all others, in a blind manual.
const kindNotes game.Kind = "notes"

// pageRef is a page of the manual in the hands of an expert: the whole of it,
// or its half 1 or 2.
type pageRef struct {
	Kind game.Kind `json:"kind"`
	Half int       `json:"half,omitempty"`
	// Number is what the page is called when it has no name.
	Number int `json:"number,omitempty"`
}

func (p *Player) reads(kind game.Kind) bool {
	return slices.ContainsFunc(p.pages, func(ref pageRef) bool { return ref.Kind == kind })
}

// deal shares the pages of the manual between the experts. Pages are cut in
// halves so that nobody is idle, but never for an expert alone.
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
			refs = append(refs, pageRef{Kind: k, Half: 1}, pageRef{Kind: k, Half: 2}) // in a row: never in the same hands
		} else {
			refs = append(refs, pageRef{Kind: k})
		}
	}
	for _, n := range r.bomb.Needies {
		if r.bomb.Manual.Page(n.Kind) != nil {
			refs = append(refs, pageRef{Kind: n.Kind})
		}
	}
	if r.level.Manual == game.Blind {
		refs = append(refs, pageRef{Kind: kindNotes})
		for _, k := range r.bomb.Decoys {
			refs = append(refs, pageRef{Kind: k})
		}
		number(refs)
	}
	// Useless pages come last: everybody has something to read before them.
	for i := range max(len(experts), len(refs)) {
		e := experts[i%len(experts)]
		e.pages = append(e.pages, refs[i%len(refs)])
	}
	for _, e := range experts {
		slices.SortStableFunc(e.pages, func(a, b pageRef) int { return cmp.Compare(a.Number, b.Number) })
	}
}

// number gives all pages a random number, which says nothing about them.
func number(refs []pageRef) {
	numbers := mathrand.Perm(90)
	for i := range refs {
		refs[i].Number = 10 + numbers[i]
	}
}

func (r *Room) page(ref pageRef) pageView {
	v := pageView{pageRef: ref}
	switch {
	case ref.Kind == kindNotes:
		v.Page = r.notes()
		return v
	case ref.Half > 0:
		v.Page = r.bomb.Manual.Half(ref.Kind, ref.Half)
	default:
		v.Page = r.bomb.Manual.Page(ref.Kind)
	}
	if r.level.Manual != game.Blind {
		v.Notes = r.bomb.Manual.Notes(ref.Kind)
	}
	return v
}

// notes puts the exceptions together, those of the useless pages included.
func (r *Room) notes() map[game.Kind][]game.Note {
	out := map[game.Kind][]game.Note{}
	for _, k := range slices.Concat(r.bomb.Kinds(), r.bomb.Decoys) {
		if notes := r.bomb.Manual.Notes(k); len(notes) > 0 {
			out[k] = notes
		}
	}
	return out
}
