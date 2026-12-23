package airspace

import "errors"

// Floor is an airspace's lower vertical limit.
type Floor struct {
	kind        floorKind
	altitude    Altitude
	inclusivity Inclusivity
}

// floorKind's zero value is a floor nobody set.
type floorKind int

const (
	floorAtSurface floorKind = iota + 1
	floorAtAltitude
)

// Inclusivity is whether an airspace includes the altitude its floor or ceiling is at. Its
// zero value is the larger airspace.
type Inclusivity int

const (
	Inclusive Inclusivity = iota
	Exclusive
)

func Surface() Floor {
	return Floor{kind: floorAtSurface}
}

func NewFloor(altitude Altitude, inclusivity Inclusivity) (Floor, error) {
	if altitude == (Altitude{}) {
		return Floor{}, errors.New("floor has no altitude")
	}
	if altitude.isAtGround() {
		return Surface(), nil
	}
	return Floor{kind: floorAtAltitude, altitude: altitude, inclusivity: inclusivity}, nil
}

func (f Floor) IsSurface() bool { return f.kind == floorAtSurface }

// Altitude returns false for the surface.
func (f Floor) Altitude() (Altitude, bool) { return f.altitude, f.kind == floorAtAltitude }

// Inclusivity returns false for the surface.
func (f Floor) Inclusivity() (Inclusivity, bool) { return f.inclusivity, f.kind == floorAtAltitude }
