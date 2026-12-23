package postgis

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"bwawan.com/air/internal/airspace"
)

// codec writes details as JSON. It writes an enumeration's value as its name, since the
// domain's own number for it can change.
type codec struct {
	marshalers   *json.Marshalers
	unmarshalers *json.Unmarshalers
}

func newCodec() codec {
	return joined(
		named(map[airspace.Kind]string{
			airspace.ClassAirspace:                  "class airspace",
			airspace.SpecialUseAirspace:             "special use airspace",
			airspace.TFR:                            "TFR",
			airspace.NationalSecurityUASRestriction: "national security UAS restriction",
			airspace.UASFacilityMapCell:             "UAS facility map cell",
		}),
		named(map[airspace.Unit]string{
			airspace.Feet:           "ft",
			airspace.HundredsOfFeet: "hundreds of ft",
		}),
		named(map[airspace.Reference]string{
			airspace.MeanSeaLevel:     "MSL",
			airspace.GroundLevel:      "AGL",
			airspace.StandardPressure: "standard pressure",
		}),
		named(map[airspace.Inclusivity]string{
			airspace.Inclusive: "inclusive",
			airspace.Exclusive: "exclusive",
		}),
		named(map[airspace.EffectState]string{
			airspace.PossiblyInEffect: "possibly in effect",
			airspace.InEffect:         "in effect",
			airspace.NotInEffect:      "not in effect",
		}),
	)
}

func joined(codecs ...codec) codec {
	var all codec
	for _, c := range codecs {
		all.marshalers = json.JoinMarshalers(all.marshalers, c.marshalers)
		all.unmarshalers = json.JoinUnmarshalers(all.unmarshalers, c.unmarshalers)
	}
	return all
}

func named[T comparable](names map[T]string) codec {
	values := map[string]T{}
	for value, name := range names {
		values[name] = value
	}
	return codec{
		marshalers: json.MarshalFunc(func(value T) ([]byte, error) {
			name, isNamed := names[value]
			if !isNamed {
				return nil, fmt.Errorf("%T %v has no name", value, value)
			}
			return json.Marshal(name)
		}),
		unmarshalers: json.UnmarshalFunc(func(text []byte, value *T) error {
			var name string
			if err := json.Unmarshal(text, &name); err != nil {
				return err
			}
			named, isNamed := values[name]
			if !isNamed {
				return fmt.Errorf("%q names no %T", name, *value)
			}
			*value = named
			return nil
		}),
	}
}

func (c codec) encodeDetails(a airspace.Airspace) ([]byte, error) {
	encoded, err := detailsOf(a)
	if err != nil {
		return nil, err
	}
	return json.Marshal(encoded, json.WithMarshalers(c.marshalers))
}

func (c codec) readAirspace(row pgx.CollectableRow) (airspace.Airspace, error) {
	var id airspace.ID
	var boundaryWKB, encoded []byte
	if err := row.Scan(&id, &boundaryWKB, &encoded); err != nil {
		return airspace.Airspace{}, err
	}
	read, err := c.decodeAirspace(boundaryWKB, encoded)
	if err != nil {
		return airspace.Airspace{}, fmt.Errorf("airspace %s: %w", id, err)
	}
	if read.ID() != id {
		return airspace.Airspace{}, fmt.Errorf("airspace %s: its record makes the ID %s", id, read.ID())
	}
	return read, nil
}

func (c codec) decodeAirspace(boundaryWKB, encoded []byte) (airspace.Airspace, error) {
	boundary, err := airspace.LateralBoundaryFromWKB(boundaryWKB)
	if err != nil {
		return airspace.Airspace{}, err
	}
	decoded, err := c.decodeDetails(encoded)
	if err != nil {
		return airspace.Airspace{}, err
	}
	return decoded.airspaceWithin(boundary)
}

// decodeDetails refuses a record that wouldn't be written again just as it is. JSON drops a
// member it doesn't know and reads a missing one as zero, which could lower a ceiling to 0 ft.
func (c codec) decodeDetails(encoded jsontext.Value) (details, error) {
	var decoded details
	err := json.Unmarshal(encoded, &decoded, json.WithUnmarshalers(c.unmarshalers))
	if err != nil {
		return details{}, err
	}
	var again jsontext.Value
	again, err = json.Marshal(decoded, json.WithMarshalers(c.marshalers))
	if err != nil {
		return details{}, err
	}

	if err := errors.Join(encoded.Canonicalize(), again.Canonicalize()); err != nil {
		return details{}, err
	}
	if !bytes.Equal(encoded, again) {
		return details{}, errors.New("its record isn't in the form this version writes")
	}
	return decoded, nil
}
