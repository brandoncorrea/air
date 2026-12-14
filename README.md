# Air

An open-source service that provides airspace data.

## Prerequisites

- Go 1.27.5 or later
- [golangci-lint](https://golangci-lint.run/docs/welcome/install/) 2.16.0
- make
- On Linux, a C compiler, for `go test -race`

`make check` runs the checks, and needs the network for `govulncheck`. `make mutate` runs
mutation testing.
