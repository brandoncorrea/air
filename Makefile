.PHONY: check mutate mutate-all test-database

# The ref make mutate compares with: fetch it first, or name another.
BASE ?= origin/master

check: test-database
	go mod verify
	golangci-lint run
	go test -race ./...
	go mod tidy -diff
	go tool govulncheck ./...

mutate: test-database
	go run ./cmd/mutationlock sh mutation/changed.sh $(BASE)

mutate-all: test-database
	go run ./cmd/mutationlock go tool gremlins unleash

test-database:
	sh testdatabase/start.sh
