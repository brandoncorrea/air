package airspace

import (
	"errors"
	"fmt"
)

// VerticalLimits are an airspace's floor and ceiling, each as its source published it.
type VerticalLimits struct {
	floor   Floor
	ceiling Ceiling
}

func NewVerticalLimits(floor Floor, ceiling Ceiling) (VerticalLimits, error) {
	if err := requireFloorAndCeiling(floor, ceiling); err != nil {
		return VerticalLimits{}, err
	}
	if err := checkFloorAgainstCeiling(floor, ceiling); err != nil {
		return VerticalLimits{}, err
	}
	return VerticalLimits{floor: floor, ceiling: ceiling}, nil
}

func (l VerticalLimits) Floor() Floor { return l.floor }

func (l VerticalLimits) Ceiling() Ceiling { return l.ceiling }

func requireFloorAndCeiling(floor Floor, ceiling Ceiling) error {
	var missing []error
	if floor == (Floor{}) {
		missing = append(missing, errors.New("vertical limits have no floor"))
	}
	if ceiling == (Ceiling{}) {
		missing = append(missing, errors.New("vertical limits have no ceiling"))
	}
	return errors.Join(missing...)
}

// checkFloorAgainstCeiling passes a pair it can't compare: only terrain data relates AGL to
// MSL, and a flight level has no fixed geometric height. The surface and a ceiling with no
// altitude do compare, as equal, and pass only because both hold Inclusive, the zero value.
func checkFloorAgainstCeiling(floor Floor, ceiling Ceiling) error {
	bottom, top := floor.altitude, ceiling.altitude
	if bottom.scale != top.scale {
		return nil
	}

	if bottom.value > top.value {
		return fmt.Errorf("floor %v is above ceiling %v", bottom, top)
	}
	bothInclude := floor.inclusivity == Inclusive && ceiling.inclusivity == Inclusive
	if bottom.value == top.value && !bothInclude {
		return fmt.Errorf("floor and ceiling are both at %v, and don't both include it", bottom)
	}
	return nil
}
