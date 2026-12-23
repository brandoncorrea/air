# Glossary

These words mean exactly what this list says, everywhere: Go names, API fields,
comments, logs and docs. To name something a standard already named, use its term and
qualify it (`lateralBoundary`, `floorAGL`, `staleSource`). Don't invent a synonym, and
don't borrow another term from this list as a metaphor.

This list holds meanings, not behavior: limits, conversions, and how a check works
belong in the code and the standards. A change that adds a term or changes its meaning
updates the list.

## Airspace

| Word | Means only | Not |
|---|---|---|
| **airspace** | The physical volume aircraft fly in. *An* airspace is one defined region of it: a Class B, a restricted area, a TFR | This service, its store, or its dataset |
| **kind** | What an airspace is, as we tell them apart: class airspace, special use airspace, a TFR, a national security UAS restriction or a UAS facility map cell | Its class; AIXM's airspace type |
| **class** | An ICAO airspace class, A through G. The US uses all but F | A category in general (say "kind") |
| **restricted area** | The special use airspace designated `R-` (R-2508) | Airspace that limits flight some other way; a TFR |
| **special use airspace** | Airspace the FAA sets aside for activity that needs confining, or that limits other aircraft: a restricted area, a prohibited area, an MOA | Any airspace that limits flight |
| **TFR** | A temporary flight restriction, published by NOTAM | A restricted area; any NOTAM |
| **national security UAS restriction** | An FAA restriction on drones alone, standing or part-time, over a site like a military base | A TFR; a restricted area |
| **UAS facility map cell** | A square of an FAA UAS Facility Map, with its authorization altitude | A restriction; the airspace whose class it lies in |
| **lateral boundary** | An airspace's horizontal edge, as geometry | A trust boundary |
| **floor**, **ceiling** | An airspace's lower and upper vertical limits | A minimum or maximum in general |
| **vertical limit** | A floor or a ceiling: a value, its unit, and its reference, together | A bare number |
| **authorization altitude** | The highest altitude at which the FAA may authorize a drone without further review, or 0 ft AGL where it pre-approves none. The FAA's field calls it `CEILING` | A ceiling; the surface |
| **schedule** | When an airspace is in effect within its effective window: its windows and recurring hours, and its state at all other times | The effective window |
| **recurring hours** | Hours that start on given days of the week, by the clocks of an IANA time zone | A window, which happens once |
| **in effect** | Inside its effective window and, when it has one, its schedule | "Active", "valid", "activated" |
| **possibly in effect** | Inside its effective window, at a time when its source's data can't say whether it is in effect, like one left to a NOTAM or called intermittent | In effect; not in effect; stale |

## Vertical References

| Word | Means only | Not |
|---|---|---|
| **altitude** | A vertical distance, with its reference named. ICAO measures altitude from mean sea level, but FAA rules also use it above the ground ("400 feet AGL") | A bare number, or one whose reference is implied |
| **height** | A vertical distance above the ground or another named surface | A bare number |
| **MSL** | Measured from mean sea level | Measured from the ground (AGL) |
| **AGL** | Above ground level. AIXM writes it `SFC` | MSL |
| **flight level** | A surface of constant pressure on the standard datum (1013.25 hPa), in hundreds of feet (FL180) | A height in feet; it has no fixed geometric height |
| **surface** | The ground or water under an airspace, as its floor | Zero of any unit |
| **unlimited** | Said of a ceiling: its source says the airspace has no top | Unspecified |
| **unspecified** | Said of a ceiling: its source gives none, and we say why | Unlimited; a default, like 18,000 ft MSL |
| **inclusive**, **exclusive** | Whether an airspace includes the altitude its floor or ceiling is at | |

## GeoJSON (RFC 7946)

| Word | Means only | Not |
|---|---|---|
| **feature** | A GeoJSON `Feature` object (§3.2) | A capability of the product (say "capability" or "behavior"); a Gherkin `.feature` file or `Feature:` keyword |
| **geometry** | A GeoJSON geometry object (§3.1) | A whole feature; its vertical limits |
| **position** | `[longitude, latitude]`, in that order (§3.1.1) | A latitude-longitude pair |
| **linear ring** | A closed run of four or more positions whose first and last are identical (§3.1.6) | Any closed shape |
| **bounding box** | `[west, south, east, north]` (§5). West greater than east crosses the antimeridian | A polygon |
| **foreign member** | A member RFC 7946 doesn't define (§6.1) | A property |

## Data

| Word | Means only | Not |
|---|---|---|
| **source** | An authoritative publisher's dataset or feed that we load, like one of the FAA's | Our store; a request's origin; source code (say "source code") |
| **ID** | Our own identifier for an airspace, the same on every load | Its source's identifier, which is provenance |
| **effective date** | When a source's edition took effect, or one record where its source has no editions | When we loaded it; the start of an effective window |
| **provenance** | Where an airspace's data came from: its source, the source's identifier for it, the edition or effective date, and when we loaded it | A field a caller sets |
| **edition** | A source's data as published for one cycle, in effect from a stated date | A load; a version of air |
| **snapshot** | Every airspace air holds from one load of a source, replaced whole by the next | An edition, which several loads can hold |
| **maximum age** | How long after the last successful check a source's data is still fresh. An edition's also ends with its cycle | The poll interval; a cache's lifetime |
| **stale** | At its source's maximum age, or past it | Old but inside its maximum age; never loaded |
| **never loaded** | Of a source, that air holds no data from it | Stale; loaded and empty |
| **coverage** | The region a source describes completely | Test coverage (say "test coverage") |

## Acceptance Tests

| Word | Means only | Not |
|---|---|---|
| **scenario** | A Gherkin scenario: one claim the acceptance suite checks | A Go test |
| **scenario file** | A Gherkin `.feature` file, which holds scenarios | A GeoJSON feature |

## The UTM (ASTM F3548-21)

F3548 owns these words. Use them only in its sense, and find another word for the
everyday one.

| Word | Means only | Not |
|---|---|---|
| **USS** | A UAS Service Supplier, like OpenUSS | This service |
| **DSS** | The Discovery and Synchronization Service that USSs share | A store; airspace |
| **operational intent** | A USS's declared plan for one flight | A flight plan; intent in general |
| **constraint** | An F3548 constraint: a time-bounded restriction on airspace, published to USSs through the DSS | A database `CHECK`, a size limit, a validation rule |
| **volume** | An F3548 volume: an outline and altitude bounds, plus a time window when 4D | An amount; load |
| **priority**, **conformance**, **availability** | Their F3548 meanings | What comes first; complying with a specification; uptime |
| **subscription**, **notification**, **manager** | Their F3548 meanings | A feed; a message; a library or tool that manages something |
| **telemetry** | Position and velocity an aircraft reports | Logs, traces and metrics (say "observability") |

## Words to Qualify

These words mean several things here, so qualify them unless the context already does.

| Word | Say instead |
|---|---|
| **boundary** | "lateral boundary" for an airspace's edge; "trust boundary" or "I/O boundary" in software |
| **limit** | "vertical limit" (a floor or ceiling); "page size" for paging; "size limit" for a cap on input |
| **type** | "GeoJSON type" (the `type` member), "airspace type" (AIXM's word for an airspace's kind), or "Go type" |
| **valid** | "valid" only for input that passes validation; "in effect" for a time window |
| **active** | "in effect" for airspace; `Activated` only for an operational intent's state |
