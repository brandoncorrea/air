package airspace

import (
	"errors"
	"strings"
)

// Ceiling is an airspace's upper vertical limit.
type Ceiling struct {
	kind              ceilingKind
	altitude          Altitude
	inclusivity       Inclusivity
	unspecifiedReason string
}

// ceilingKind's zero value is a ceiling nobody set.
type ceilingKind int

const (
	ceilingAtAltitude ceilingKind = iota + 1
	ceilingUnlimited
	ceilingUnspecified
)

func NewCeiling(altitude Altitude, inclusivity Inclusivity) (Ceiling, error) {
	if altitude == (Altitude{}) {
		return Ceiling{}, errors.New("ceiling has no altitude")
	}
	if altitude.isAtGround() {
		return Ceiling{}, errors.New("ceiling is at the surface, which leaves no airspace")
	}
	return Ceiling{kind: ceilingAtAltitude, altitude: altitude, inclusivity: inclusivity}, nil
}

func UnlimitedCeiling() Ceiling {
	return Ceiling{kind: ceilingUnlimited}
}

// UnspecifiedCeiling is for an airspace whose source gives it no ceiling. The reason says
// what the source gives instead.
func UnspecifiedCeiling(reason string) (Ceiling, error) {
	if strings.TrimSpace(reason) == "" {
		return Ceiling{}, errors.New("unspecified ceiling has no reason")
	}
	return Ceiling{kind: ceilingUnspecified, unspecifiedReason: reason}, nil
}

// Altitude returns false for a ceiling that is unlimited or unspecified.
func (c Ceiling) Altitude() (Altitude, bool) { return c.altitude, c.kind == ceilingAtAltitude }

// Inclusivity returns false for a ceiling that is unlimited or unspecified.
func (c Ceiling) Inclusivity() (Inclusivity, bool) {
	return c.inclusivity, c.kind == ceilingAtAltitude
}

func (c Ceiling) IsUnlimited() bool { return c.kind == ceilingUnlimited }

// UnspecifiedReason returns false for a ceiling its source specifies.
func (c Ceiling) UnspecifiedReason() (string, bool) {
	return c.unspecifiedReason, c.kind == ceilingUnspecified
}
