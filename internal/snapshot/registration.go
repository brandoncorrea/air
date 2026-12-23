package snapshot

import (
	"errors"
	"fmt"
	"strings"

	"bwawan.com/air/internal/airspace"
)

// Registration is what a Store must know of a source before it holds any of its data. Every
// field is required.
type Registration struct {
	Source     airspace.Source
	MaximumAge airspace.MaximumAge
	Coverage   airspace.Coverage

	// The fewest airspaces a load may have, and the most of the last load's it may lose: 0.2 is
	// a fifth of them. Swap checks neither.
	MinimumCount    int
	ShrinkThreshold float64
}

func (r Registration) problems() []error {
	var problems []error
	if strings.TrimSpace(string(r.Source)) == "" {
		problems = append(problems, errors.New("source has no name"))
	}
	if err := r.MaximumAge.Validate(); err != nil {
		problems = append(problems, err)
	}
	if r.Coverage.IsUnset() {
		problems = append(problems, errors.New("source has no coverage"))
	}
	if r.MinimumCount <= 0 {
		problems = append(problems, fmt.Errorf("minimum count is %d, not above zero", r.MinimumCount))
	}
	if !isShareOfALoad(r.ShrinkThreshold) {
		problems = append(problems,
			fmt.Errorf("shrink threshold is %v, not between 0 and 1", r.ShrinkThreshold))
	}
	return problems
}

func isShareOfALoad(threshold float64) bool { return threshold > 0 && threshold < 1 }
