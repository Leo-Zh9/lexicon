package l10n

import "strings"

// Change kinds between two versions of a file.
const (
	ChangeAdded     = "added"
	ChangeModified  = "modified"
	ChangeUnchanged = "unchanged"
	ChangeRemoved   = "removed"
)

// UnitChange is one unit of the newer file compared with the older one.
// Previous is set for modified units.
type UnitChange struct {
	Kind     string `json:"kind"`
	Unit     *Unit  `json:"unit"`
	Previous *Unit  `json:"previous,omitempty"`
	// BySimilarity is true when a keyless TS message was matched to a
	// removed one by text similarity rather than by key.
	BySimilarity bool `json:"by_similarity,omitempty"`
}

// Diff compares the current units of two versions of a file. Units with the
// same key and content are unchanged, same key and other content modified.
// A keyless TS message whose text changed reads as removed plus added, the
// way Qt keys it; an added message is linked to a removed one in the same
// context when their character-trigram similarity is at least 0.7.
func Diff(old, cur *Document) (changes []UnitChange, removed []*Unit) {
	prev := map[string]*Unit{}
	for i := range old.Units {
		if !old.Units[i].Obsolete() {
			prev[old.Units[i].Key()] = &old.Units[i]
		}
	}
	seen := map[string]bool{}
	for i := range cur.Units {
		u := &cur.Units[i]
		if u.Obsolete() {
			continue
		}
		k := u.Key()
		seen[k] = true
		p, ok := prev[k]
		switch {
		case !ok:
			changes = append(changes, UnitChange{Kind: ChangeAdded, Unit: u})
		case p.ContentHash() == u.ContentHash():
			changes = append(changes, UnitChange{Kind: ChangeUnchanged, Unit: u, Previous: p})
		default:
			changes = append(changes, UnitChange{Kind: ChangeModified, Unit: u, Previous: p})
		}
	}
	byCtx := map[string][]*Unit{}
	for i := range old.Units {
		u := &old.Units[i]
		if !u.Obsolete() && !seen[u.Key()] {
			removed = append(removed, u)
			if u.ID == "" {
				byCtx[u.Context] = append(byCtx[u.Context], u)
			}
		}
	}
	used := map[*Unit]bool{}
	for i := range changes {
		c := &changes[i]
		if c.Kind != ChangeAdded || c.Unit.ID != "" {
			continue
		}
		var best *Unit
		score := 0.0
		for _, r := range byCtx[c.Unit.Context] {
			if used[r] {
				continue
			}
			if s := Similarity(c.Unit.Source, r.Source); s > score {
				best, score = r, s
			}
		}
		if best != nil && score >= 0.7 {
			used[best] = true
			c.Kind, c.Previous, c.BySimilarity = ChangeModified, best, true
		}
	}
	kept := removed[:0]
	for _, r := range removed {
		if !used[r] {
			kept = append(kept, r)
		}
	}
	return changes, kept
}

// Similarity is the Dice coefficient over character trigrams.
func Similarity(a, b string) float64 {
	grams := func(s string) map[string]int {
		r := []rune(" " + strings.ToLower(s) + " ")
		m := map[string]int{}
		for i := 0; i+3 <= len(r); i++ {
			m[string(r[i:i+3])]++
		}
		return m
	}
	ga, gb := grams(a), grams(b)
	inter, na, nb := 0, 0, 0
	for k, v := range ga {
		na += v
		if w, ok := gb[k]; ok {
			inter += min(v, w)
		}
	}
	for _, v := range gb {
		nb += v
	}
	if na+nb == 0 {
		return 0
	}
	return 2 * float64(inter) / float64(na+nb)
}
