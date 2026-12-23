package airspace

import (
	"errors"
	"strings"
	"time"
)

// Provenance is where an airspace's data came from.
type Provenance struct {
	Source           Source
	SourceIdentifier string    // the source's own, which is never our ID
	EffectiveDate    time.Time // of the source's edition, or of the record where it has none
	LoadedAt         time.Time
}

// Source names a source, like "faa-tfr". Renaming one changes the ID of every airspace from it.
type Source string

func (p Provenance) inUTC() Provenance {
	return Provenance{
		Source:           p.Source,
		SourceIdentifier: p.SourceIdentifier,
		EffectiveDate:    p.EffectiveDate.UTC(),
		LoadedAt:         p.LoadedAt.UTC(),
	}
}

func (p Provenance) requireFields() error {
	var missing []error
	if strings.TrimSpace(string(p.Source)) == "" {
		missing = append(missing, errors.New("provenance has no source"))
	}
	if strings.TrimSpace(p.SourceIdentifier) == "" {
		missing = append(missing, errors.New("provenance has no source identifier"))
	}
	if p.EffectiveDate.IsZero() {
		missing = append(missing, errors.New("provenance has no effective date"))
	}
	if p.LoadedAt.IsZero() {
		missing = append(missing, errors.New("provenance has no load time"))
	}
	return errors.Join(missing...)
}
