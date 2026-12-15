# air-ylh.2 — Show airspace on a MapLibre map from fixtures

## D1. The browser tests load the built page under the CSP nginx sends

`ui/e2e/serve.ts` builds the page and serves it with Vite's preview, sending the policy
in `ui/nginx.conf` with every answer, the worker's script included. `make -C ui check`
can't assume Docker, so the tests don't run the image; `make -C ui image-check` tests
what nginx itself sends. A test fails on any error the page logs: a refusal on the page
is logged as one, but one inside MapLibre's worker reaches Playwright only as MapLibre's
error about the load it refused. The policy's parsing moves to `ui/csp.ts`, now that
three files read it.

## D2. One browser: Chromium as a Pixel 7, drawing with SwiftShader

The bead asks for phone width, and Playwright's Pixel 7 is a phone in Chromium. WebGL
runs on SwiftShader on every machine, GPU or not, so a map draws the same here and on
GitHub's runners. For air-ylh.23: the tests need Chromium's headless shell alone
(`npx playwright install chromium --only-shell`).

## D3. The app reads its answer from `/fixtures/airspace.json`

The file stands in for air's search until air-ylh.10 asks air's API, so it is served
from `ui/public/`, under a fixed address like an API's, and revalidated like the page.
Tests answer that address with their own answers, statuses included, so the app holds
no switch between fixtures. The CSP's `connect-src` gains `'self'` for it and for the
base map's files.

## D4. MapLibre's worker is one of the app's own files

`maplibre-gl-worker.mjs?worker&url`, as MapLibre's docs give for Vite, so
`script-src 'self'` covers it and the CSP needs neither `worker-src` nor `blob:`.
MapLibre's docs also list `img-src data: blob:`: the map loads no image, sprite, glyph
or control icon, so nothing needs it, and the tests would fail on its refusal. The
attribution control is off: Natural Earth asks for none.

## D5. The base map is Natural Earth's 1:50m outlines, cut to North America

Land, lakes and the US's state lines, from `nvkelso/natural-earth-vector`'s GeoJSON
(public domain), 590 KB, 175 KB gzipped. 1:10m was 3.2 MB for detail an outline of
sample data doesn't need. Made with GDAL 3.13, then stripped of members the map doesn't
read and written compactly:

```sh
ogr2ogr -f GeoJSON -lco RFC7946=YES -lco COORDINATE_PRECISION=3 -select '' \
  -clipsrc -180 10 -50 84 land.json ne_50m_land.geojson         # and ne_50m_lakes
ogr2ogr -f GeoJSON -lco RFC7946=YES -lco COORDINATE_PRECISION=3 -select '' \
  -where "ADM0_A3 = 'USA'" states.json ne_50m_admin_1_states_provinces_lines.geojson
```

## D6. The map opens on a fixed view

`ui/src/initialView.ts`, rather than fitted to each answer: a test then compares the
same pixels under two answers, and air-ylh.10 will ask for the airspace in the view
rather than move the view to the answer. It opens where Lake Erie meets Ohio and
Pennsylvania, so the base map's test sees land, a lake and a state line there; the
sample answer lies there too.

## D7. A test sees an airspace drawn by the pixels it changes

The test compares the map's middle and corner under an answer with an airspace over the
middle and one without, with no colour in the test, so the style bake-off (air-ylh.3)
can change every colour. Playwright's screenshot baselines were the other choice: they
differ between macOS and Linux, and every style change would remake them.

## D8. Vite warns of a chunk past 1400 kB

MapLibre alone is past Vite's 500 kB default, so the default warned on every build and
`make -C ui check` printed it every run. The warning still guards what the app adds.

## D9. `ApiStatus`'s tests render the status alone

They rendered the whole app, which now also fetches its airspace answer, so their count
of air-api's calls counted it too.

## D10. Air's answers, as the UI reads them, are provisional

air-ja0.1 hasn't ruled on the contract, so the fixtures and `ui/src/airspaceAnswer.ts`
assume one, and change with its ruling:

- a search's answer is a `FeatureCollection` of airspaces, each with a `Polygon` or
  `MultiPolygon`, and properties `name`, `class` or `airspaceType`, and `floor` and
  `ceiling`, each a `value`, `unit` and `reference`;
- an answer air can't vouch for is any status but a success, with an RFC 9457 problem
  whose `title` says why and whose extension member `source` names the source. The
  bead's stale or never-loaded source is a `503`; a search outside coverage is a `400`,
  as `docs/standards/security.md` gives a bad query parameter.

The UI shows a problem's `title` and `source` as air writes them. Air's stale and
never-loaded sources read the same way, so one test row covers both; the `400` row
catches a UI that reads only a `503` as unknown.

## D11. Unknown covers the whole map

A hatched cover over the map, with the reason and the source in its middle, so no part
of the base map can read as clear, and no airspace layer is drawn under it. Its look
goes to the bake-off with the rest (air-ylh.3).

## D12. One airspace the map can't draw or describe makes the whole answer unknown

The map would leave it out, and the space it covers would read as clear. That includes
an airspace with no lateral boundary (`geometry: null`), which air-ja0.1 may rule a TFR
can be: until a UI shows one, the answer is unknown. The checks are RFC 7946's for a
`Polygon` and `MultiPolygon`, ranges included, and `docs/standards/airspace-data.md`'s
refusals: a third coordinate, a `crs` member on the collection, a feature or a geometry,
and an edge spanning 180° of longitude or more. The standard refuses only more than 180°,
but an edge of exactly 180° could run either way too. The properties the details show
are checked as well. Other unknown members are ignored. The orchestrator ruled that the
UI needn't check that a ring is simple or that a hole lies inside its exterior: air
checks what it writes.

## D13. The fixture's fetch has no timeout

It is one of the app's own files. air-ylh.10's call to air's API should time out as
`ApiStatus`'s calls do (air-ecn.7 D3), and show what never answers as unknown.

## D14. A tap lists every airspace under it, in the answer's order

Airspace overlaps, and showing only the top one would hide the rest. The list reads
the app's own copy of the answer, by each feature's index in it (MapLibre's
`generateId`), not what MapLibre hands back: a feature crossing tiles comes back once a
tile. The details sit at the foot of the map, under the warning and air-api's status;
tapping where there's no airspace, or Close, puts them away. A vertical limit shows its
value, unit and reference as air gave them, with no conversion or rounding.

## D15. A browser that can't draw the map says airspace is unknown

MapLibre throws from its constructor in a browser without WebGL 2, which took the whole
app down, air-api's status with it. Any failure there now covers the map with airspace
unknown and "The map can't be drawn in this browser". The test runs Chromium with WebGL
off rather than stubbing MapLibre. The screen shows one cover: when air's answer is
unknown too, it shows the answer's, which names the source.

## D16. The image check loads the page in a browser, and nginx gzips JSON

`make -C ui check` loads Vite's build under `ui/nginx.conf`'s CSP, but not nginx, so it
misses what only the image does: what `ui/.dockerignore` lets in, the fixture in
`ui/public/` included, and the content types nginx sends under `nosniff`, the worker's
included. `make -C ui image-check` now loads the image's page in Chromium and expects
the sample answer drawn, with no alert and no error. Playwright's types name the DOM, so
`ui/tsconfig.node.json` takes its library. The base map is about 600 kB of JSON, so nginx
now compresses `application/json` as it does scripts and styles.

## D17. The browser tests wait up to 20 s for the map's first frame

Playwright's 5 s wait timed out twice while another project's tests held this Mac at a
load of 50: SwiftShader drew the first frame in up to 10 s. The wait asserts that the
map draws, not how fast, so it still fails on a map that never does.
