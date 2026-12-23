# air-d1x.7 — Build airspace entities with provenance

## D1. The ID is a hash of the source, its identifier and a distinguisher

The ID holds nothing that changes between loads, so a new edition, load time or boundary
keeps it. Ten `FAA_ID`s name two drone security records each, and one TFR has several areas,
so a source's identifier alone would merge different records. `Definition.Distinguisher` is
what the adapter adds for them, and provenance keeps the identifier as the source wrote it.

- The security loader (air-1md.11) distinguishes by more than the boundary: one of the pairs
  differs only in `Airspace`. Its IDs then change when what it hashes does, as air-1md.1's
  ruling 7 accepts.
- The TFR loader (air-1md.9) distinguishes by area and issue date, since NOTAM numbers repeat.
- `New` sees one record, so it can't tell that two share an ID. Whoever holds a whole load
  must reject that (air-lny.3).

The hash is opaque, so no client parses it and any identifier is safe in a URL. Weighed: a
readable `source:identifier`, which needs escaping; and hashing the boundary for every
source, which would change an ID with each correction to its airspace.

## D2. A UAS facility map cell has an authorization altitude and no vertical limits

Every other kind has vertical limits and no authorization altitude, and `New` rejects a mix.
A `CEILING` can't then be read as a ceiling, nor a restriction's ceiling as permission to
fly. Zero is kept as 0 ft AGL, set, and apart from absent. Weighed: a separate type for
cells, which the store, the search and the encoder would each need a second path for.

## D3. Kinds are only as fine as the bead's list

There is no field for a class, or for which special use airspace a record is, though a client
needs both. Neither is loaded until its source has true boundaries (R31), and how to read
their codes isn't confirmed, so the bead that loads each adds the field. Special flight
rules areas (R30) get their kind with their loader too.

## D4. An airspace that is never in effect is an error

Changes what a client is told about airspace, by failing a record instead of serving it as
not in effect. A schedule not in effect at other times, whose windows and recurring hours all
fall outside the effective window, is more likely misread than meant. This closes what
air-d1x.5 D4 left open, and counts recurring hours as air-d1x.6 does. What a load does with
the record is air-1md.4's to rule.

## D5. What is missing is an error, except a schedule

An airspace needs a kind, a lateral boundary, its altitudes, an effective window and all of
its provenance. Three of these reach past this bead:

- **No lateral boundary.** 17 of 49 TFRs had none. air-ja0.1 hasn't ruled their form, so they
  can't be built yet, and an error can't pass for "no TFR here".
- **No effective date.** `DoD_Mar_13` states none, only when the layer was last edited.
  air-1md.11 has to settle what to say there.
- **No start.** `DoD_Mar_13` has no date fields at all, and an effective window needs a
  start, so air-1md.11 has to settle that too rather than invent one. The part-time layer
  has `ACTIVETIME` and `ENDTIME`.

A schedule left out can't be told from one that is possibly in effect throughout, and reads
as that (air-d1x.5 D1).
