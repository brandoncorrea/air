# air-tq7.1 — Make `make check` pass on a new Go module

## D1. errcheck exempts only a deferred `Close`

The `std-error-handling` preset is gone: it hid `_ = f.Close()` and `_ = os.Remove(x)`,
errors assigned to `_` that R9 and the bead have errcheck report, so keeping it was
dropped. A one-line `defer x.Close()` stays exempt. That is wider than
`docs/standards/clean-code.md` allows, which is only a `Close` of something read: a regex
can't tell it from a `Close` of something written, so review has to catch that.

## D2. `go mod verify` runs first in `make check`

So a tampered module is caught before any of its code runs.
