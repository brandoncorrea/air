# air-tq7.27 — The merge check builds an image when a file that pins its build changes

## D1. Only the toolchain and dependency files widen an image's trigger

The orchestrator's call under J5 and R4 (the bead's note). Air's image also builds when
`go.mod` or `go.sum` changes, and the UI's when `ui/package.json`, `ui/package-lock.json`
or `ui/.npmrc` changes. Those pin what the build runs on and installs, and change rarely:
a `go` line raised past the image's Go, or `engines.node` past its Node, breaks a build
`make check` passes. Nothing wider: a file the build reads that a `.dockerignore` leaves
out needs that `.dockerignore` to change too, and it already triggers its image. The names
match at each build's root alone, so a nested `go.mod` or `ui/src/package.json` triggers
no image. A change to `ui/package.json` still sets `ui`, as a change under `ui/` does.
