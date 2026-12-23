// Package snapshot holds the airspaces of each source's last load.
package snapshot

import (
	"cmp"
	"iter"
	"slices"
	"sort"

	"bwawan.com/air/internal/airspace"
)

// Snapshot is every airspace air holds from one load of a source.
type Snapshot struct {
	load      airspace.Load
	airspaces []airspace.Airspace    // in order of ID
	boxes     []airspace.BoundingBox // each airspace's own, at its index
}

func New(load airspace.Load, airspaces []airspace.Airspace) Snapshot {
	inOrder := slices.Clone(airspaces)
	slices.SortFunc(inOrder, func(a, b airspace.Airspace) int {
		return cmp.Compare(a.ID(), b.ID())
	})
	boxes := make([]airspace.BoundingBox, len(inOrder))
	for i, a := range inOrder {
		boxes[i] = a.LateralBoundary().BoundingBox()
	}
	return Snapshot{load: load, airspaces: inOrder, boxes: boxes}
}

func (s Snapshot) Load() airspace.Load { return s.load }

func (s Snapshot) Airspaces() iter.Seq[airspace.Airspace] { return slices.Values(s.airspaces) }

func (s Snapshot) repeatsAnID() bool {
	for i := 1; i < len(s.airspaces); i++ {
		if s.airspaces[i].ID() == s.airspaces[i-1].ID() {
			return true
		}
	}
	return false
}

func (s Snapshot) matches(query Query) iter.Seq[airspace.Airspace] {
	return func(yield func(airspace.Airspace) bool) {
		for i := s.firstAfter(query.After); i < len(s.airspaces); i++ {
			if s.isMatch(i, query.Box) && !yield(s.airspaces[i]) {
				return
			}
		}
	}
}

func (s Snapshot) firstAfter(id airspace.ID) int {
	return sort.Search(len(s.airspaces), func(i int) bool { return s.airspaces[i].ID() > id })
}

// isMatch tests the box of the airspace at index i first, far cheaper than its lateral boundary.
func (s Snapshot) isMatch(i int, box airspace.BoundingBox) bool {
	return s.boxes[i].Intersects(box) && s.airspaces[i].LateralBoundary().Intersects(box)
}
