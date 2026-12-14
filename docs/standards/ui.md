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
