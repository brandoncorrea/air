# air-tq7.28 — Go builds and lints any .go file a UI dependency ships under ui/node_modules

## D1. `ignore node_modules`, not `ignore ./ui`

`docs/standards/ui.md` says no `go.mod` refers to `ui/`. A dependency's files are under a
`node_modules` directory, so ignoring that name at any depth covers them without naming
`ui/`. Go code of our own placed elsewhere under `ui/` would still be built; air has
none. Also weighed: a nested `ui/go.mod`, which is a Go file under `ui/` to keep up only
to hide it.

## D2. gremlins is excluded in `.gremlins.yaml`

gremlins v0.9.0 finds files by walking the tree and doesn't read `go.mod`'s `ignore`, so
`make mutate-all` would mutate a dependency. `golangci-lint` needs nothing: `run` loads
packages through the go command, and `fmt` skips `node_modules` by itself.

The pattern is the plain substring `node_modules/`, like `test/` beside it, as the reviewer
and the orchestrator asked. Unlike `go.mod`'s `ignore`, it also matches a directory whose
name only ends in `node_modules`; air has none.
