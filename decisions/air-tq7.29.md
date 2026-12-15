# air-tq7.29 — the protected-paths check and go.work, vendor/ and nested modules

## D1. The folder name vendor is refused as any path component, folded

The go command builds from `vendor/` only beside a `go.mod`, but a file at `vendor`, or
`vendor/` under any folder, is refused whatever sits beside it: air vendors nothing, and
telling a harmless one from a live one would need the tree.

## D2. Only go.work and go.work.sum are refused, not other names starting with go.work

The go command reads exactly those two names, so a `go.workspace` is code like any other.

## D3. A root go.sum stays unlisted

`go.mod` at the root is a gate and go.sum only follows it. A go.sum or go.mod in a folder is
listed, since a nested module takes its folder out of `./...` and out of the checks.
