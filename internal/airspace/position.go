// Package airspace models the airspace air answers with, free of HTTP and GeoJSON.
package airspace

import (
	"errors"
	"fmt"
	"math"

	"bwawan.com/air/internal/geodesic"
)

// Longitude is in decimal degrees on WGS 84, positive east.
type Longitude float64

// Latitude is in decimal degrees on WGS 84, positive north.
type Latitude float64

// Position is a point on the earth's surface, always in range.
type Position struct {
	longitude Longitude
	latitude  Latitude
}

func NewPosition(longitude Longitude, latitude Latitude) (Position, error) {
	if err := errors.Join(longitude.checkRange(), latitude.checkRange()); err != nil {
		return Position{}, err
	}
	return Position{longitude: longitude, latitude: latitude}, nil
}

func (p Position) Longitude() Longitude { return p.longitude }

func (p Position) Latitude() Latitude { return p.latitude }

// String is in GeoJSON's order, longitude first.
func (p Position) String() string {
	return fmt.Sprintf("[%v, %v]", p.longitude, p.latitude)
}

func (p Position) point() geodesic.Point {
	return geodesic.Point{Longitude: float64(p.longitude), Latitude: float64(p.latitude)}
}

func (l Longitude) checkRange() error {
	if math.Abs(float64(l)) <= 180 { // false for NaN
		return nil
	}
	return fmt.Errorf("longitude %v is outside ±180°", l)
}

func (l Latitude) checkRange() error {
	if math.Abs(float64(l)) <= 90 { // false for NaN
		return nil
	}
	return fmt.Errorf("latitude %v is outside ±90°", l)
}
