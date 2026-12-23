# air-d1x.1 — Model vertical limits with unit and reference

Brandon hasn't confirmed air-1md.1's rulings 1 and 2, on AA, TI and TNI. This models the
values they need and maps no source code to them.

## D1. A constructor for each pair of unit and reference

`FeetMSL`, `FeetAGL` and `FlightLevel` are the only ways to make an `Altitude`, so none can
lack a unit or reference, or pair feet with standard pressure. On 2026-12-23 those were the
only pairs on every `Class_Airspace` and `Special_Use_Airspace` limit that had both. Meters
wait for a source that uses them. Weighed: one constructor taking a unit and a reference,
which would need errors for each missing or mismatched pair.

## D2. An altitude is a whole number, in range

Every value in those two layers is whole. Rejected: an altitude below the ground, one below
-1,500 ft MSL (the Dead Sea's shore, the lowest land, is near -1,440), and a flight level of
zero or less. A `-9998` that an adapter misses is then an error, not a limit. There is no
upper bound: TFRs write `FL 999`.

## D3. Inclusive is the zero value

A limit nobody marks takes in the altitude it is at, the larger airspace. A floor zero feet
above the ground is the surface even when exclusive. No record in those layers has one.

## D4. An unspecified ceiling carries its reason

Changes what a client is told, once a source maps to it: the airspace has no known top, and
why. Ruling 1 says of these ceilings "each says why", so a blank reason is an error. The
reason is free text until air-ja0.1 rules its form. Weighed: a fixed list of reasons, which
belongs with the sources that give them.

## D5. A ceiling zero feet above the ground is an error

It leaves no airspace, and TFRs with no lateral boundary write `HEI 0 FT` for a ceiling they
don't mean. An adapter handles those, and the 15 special use exclusions at 0 to 0 ft AGL,
before it builds a ceiling. Weighed: a surface ceiling, which would hide the airspace.

## D6. A floor may equal its ceiling only when both are inclusive

They then hold that one altitude. If either is exclusive they hold nothing, which is an error,
as a floor above its ceiling is.

## D7. A pair that can't be compared passes

1,200 ft AGL to 700 ft MSL is accepted, though over most land it is upside down. Only terrain
data could tell, and the limits are kept as published.
