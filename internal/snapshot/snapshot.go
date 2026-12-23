// Package snapshot holds the airspaces of each source's last load.
package snapshot

import (
	"iter"
	"slices"

	"bwawan.com/air/internal/airspace"
)

// Snapshot is every airspace air holds from one load of a source.
type Snapshot struct {
	load      airspace.Load
	airspaces []airspace.Airspace
}

func New(load airspace.Load, airspaces []airspace.Airspace) Snapshot {
	return Snapshot{load: load, airspaces: slices.Clone(airspaces)}
}

func (s Snapshot) Airspaces() iter.Seq[airspace.Airspace] { return slices.Values(s.airspaces) }
