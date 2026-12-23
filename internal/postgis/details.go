package postgis

import (
	"errors"
	"time"

	"bwawan.com/air/internal/airspace"
)

// details are what the database holds of an airspace besides its ID and lateral boundary.
type details struct {
	Kind                  airspace.Kind  `json:"kind"`
	Distinguisher         string         `json:"distinguisher"`
	VerticalLimits        verticalLimits `json:"vertical_limits,omitzero"`
	AuthorizationAltitude altitude       `json:"authorization_altitude,omitzero"`
	EffectiveWindow       window         `json:"effective_window"`
	Schedule              schedule       `json:"schedule"`
	Provenance            provenance     `json:"provenance"`
}

type provenance struct {
	Source           airspace.Source `json:"source"`
	SourceIdentifier string          `json:"source_identifier"`
	EffectiveDate    time.Time       `json:"effective_date"`
	LoadedAt         time.Time       `json:"loaded_at"`
}

func detailsOf(a airspace.Airspace) (details, error) {
	times, err := scheduleOf(a.Schedule())
	if err != nil {
		return details{}, err
	}
	encoded := details{
		Kind:            a.Kind(),
		Distinguisher:   a.Distinguisher(),
		EffectiveWindow: windowOf(a.EffectiveWindow()),
		Schedule:        times,
		Provenance:      provenance(a.Provenance()),
	}
	if limits, hasLimits := a.VerticalLimits(); hasLimits {
		encoded.VerticalLimits = verticalLimitsOf(limits)
	}
	if authorized, hasAltitude := a.AuthorizationAltitude(); hasAltitude {
		encoded.AuthorizationAltitude = altitudeOf(authorized)
	}
	return encoded, nil
}

func (d details) airspaceWithin(boundary airspace.LateralBoundary) (airspace.Airspace, error) {
	effectiveWindow, windowErr := d.EffectiveWindow.value()
	times, scheduleErr := d.Schedule.value()
	if err := errors.Join(windowErr, scheduleErr); err != nil {
		return airspace.Airspace{}, err
	}
	definition := airspace.Definition{
		Distinguisher:   d.Distinguisher,
		Kind:            d.Kind,
		LateralBoundary: boundary,
		EffectiveWindow: effectiveWindow,
		Schedule:        times,
	}
	if err := d.setAltitudes(&definition); err != nil {
		return airspace.Airspace{}, err
	}
	return airspace.New(definition, airspace.Provenance(d.Provenance))
}

func (d details) setAltitudes(definition *airspace.Definition) error {
	var err error
	if d.Kind == airspace.UASFacilityMapCell {
		definition.AuthorizationAltitude, err = d.AuthorizationAltitude.value()
	} else {
		definition.VerticalLimits, err = d.VerticalLimits.value()
	}
	return err
}
