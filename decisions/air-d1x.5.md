# air-d1x.5 — Decide whether an airspace is in effect at an instant

## D1. Times nobody set are possibly in effect

`PossiblyInEffect` is `EffectState`'s zero value, and an unset `Window` contains every
instant. An airspace built without its times, or with a schedule left out, is then possibly
in effect, never not in effect. A schedule left without its windows is D4's. This changes
what a client is told only when our own code forgets a field. Weighed: `NotInEffect` as the
zero value, which would hide the airspace.

## D2. A schedule is dated windows, and the state at all other times

`Schedule` holds the windows in which an airspace is in effect, and its state at other
times. One type then covers BY NOTAM and intermittent (no windows, `PossiblyInEffect`),
continuous (no windows, `InEffect`), a TFR's schedule groups (windows, `NotInEffect`), and
`0715 - 2330, DAILY; OTHER TIMES BY NOTAM` (`PossiblyInEffect`). That last one is tested
here as it falls on one UTC day. Repeating it daily in its IANA zone is air-d1x.6's, which
adds recurring hours beside the windows. Weighed: a daily rule in UTC here, a fixed offset
the standard forbids.

## D3. A window with no start, no stated end, or an end not after its start is an error

A window that ends when it starts would never be in effect, so it is rejected like one that
ends earlier, rather than hiding its airspace. A source that gives no start or no end says
what that means before it builds the window, as air-1md.9 does for TFRs. Weighed: reading a
missing end as until further notice, which would make that a zero value.

## D4. A schedule that is never in effect is an error

`NewSchedule` rejects `NotInEffect` at other times with no windows. A decoder that finds no
schedule group it can read would otherwise hide its airspace. air-d1x.6 counts recurring
hours too. Weighed: reading it as possibly in effect, which would hide the decoder's fault.
Not checked: windows that all fall outside the airspace's effective window, which only
air-d1x.7 holds together.
