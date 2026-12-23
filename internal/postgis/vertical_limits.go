package postgis

import (
	"errors"
	"fmt"

	"bwawan.com/air/internal/airspace"
)

type verticalLimits struct {
	Floor   floor   `json:"floor"`
	Ceiling ceiling `json:"ceiling"`
}

// floor is the surface, or at an altitude.
type floor struct {
	IsSurface bool  `json:"is_surface,omitzero"`
	At        limit `json:"at,omitzero"`
}

// ceiling is unlimited, unspecified for a reason, or at an altitude.
type ceiling struct {
	IsUnlimited       bool   `json:"is_unlimited,omitzero"`
	UnspecifiedReason string `json:"unspecified_reason,omitzero"`
	At                limit  `json:"at,omitzero"`
}

type limit struct {
	altitude
	Inclusivity airspace.Inclusivity `json:"inclusivity"`
}

type altitude struct {
	Value int `json:"value"`
	scale
}

type scale struct {
	Unit      airspace.Unit      `json:"unit"`
	Reference airspace.Reference `json:"reference"`
}

func verticalLimitsOf(l airspace.VerticalLimits) verticalLimits {
	return verticalLimits{Floor: floorOf(l.Floor()), Ceiling: ceilingOf(l.Ceiling())}
}

func floorOf(f airspace.Floor) floor {
	at, hasAltitude := f.Altitude()
	if !hasAltitude {
		return floor{IsSurface: true}
	}
	inclusivity, _ := f.Inclusivity()
	return floor{At: limit{altitude: altitudeOf(at), Inclusivity: inclusivity}}
}

func ceilingOf(c airspace.Ceiling) ceiling {
	at, hasAltitude := c.Altitude()
	if !hasAltitude {
		reason, _ := c.UnspecifiedReason()
		return ceiling{IsUnlimited: c.IsUnlimited(), UnspecifiedReason: reason}
	}
	inclusivity, _ := c.Inclusivity()
	return ceiling{At: limit{altitude: altitudeOf(at), Inclusivity: inclusivity}}
}

func altitudeOf(a airspace.Altitude) altitude {
	return altitude{Value: a.Value(), Unit: a.Unit(), Reference: a.Reference()}
}

func (l verticalLimits) value() (airspace.VerticalLimits, error) {
	floor, floorErr := l.Floor.value()
	ceiling, ceilingErr := l.Ceiling.value()
	if err := errors.Join(floorErr, ceilingErr); err != nil {
		return airspace.VerticalLimits{}, err
	}
	return airspace.NewVerticalLimits(floor, ceiling)
}

func (f floor) value() (airspace.Floor, error) {
	if f.IsSurface {
		return airspace.Surface(), nil
	}
	at, err := f.At.value()
	if err != nil {
		return airspace.Floor{}, fmt.Errorf("floor: %w", err)
	}
	return airspace.NewFloor(at, f.At.Inclusivity)
}

func (c ceiling) value() (airspace.Ceiling, error) {
	if c.IsUnlimited {
		return airspace.UnlimitedCeiling(), nil
	}
	if c.UnspecifiedReason != "" {
		return airspace.UnspecifiedCeiling(c.UnspecifiedReason)
	}
	at, err := c.At.value()
	if err != nil {
		return airspace.Ceiling{}, fmt.Errorf("ceiling: %w", err)
	}
	return airspace.NewCeiling(at, c.At.Inclusivity)
}

func (a altitude) value() (airspace.Altitude, error) {
	switch a.scale {
	case scale{airspace.Feet, airspace.MeanSeaLevel}:
		return airspace.FeetMSL(a.Value)
	case scale{airspace.Feet, airspace.GroundLevel}:
		return airspace.FeetAGL(a.Value)
	case scale{airspace.HundredsOfFeet, airspace.StandardPressure}:
		return airspace.FlightLevel(a.Value)
	}
	return airspace.Altitude{}, errors.New("no altitude has its unit and reference")
}
