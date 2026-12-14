# air-tq7.25 — make check doesn't compile or lint the live-tagged supervisor test

## D1. The tag is set in `.golangci.yml`, not on the `Makefile`'s command

`golangci-lint run` type-checks what it lints, so it reports a compile error too, and no
`go vet -tags live` is needed. In the config, the tag also covers the lint run after every
change and the merge's, which runs `make check`.

## D2. A test holds the list to the repository's files

A new build tag would be skipped as silently as `live` was, so a test fails on any Go file
that the configured tags leave out. A file for another OS or a negated tag fails it too:
nothing lints those either.
