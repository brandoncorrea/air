// Package geodesic measures along the shortest lines on the WGS 84 ellipsoid.
//
// The formulae and their symbols are T. Vincenty's, from "Direct and Inverse Solutions of
// Geodesics on the Ellipsoid with Application of Nested Equations", Survey Review XXIII, 176
// (1975), with the series he shortened in Survey Review XXIII, 180 (1976).
package geodesic

import (
	"errors"
	"math"
)

// WGS 84's defining parameters (NGA.STND.0036).
const (
	semiMajorAxisMeters = 6_378_137.0
	flattening          = 1 / 298.257223563
	semiMinorAxisMeters = semiMajorAxisMeters * (1 - flattening)
)

// rounds of an iteration that gains at least two digits in each, so float64s stop changing.
const rounds = 8

// Point is in degrees. Its longitude may lie past ±180°, so that a line across the
// antimeridian stays in one piece.
type Point struct{ Longitude, Latitude float64 }

// Travel follows a geodesic from a point, and says where it ends and its azimuth there.
// Azimuths are in radians clockwise from north.
func Travel(from Point, azimuth, meters float64) (to Point, arrivalAzimuth float64) {
	sinAlpha1, cosAlpha1 := math.Sincos(azimuth)
	sinU1, cosU1 := math.Sincos(reducedLatitude(from))
	sigma1 := math.Atan2(sinU1, cosU1*cosAlpha1)

	g := newLine(cosU1 * sinAlpha1)
	sigma := g.sigmaAfter(meters, sigma1)
	sinSigma, cosSigma := math.Sincos(sigma)

	northward := cosU1*cosSigma*cosAlpha1 - sinU1*sinSigma
	latitude := math.Atan2(
		sinU1*cosSigma+cosU1*sinSigma*cosAlpha1,
		(1-flattening)*math.Hypot(g.sinAlpha, northward))
	lambda := math.Atan2(sinSigma*sinAlpha1, cosU1*cosSigma-sinU1*sinSigma*cosAlpha1)
	longitudeDifference := lambda - g.longitudeCorrection(sigma, math.Cos(2*sigma1+sigma))

	return Point{
		Longitude: from.Longitude + degrees(longitudeDifference),
		Latitude:  degrees(latitude),
	}, math.Atan2(g.sinAlpha, northward)
}

// OnCircle finds the point on a circle that lies at an azimuth from its center, and the
// circle's own azimuth there, run clockwise.
func OnCircle(center Point, radiusMeters, azimuthFromCenter float64) (at Point, azimuth float64) {
	at, outward := Travel(center, azimuthFromCenter, radiusMeters)
	return at, outward + math.Pi/2 // a circle crosses its radii squarely, by Gauss's lemma
}

// Between measures the geodesic from one point to another, the short way round, by its azimuth
// at the first and its length. It rejects points over a quarter of the globe apart, since the
// formulae fail for some that are nearly opposite.
func Between(from, to Point) (azimuth, meters float64, err error) {
	sinU1, cosU1 := math.Sincos(reducedLatitude(from))
	sinU2, cosU2 := math.Sincos(reducedLatitude(to))
	longitudeDifference := radians(math.Remainder(to.Longitude-from.Longitude, 360))

	apart := math.Acos(sinU1*sinU2 + cosU1*cosU2*math.Cos(longitudeDifference))
	if apart > math.Pi/2 {
		return 0, 0, errors.New("points are over a quarter of the globe apart")
	}

	var g line
	var sigma, cos2SigmaM float64
	lambda := longitudeDifference
	for range rounds {
		sinLambda, cosLambda := math.Sincos(lambda)
		eastward := cosU2 * sinLambda
		northward := cosU1*sinU2 - sinU1*cosU2*cosLambda
		azimuth = math.Atan2(eastward, northward)

		g = newLine(cosU1 * math.Sin(azimuth))
		sigma = math.Atan2(math.Hypot(eastward, northward), sinU1*sinU2+cosU1*cosU2*cosLambda)
		sigma1 := math.Atan2(sinU1, cosU1*math.Cos(azimuth))
		cos2SigmaM = math.Cos(2*sigma1 + sigma)
		lambda = longitudeDifference + g.longitudeCorrection(sigma, cos2SigmaM)
	}
	return azimuth, semiMinorAxisMeters * g.a * (sigma - g.sigmaCorrection(sigma, cos2SigmaM)), nil
}

// Direction is which way an azimuth points from here on a plane of longitude and latitude,
// where a degree of longitude is as long as one of latitude. Only its angle means anything.
func (p Point) Direction(azimuth float64) (east, north float64) {
	sinLatitude, cosLatitude := math.Sincos(radians(p.Latitude))
	sinAzimuth, cosAzimuth := math.Sincos(azimuth)

	const eccentricitySquared = flattening * (2 - flattening)
	meridianOverPrimeVerticalRadius := (1 - eccentricitySquared) /
		(1 - eccentricitySquared*sinLatitude*sinLatitude)
	return sinAzimuth * meridianOverPrimeVerticalRadius / cosLatitude, cosAzimuth
}

// line is a geodesic, known by its azimuth where it crosses the equator.
type line struct {
	sinAlpha float64
	a, b, c  float64 // Vincenty's A, B and C
}

func newLine(sinAlpha float64) line {
	cosSquaredAlpha := 1 - sinAlpha*sinAlpha
	c := flattening / 16 * cosSquaredAlpha * (4 + flattening*(4-3*cosSquaredAlpha))

	secondEccentricitySquared := 1/((1-flattening)*(1-flattening)) - 1
	root := math.Sqrt(1 + cosSquaredAlpha*secondEccentricitySquared)
	k1 := (root - 1) / (root + 1)
	return line{
		sinAlpha: sinAlpha,
		a:        (1 + k1*k1/4) / (1 - k1),
		b:        k1 * (1 - 3*k1*k1/8),
		c:        c,
	}
}

// sigmaAfter is the angle a distance covers on the auxiliary sphere.
func (g line) sigmaAfter(meters, sigma1 float64) float64 {
	onSphere := meters / (semiMinorAxisMeters * g.a)
	sigma := onSphere
	for range rounds {
		sigma = onSphere + g.sigmaCorrection(sigma, math.Cos(2*sigma1+sigma))
	}
	return sigma
}

// sigmaCorrection is Vincenty's Δσ.
func (g line) sigmaCorrection(sigma, cos2SigmaM float64) float64 {
	sinSigma, cosSigma := math.Sincos(sigma)
	squared := cos2SigmaM * cos2SigmaM
	return g.b * sinSigma * (cos2SigmaM + g.b/4*(cosSigma*(2*squared-1)-
		g.b/6*cos2SigmaM*(4*sinSigma*sinSigma-3)*(4*squared-3)))
}

// longitudeCorrection is how much less the longitude changes on the ellipsoid than on the
// auxiliary sphere, Vincenty's λ − L.
func (g line) longitudeCorrection(sigma, cos2SigmaM float64) float64 {
	sinSigma, cosSigma := math.Sincos(sigma)
	return (1 - g.c) * flattening * g.sinAlpha *
		(sigma + g.c*sinSigma*(cos2SigmaM+g.c*cosSigma*(2*cos2SigmaM*cos2SigmaM-1)))
}

func reducedLatitude(p Point) float64 {
	return math.Atan((1 - flattening) * math.Tan(radians(p.Latitude)))
}

func radians(degrees float64) float64 { return degrees * math.Pi / 180 }

func degrees(radians float64) float64 { return radians * 180 / math.Pi }
