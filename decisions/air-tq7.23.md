# air-tq7.23 — List go.mod and the mutation lock as gates in the protected-paths check

Judgment calls by impl-air-tq7.23, 2026-12-14. The orchestrator decided, in the bead's
notes, to list `go.mod` and the mutation lock, and to leave `go.sum`, which follows
`go.mod`.

## D1. go.mod is listed at the root alone; what else decides the Go tools is filed

The check lists `go.mod` by how its path begins, as air-tq7.5 D5 lists the other gates at
the root, and as the bead says. The go command reads more than that file to choose which
tools run and which packages `./...` covers: a `go.work` above the module, whose `replace`
swapped `go tool govulncheck` for a fake in a scratch module with `go mod verify` still
passing; a `vendor/` folder; a `go.mod` in a subfolder, which takes the folder out of
`./...`. Listing them is the orchestrator's call, filed as air-tq7.29.

## D2. The mutation lock is listed by its two folders, as mutation/ is

`cmd/mutationlock/` and `internal/mutationlock/` end in a slash, as `mutation/` does, so
the check lists what lies in them and not a sibling like `cmd/mutationlockd`. A branch
that puts a file in a folder's place deletes the folder's files, and those deletions are
listed.
