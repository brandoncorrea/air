# air-ecn.8 — Serve the UI from its own image, with nginx setting its headers

## D1. nginx from `nginx/nginx-unprivileged:1.30.9-alpine-slim`

NGINX's own image that runs as uid 101 and listens on 8080, so the bead's non-root
nginx on 8080 needs no changes to the base. It moved from `nginxinc/` to `nginx/` on
Docker Hub; `nginxinc/` stopped updating on 2026-10-19. Stable over mainline, since the
UI needs no feature newer than 1.29.3's `add_header_inherit`. `alpine-slim` holds nginx
alone, without njs, `envsubst` or the other modules.

## D2. Node from `node:26.15.0-trixie-slim`, with `.npmrc` in the build

Debian 13 and glibc, like air's build image; the lockfile carries both glibc and musl
bindings, so either would build. `.npmrc` is copied before `npm ci` so `engine-strict`
fails the build if the image's Node stops satisfying `engines.node`.

## D3. The CSP

`default-src 'none'`, then only what the built page loads: its own script and
stylesheet, its inline `<style>` by hash, and calls to `VITE_AIR_API`'s origin.
`base-uri`, `form-action` and `frame-ancestors` are `'none'`, since `default-src`
covers none of them. A hash rather than `'unsafe-inline'`: `build.test.ts` fails when
the built style, or `.env.production`, drifts from the policy. Framing is refused by
`frame-ancestors` alone, which every browser the UI supports honours; `X-Frame-Options`
would repeat it.

## D4. The other headers

`Referrer-Policy: no-referrer`: the UI sends no referrer anywhere, and a cross-origin
fetch still sends `Origin`, which air's CORS reads. `Strict-Transport-Security:
max-age=63072000; includeSubDomains`, two years, without `preload`, which needs the
apex domain. `X-Robots-Tag: noindex`, as air sends it.

## D5. Headers live in the server block, merged into each location

Every header the bead names is set once, with `always`, at the server level, and
`add_header_inherit merge` (nginx 1.29.3) makes each location's own `Cache-Control`
add to them instead of dropping them.

## D6. Only files are served, and `/` names its file

`try_files $uri =404` matches a file, never a folder, so `/assets` and `/assets/` answer
404 rather than nginx's 301 and 403. `/` gets its own exact location with
`try_files /index.html`. Without that line nginx's `index` would serve the same page
through `location /`, an equivalent mutant; the line stays because it says what `/`
serves where `/` is answered.

## D7. Caching

Assets, named by Vite for a hash of their content, are `max-age=31536000, immutable`;
the page is `no-cache`, revalidated by its ETag. `Cache-Control` is set without
`always`, so a 404 under `/assets/` carries none: kept a year, it would outlive the
deploy that adds the asset.

## D8. CSS and JavaScript are sent gzipped, with `Vary: Accept-Encoding`

Performance standard, "Compress responses". HTML is compressed whenever gzip is on.

## D9. The build context is an allowlist, configuration included

Like air's `.dockerignore`: a new local file or secret stays out without anyone
listing it. `vite.config.ts` and the `tsconfig` files stay in although today's build is
byte-identical without them: they configure the build, and an option added to either
would otherwise silently not reach the image. Tests are kept out; the build never reads
them.

## D10. The page is served from `/usr/share/nginx/ui`

Not the base's `html` folder, whose welcome page and `50x.html` would answer. No `USER`
line, unlike air's `Dockerfile` (air-ecn.2 D8): the base runs nginx as uid 101, and
`image.test.ts` checks nginx's processes run as a user other than root, so the line
would change nothing a test can see.

## D11. The image's test runs apart from `make check`

`ui/image.test.ts` builds and runs the image, so it needs Docker, which `make check`
can't assume and an agent may start only for the UI (R17). `make -C ui image-check`
runs it, as `go test -tags live` runs the supervisor's live test. What needs no Docker,
the CSP against the build, runs in `make -C ui check`.
