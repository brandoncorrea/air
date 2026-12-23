package airspace

import "fmt"

// lowestFeetMSL is just below the shore of the Dead Sea, the lowest land on earth. It keeps
// a source's sentinel, like -9998, from passing for an altitude.
const lowestFeetMSL = -1500

// Altitude is a vertical distance with its unit and reference.
type Altitude struct {
	value int
	scale scale
}

// scale is what an altitude's value counts, and from where. Two altitudes compare only on
// one scale.
type scale struct {
	unit      Unit
	reference Reference
}

type Unit int

const (
	Feet Unit = iota + 1
	HundredsOfFeet
)

type Reference int

const (
	MeanSeaLevel Reference = iota + 1
	GroundLevel
	StandardPressure
)

func FeetMSL(feet int) (Altitude, error) {
	if feet < lowestFeetMSL {
		return Altitude{}, fmt.Errorf(
			"%d ft MSL is below %d ft MSL, lower than any land", feet, lowestFeetMSL)
	}
	return Altitude{value: feet, scale: scale{Feet, MeanSeaLevel}}, nil
}

func FeetAGL(feet int) (Altitude, error) {
	if feet < 0 {
		return Altitude{}, fmt.Errorf("%d ft AGL is below the ground", feet)
	}
	return Altitude{value: feet, scale: scale{Feet, GroundLevel}}, nil
}

func FlightLevel(level int) (Altitude, error) {
	if level <= 0 {
		return Altitude{}, fmt.Errorf("flight level %d is not above zero", level)
	}
	return Altitude{value: level, scale: scale{HundredsOfFeet, StandardPressure}}, nil
}

func (a Altitude) Value() int { return a.value }

func (a Altitude) Unit() Unit { return a.scale.unit }

func (a Altitude) Reference() Reference { return a.scale.reference }

func (a Altitude) String() string {
	switch a.scale.reference {
	case MeanSeaLevel:
		return fmt.Sprintf("%d ft MSL", a.value)
	case GroundLevel:
		return fmt.Sprintf("%d ft AGL", a.value)
	case StandardPressure:
		return fmt.Sprintf("FL%03d", a.value)
	}
	return "no altitude"
}

func (a Altitude) isAtGround() bool {
	return a.scale.reference == GroundLevel && a.value == 0
}
