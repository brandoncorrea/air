package airspace

import "errors"

// Airspace is one defined region of the airspace, and where its data came from.
type Airspace struct {
	id                    ID
	distinguisher         string
	kind                  Kind
	lateralBoundary       LateralBoundary
	verticalLimits        VerticalLimits
	authorizationAltitude Altitude
	effectiveWindow       Window
	schedule              Schedule
	provenance            Provenance
}

// Definition is what a source's record says an airspace is.
type Definition struct {
	// Distinguisher tells apart records that share a source identifier, like the areas of
	// one TFR, and is empty where none do. Changing it changes the airspace's ID.
	Distinguisher string

	Kind            Kind
	LateralBoundary LateralBoundary
	EffectiveWindow Window
	Schedule        Schedule

	// A UAS facility map cell has an AuthorizationAltitude, and any other airspace has
	// VerticalLimits. Neither can have both.
	VerticalLimits        VerticalLimits
	AuthorizationAltitude Altitude // 0 ft AGL where none is pre-approved
}

func New(definition Definition, provenance Provenance) (Airspace, error) {
	if err := errors.Join(definition.check(), provenance.requireFields()); err != nil {
		return Airspace{}, err
	}
	return Airspace{
		id:                    newID(provenance.Source, provenance.SourceIdentifier, definition.Distinguisher),
		distinguisher:         definition.Distinguisher,
		kind:                  definition.Kind,
		lateralBoundary:       definition.LateralBoundary,
		verticalLimits:        definition.VerticalLimits,
		authorizationAltitude: definition.AuthorizationAltitude,
		effectiveWindow:       definition.EffectiveWindow,
		schedule:              definition.Schedule,
		provenance:            provenance.inUTC(),
	}, nil
}

func (a Airspace) ID() ID { return a.id }

// Distinguisher is the part of the ID that its provenance doesn't hold.
func (a Airspace) Distinguisher() string { return a.distinguisher }

func (a Airspace) Kind() Kind { return a.kind }

func (a Airspace) LateralBoundary() LateralBoundary { return a.lateralBoundary }

// VerticalLimits returns false for a UAS facility map cell, which has none.
func (a Airspace) VerticalLimits() (VerticalLimits, bool) {
	return a.verticalLimits, a.verticalLimits != (VerticalLimits{})
}

// AuthorizationAltitude returns false for any airspace but a UAS facility map cell.
func (a Airspace) AuthorizationAltitude() (Altitude, bool) {
	return a.authorizationAltitude, a.authorizationAltitude != (Altitude{})
}

func (a Airspace) EffectiveWindow() Window { return a.effectiveWindow }

func (a Airspace) Schedule() Schedule { return a.schedule }

func (a Airspace) Provenance() Provenance { return a.provenance }

func (d Definition) check() error {
	var problems []error
	if d.Kind == 0 {
		problems = append(problems, errors.New("airspace has no kind"))
	}
	if d.LateralBoundary.isUnset() {
		problems = append(problems, errors.New("airspace has no lateral boundary"))
	}
	if err := d.checkAltitudes(); err != nil {
		problems = append(problems, err)
	}
	if err := d.checkTimes(); err != nil {
		problems = append(problems, err)
	}
	return errors.Join(problems...)
}

func (d Definition) checkAltitudes() error {
	hasVerticalLimits := d.VerticalLimits != (VerticalLimits{})
	hasAuthorizationAltitude := d.AuthorizationAltitude != (Altitude{})

	if d.Kind == UASFacilityMapCell {
		if hasVerticalLimits {
			return errors.New("UAS facility map cell has vertical limits, which only other kinds of airspace have")
		}
		if !hasAuthorizationAltitude {
			return errors.New("UAS facility map cell has no authorization altitude")
		}
		return nil
	}

	if hasAuthorizationAltitude {
		return errors.New("airspace has an authorization altitude, but isn't a UAS facility map cell")
	}
	if !hasVerticalLimits {
		return errors.New("airspace has no vertical limits")
	}
	return nil
}

func (d Definition) checkTimes() error {
	if d.EffectiveWindow == (Window{}) {
		return errors.New("airspace has no effective window")
	}
	if d.Schedule.isNeverInEffectWithin(d.EffectiveWindow) {
		return errors.New("airspace is never in effect: its schedule's windows and recurring hours " +
			"all fall outside its effective window, and it is not in effect at other times")
	}
	return nil
}
