package snapshot

import (
	"context"
	"fmt"
	"iter"

	"bwawan.com/air/internal/airspace"
)

// Query asks a store for the airspaces of Source that share any point with Box. After is the ID
// of the last airspace on the page before, and is empty for the first page.
type Query struct {
	Source airspace.Source
	Box    airspace.BoundingBox
	After  airspace.ID
}

// Search yields each airspace that query matches, in order of ID. A page is as many as its caller
// takes. A caller that filters the results, by time for one, takes until enough are left, so that
// an empty page still means no more matches.
//
// The last result is an error, with no airspace, when Search can't vouch for the whole answer:
// ErrStale or ErrNeverLoaded unless the source is fresh as the search starts. It doesn't check
// that the source's coverage holds the query's box, so its caller must first.
func (s *Store) Search(ctx context.Context, query Query) iter.Seq2[airspace.Airspace, error] {
	return func(yield func(airspace.Airspace, error) bool) {
		fail := func(err error) {
			yield(airspace.Airspace{}, fmt.Errorf("search %q: %w", query.Source, err))
		}

		last, err := s.read(ctx, query.Source)
		if err != nil {
			fail(err)
			return
		}
		for match := range last.matches(query) {
			if err := ctx.Err(); err != nil {
				fail(err)
				return
			}
			if !yield(match, nil) {
				return
			}
		}
	}
}
