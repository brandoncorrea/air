# air-ylh.26 — Build the approved airspace map style, variant D

## D1. An airspace's kind is decided in TypeScript, and its paint travels with it

`airspaceKind` sorts each airspace into D's kinds, and `mapStyle` puts its kind's colour and
fill opacity among the properties it hands MapLibre, which the layers read with `['get', …]`.
A look's `airspace` is a table from kind to paint, so a kind missing from it fails the type
check. Weighed: the published page's `match` expression on a kind property, which no unit
test can evaluate.

## D2. The kinds follow the published page's order

A restriction first, whatever its class, then Class B to E, then special use, then any other.
A MOA with a class is drawn in its class's colour. Airspace types match whatever their case,
classes only in upper case, as on the page. Both are looked up in `Map`s: an object would find
`constructor` and the like among its own members, and the airspace would have no paint.

## D3. A feature with neither class nor type still makes the answer unknown

`airspaceKind` gives one the grey of any other kind, as the bead asks, but
`ui/src/airspaceAnswer.ts` rejects an answer that holds one (air-ylh.2 D12), so the app covers
the map as unknown, as before. Drawing it instead would change what a client is told about
airspace, which the bead doesn't ask for.

## D4. A tap lists the airspace in the app's details panel

The published page opened a MapLibre popup at the tap; the app keeps its panel at the foot of
the map (air-ylh.2 D14). The bead says what the list shows, not where. Each airspace shows its
name, its class, its type, or both ("Class E, MOA"), then "<floor> to <ceiling>".

## D5. A vertical limit shows as air gave it, but for two things

- **Zero measured from the ground, `SFC` or `AGL`, reads "Surface":** the bead's "zero
  ground-referenced floor"; the page checked `SFC` alone. A ceiling gets the same.
- **A whole number's thousands are separated:** 3,700. Any other number shows as JavaScript
  writes it, since `toLocaleString` rounds past three decimals. Units and references always
  show as given, so no value is dropped.

## D6. The hint sits under the app's name

"Tap airspace for its floor and ceiling." is in `App`, between the name and the map, as the
bead places it.

## D7. The bake-off page keeps its as-built variant alone

`docs/orchestration.md` (Design Bake-offs, step 5) has the `ui` bead remove the other
variants. A, "as built", draws `appLook`, now D, so the next bake-off starts beside what ships,
as air-ylh.3's did. The harness stays whole: the sections, `looks.ts`, the phone and wide
layouts and the per-variant covers in `preview.css`, and tests over whatever variants
`ui/e2e/preview.ts` lists. With one variant, the wide-screen rule shows nothing the phone
rules don't, so no test sees it until the next bake-off adds a variant.

## D8. A browser test reads D's colours off the sample

This changes air-ylh.2 D7, which kept colours out of the tests so a bake-off could change
them: the bead asks for a browser test of D's colours. It reads single pixels where the
sample's airspace lies, projected as MapLibre projects them in the map's opening view, and
allows two shades for rounding. It decodes only a PNG's first pixel, which needs no library.

## D9. A bake-off map's first frame gets 20 s, like every other

`a map is busy until it has drawn` waited Playwright's 5 s for it and timed out once with this
Mac at a load of 35. Every other wait for a first frame gives 20 s (air-ylh.2 D17).

## D10. The details panel's top line takes its text colour

O3 took the panel's top border off variant A's blue and offered the state-line grey
`#9a9486` or the panel's text colour. On D's near-white map that line is what sets the white
panel apart, and the grey has a contrast of 2.89 to D's land and 2.24 to its water, under the
3:1 WCAG 2.2 asks of a line one needs to see (1.4.11). The text colour, `currentcolor`, has
over 15 to both, and no kind colours its airspace black.

## O1. The UI mutation gate passes by the run and the hand kills

The orchestrator's ruling (air-mayor, 20261216T184010Z-orchestrator-O1.md), answering the
handover. It is not the owner's.

`make -C ui mutate` on e6929f7, whose `ui/` is e1e9df0's, killed 422 mutants, left none
surviving or without cover, and timed out 72 at a load of 45 to 65 from another project's
browser tests. Each of the 72, applied alone, was killed by a named test; none hangs. The
cause is outside the change: Stryker sets a mutant's limit from the dry run (air-cpr, the
UI's counterpart of air-ctn). So the gate counts as passed on e1e9df0 by the run plus the
hand kills, as O3 on air-tq7.36 ruled for gremlins, with no rerun. The reviewer applies by
hand any of the 72 it doubts. The merge candidate's GitHub Actions run of `make -C ui
mutate` must still pass on its own (J5).

## O2. The reviewer's `make check` is the one the verdict rests on

The orchestrator's ruling (air-mayor, 20261216T184011Z-orchestrator-O2.md), answering the
handover. It is not the owner's.

`make check` on e1e9df0 failed two tests in `supervisor/`, which came in with the merge of
`master` 7a3fdc0, on their 5 s waits at a load near 60 (air-zdp). The handover stands, but
neither that run nor the package's lone pass after it counts. The reviewer's `make check`,
run from a clean state, is the check: a failure only in a package this branch doesn't change
goes in its round as outside the change, for the orchestrator to rule on; one in anything the
branch changes is a finding. The merge candidate's GitHub Actions run of `make check` must
still pass on its own (J5).

## O3. A feature with neither class nor type stays unknown; the panel's border leaves D's palette

The orchestrator's ruling (air-mayor, 20261216T185132Z-orchestrator-O3.md), on two points
round 1 raised outside its findings. It is not the owner's.

The bead's criterion 2 says a feature with neither class nor type draws in the "anything
else" grey; the app shows the whole answer as unknown instead (D3), as the approved page's
validator does. That fails safe, and the criterion's wording was the orchestrator's, so D3
stands and the orchestrator tells the owner. The details panel's top border, still variant
A's blue `#1d4ed8`, reads in D as Class B or D, so it is in scope: take it to a colour
outside D's kind palette and sweep it (D10).
