package airspace

// Kind is what an airspace is. Its zero value is a kind nobody set.
type Kind int

const (
	ClassAirspace Kind = iota + 1
	SpecialUseAirspace
	TFR
	NationalSecurityUASRestriction
	UASFacilityMapCell
)
