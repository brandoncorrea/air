# air-d1x.6 — Evaluate recurring schedules in their IANA zone

## D1. A time the clocks skip or repeat is read both ways, and the longer reading wins

On the two days a year the clocks change, a start or an end can fall at a time that never
happens or happens twice. Hours then start at the earlier reading and end at the later, so
no reading of the source is hidden. In New York, `0130 - 0300` on the November change starts
at the first 01:30, `2200 - 0130` ends at the second, and `0215 - 0245` on the March change,
which no clock shows, runs from 01:15 EST to 03:45 EDT. **This changes what a client is
told:** an airspace can read as in effect for up to an hour longer at either end, on those
days alone. Every other time is exact. Weighed: comparing the clock's time with the hours,
which drops the March example entirely and leaves a gap in the November ones; and Go's
`time.Date`, which doesn't say which reading it picks.

## D2. Hours belong to the day they start on

`1800 - 0600, MON - SAT` runs into Sunday morning, and not into Monday's. A source that
means otherwise says so in the days it passes. Weighed: also reading the days as those the
hours end on, which would put an airspace in effect on a night its source leaves out.

## D3. Hours whose end is not after their start end the next day

`0700 - 0000` ends at midnight, as `0700 - 2400` does, and `0600 - 0600` is a whole day.
Unlike a window's (air-d1x.5 D3), an equal start and end is no error: a clock's time comes
round again, and a whole day hides nothing. Weighed: rejecting it.

Hours can't start at 24:00, the midnight that ends a day. `2400 - 0600, MON` would start on
Tuesday, against D2, and `2400 - 0000` would never be in effect. A source that writes one
passes 00:00 and the next day. Weighed: moving the start to the next day here, which would
change the days its source gave.

## D4. An end is exact, so 2359 leaves out the day's last minute

The FAA writes both `2359` and `2400` for the end of a day. Recurring hours exclude their
end, like every window, so a source that means midnight by `2359` passes 24:00. That is
air-1md.7's to do as it parses. Weighed: treating 23:59 as midnight here, which would hide a
source's rule in the domain.

## D5. No zone, `Local`, no days and a day outside the week are errors

Go loads `""` as UTC and `Local` as the machine's zone, so a missed lookup in air-1md.7's
table would silently evaluate in the wrong zone. Hours with no days, or with a day like
Saturday + 1, would never start and would hide their airspace.

## D6. Windows and recurring hours are both a schedule's periods

`NewSchedule` takes either through the `Period` interface, so air-d1x.5 D4's check counts
both. A `RecurringHours` its constructor didn't build has no zone, and panics when asked
rather than answering. Weighed: a second list beside the windows, which every caller would
pass, empty or not.
