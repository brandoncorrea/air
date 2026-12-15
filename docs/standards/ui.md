# UI

## What It Shows

- **Reach air only through its public HTTP API** (air-ja0.1), at `VITE_AIR_API` followed
  by the air path: `/api` on the dev server, which proxies it to air, and
  `https://air-api.bwawan.com`, across origins, when deployed.
- **Unknown is never empty.** Show a stale, never-loaded or out-of-coverage answer as
  unknown, naming the source, never as an empty map. Show any other failed request as
  unknown too.
- **Show a floor or ceiling with its unit and reference as air gives them,** and convert
  none.
- **Say "Sample data, not for navigation" on every screen** (R15): a screen renders in
  `App`, below the warning in `ui/index.html` and `ApiStatus`, and never covers either.

## Bake-offs

A design's variants go side by side on the bake-off page, `ui/preview/`, which the
owner's session publishes as a private claude.ai page (R19). `make -C ui preview` builds
it into `ui/preview/dist`. The page runs in a sandboxed frame, and is read whole before
it is published:

- **One whole page:** `index.html` starts `<!DOCTYPE html>`, and its `<title>` is
  followed straight away by `<meta name="claude:search">`, 2-4 plain sentences on what
  the page is, under 600 characters.
- **Its own script and styles inline:** small, unminified, and with no framework in it.
  Draw the variants with the app's own style code, so the approved one is what ships.
- **Libraries from cdnjs,** `cdn.jsdelivr.net/npm/` or `unpkg.com`, pinned to an exact
  version at least two weeks old, with its SRI hash. MapLibre comes as its UMD build,
  never in the page's own files. MapLibre 6 has no UMD build, so the page loads the 5.x
  build that `maplibre-gl-umd` pins in `ui/package.json`, and the browser tests serve
  that copy in its place.
- **Nothing from another host:** the base map, the fixtures, and any glyphs or sprites
  are the page's own files, loaded by a relative path, each about 100 KB or less, and
  the whole directory small.
  Images only as `data:` or `blob:` URIs. MapLibre's worker starts from a `blob:` URL.
- **Each variant at a plain `#variant-a`,** with no `#/path` and no query string.
- **No `alert`, `confirm`, download or `window.open`.**
- **Sample data only, marked once,** and nothing from this machine: no paths, no names.

## Serving

- **The image is what deploys** (R16): `ui/Dockerfile` builds the page, and nginx serves
  it with the headers `ui/nginx.conf` sets. `make -C ui check` doesn't build the image,
  so run `make -C ui image-check` after changing either, or `ui/.dockerignore`.
- **The CSP allows only what the page loads.** Widen it in `ui/nginx.conf` for each new
  kind of thing the page loads, like map tiles, and for nothing else.
- **A path that names no file answers 404.** A route on the client needs one in
  `ui/nginx.conf` too.

## Dependencies

- **air never depends on `ui/`:** no Go file, `go.mod` or root `Makefile` target refers
  to it, and air builds, tests and runs with `ui/` deleted.
- **The only code the two share** is TypeScript types generated from the API contract.
- **Pin exact versions,** commit `package-lock.json` and install with `npm ci`.
- **Pin each base image by tag and multi-architecture index digest:** App Platform
  builds for amd64, and this Mac for arm64.
- **No way round dependency safety:** no registry override, `--force` or
  `--legacy-peer-deps`, and no audit suppression without a logged reason.
- **Approve or deny each dependency's install script** with `npm install-scripts`.

## Tests and Mutants

`docs/standards/testing.md`, UI Tests, says which of its rules bind `ui/` and how Stryker
mutates `ui/src`. Stryker can't mutate CSS or a build setting (`vite.config.ts`,
`index.html`, `nginx.conf`, the CSP), so sweep each line you change in one by hand: delete
or alter it, and run `make -C ui check`.

- **If the built page or a computed style changes without it,** and no test fails, a test
  is missing: add one (`build.test.ts`, a component test, or `ui/e2e`). Never delete the
  line because no test sees it.
- **It is dead only if the build is byte-identical without it:** build with and without,
  `diff -r` the two `dist/` folders, and put the empty diff in the handover.
