.PHONY: check mutate mutate-all

# The ref make mutate compares with: fetch it first, or name another.
BASE ?= origin/master

check:
	go mod verify
	golangci-lint run
	go test -race ./...
	go mod tidy -diff
	go tool govulncheck ./...

mutate:
	go run ./cmd/mutationlock sh mutation/changed.sh $(BASE)

mutate-all:
	go run ./cmd/mutationlock go tool gremlins unleash
