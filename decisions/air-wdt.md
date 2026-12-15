# air-wdt — Kill the surviving Stryker mutants in ui/src beyond airspaceAnswer.ts

## D1. Components are tested with a fake MapLibre map

jsdom has no WebGL, so `MapScreen.test.tsx` mocks `maplibre-gl`'s `Map` with one that
records its style and options and lets a test fire `idle` and `click`. What a person sees
(the cover, the busy state, the details after a tap) is asserted on the rendered screen;
the real map stays covered by `ui/e2e`.

## D2. `ApiStatus` has a state only where the stylesheet colours one

`checking` and `unconfigured` were states no style read, so their strings were mutants
nothing could kill. `Status.state` is now `'up' | 'unreachable'` or absent, and the test
asserts all four colours.

## D3. Equivalent mutants are removed from the airspace path (orchestrator's ruling O1)

No Stryker disable in `airspaceAnswer.ts`, `MapScreen.tsx`, `AirspaceMap.tsx`,
`UnknownAirspace.tsx`, `AirspaceDetails.tsx` or `mapStyle.ts`. Each equivalent mutant there is
rewritten away:

- An unknown answer types `features?: undefined`, so `MapScreen` passes `answer.features`
  with no conditional (review round 1, F1).
- `createMap` is folded into the effect, its catch with no empty-block mutant (F2).
- `MapScreen` passes `AirspaceMap` its `useState` setters as `onDrawn` and `onUndrawable`,
  which never change, so no `useCallback` lists remain.
- `MapScreen` takes the answer's address as `answerURL`, which `App` passes, so the
  request's list is `[answerURL]` and a test that changes it kills `[]`. The address will
  vary once air-ylh.10 asks for the map's view.

Still disabled, next-line, in `ApiStatus` only: the `[base]` list (`VITE_AIR_API` is fixed
when the app is built) and two error messages its catch discards (F3).

## D4. A changed address drops the earlier answer (review round 2, F6)

`MapScreen`'s effect marks its request stale on cleanup, and clears the answer, the drawn
and undrawable flags and the details, so nothing of an address no longer asked shows, and
the screen is busy until the new answer comes.
