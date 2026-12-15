# air-ylh.3 — Bake designs off on a preview page, published for the owner

## O1. Build the bake-off, publish later (the orchestrator's ruling)

No background session has the claude-artifacts tools, so the orchestrator ruled: build
everything but the publishing, write nothing yet on how to publish, and leave the bead's
two publishing criteria open. Superseded in part by O2.

## O2. Build the page to the artifact server's rules (the orchestrator's ruling, under R19)

The owner's session publishes the bake-offs, and the orchestrator sends it the page once
this bead lands, so the publishing criteria are no longer this bead's. The page follows
the artifact server's rules, which `docs/standards/ui.md` (Bake-offs) gives: one whole
page with a `claude:search` description after its title, its own script and styles
inline, libraries from a CDN, data files of its own of about 100 KB or less, a plain
`#variant-a` for each variant, and no dialog or window. `make -C ui preview` writes it.

## D1. MapLibre 5.24.1 from cdnjs, with the tests serving a pinned copy

The rules ask for a UMD build at least two weeks old, the app's version if it qualifies.
The app's 6.22.0 is five days old, and MapLibre 6 ships no UMD build at all. 5.24.1
(2026-11-11) is the newest UMD build old enough. cdnjs serves it byte for byte as npm
does, so the page pins it with SRI. The browser tests serve it from the dev dependency
`maplibre-gl-umd` (`npm:maplibre-gl@5.24.1`), so no test reaches the network. The
orchestrator agreed, asking that drift fail a test rather than pass quietly.

The page types `maplibregl` as the app's MapLibre 6: the page calls only `Map` and
`once`, which both have. MapLibre 5 checks the style it is given and logs what it
doesn't know, and every browser test fails on a logged error. A fill property only
MapLibre 6 has (`fill-rounded-corner-distance`) failed every preview test.

## D2. The page's base map is the app's, cut to the sample's region

The app's Natural Earth 1:50m outlines (air-ylh.2 D5), clipped to 90°W–70°W, 36°N–48°N:
12, 33 and 21 KB, under the 100 KB a file may be, with no loss of detail, so it needs no
simplifying. Each written compactly without the members the map doesn't read:

```sh
ogr2ogr -f GeoJSON -lco RFC7946=YES -lco COORDINATE_PRECISION=3 \
  -clipsrc -90 36 -70 48 land.json ui/src/basemap/land.json    # and lakes, states
```

## D3. Three variants

- **A, as built:** air-ylh.2's look, `appLook`, and its grey cover.
- **B, light, by kind:** airspace with a class in blue and any other in magenta, with a
  red and white hatched cover.
- **C, dark, by kind:** a dark map, blue and orange, with a black and dark red cover.

The kinds split on whether an airspace has a `class`, the one test that doesn't hang on
the airspace types air-ja0.1 hasn't ruled on (air-ylh.2 D10), so no airspace falls to a
missing case. Each variant shows the sample answer and an answer air can't vouch for, as
the app draws one: a base map under a cover. That is six maps, each with a WebGL context
of its own; a fourth variant would put eight on a phone.

## D4. The variants' looks are the app's style code with other values

`mapStyle` takes a `MapLook` and the base map's files, and the page draws every variant
with it, so the approved look is a `MapLook` to put in `ui/src/mapStyle.ts`. A cover's
look is CSS in `ui/preview/preview.css`, over `ui/src/UnknownAirspace.css`. The page
builds the cover's markup itself, as `UnknownAirspace` renders it, since it carries no
React.

## D5. A phone shows one variant by CSS `:target`, from sections in the HTML

The variants' sections are in `index.html`, not made by the script, so `:target` finds
a `#variant-b` the page opens on. With no `#name`, or one that names no variant, a phone
shows the first.

## D6. Laid out before it's drawn

MapLibre 5 ignores the first change of size it sees, where 6 handles it. A map made
before its place in the page was final kept its first size: a blank strip beside it, or
its view off centre. Each variant's maps are in the page before either is drawn.

## D7. The browser tests serve the page under a path, under the policy its rules imply

`ui/e2e/serve.ts` serves it under `/bake-off/`, so an address that isn't relative
fails, and sends the policy the rules in `docs/standards/ui.md` imply, narrowed to cdnjs,
the one CDN the page uses. The artifact server's real policy, and which sandbox flags it
sets, aren't known here, so the tests don't load the page in a sandboxed frame.

## D8. A cover card has one border colour

Variant B's card had a black border meeting a red one. Chromium drew the join
differently from load to load, which failed the check that nothing shows through the
cover three times in five.

## D9. The page's script and styles are put inline by a plugin of its own

Twenty lines in `ui/vite.preview.config.ts`, rather than a dependency such as
`vite-plugin-singlefile`. Vite writes each data file under its own name (`land.json`),
which a person reading the page can follow. The page carries no module-preload polyfill
(`modulePreload: false`): it fetches what a preload link names, which the owner's session
would have to clear before publishing (round 1, F2).
