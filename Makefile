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
	sh mutation/changed.sh $(BASE)

mutate-all:
	go tool gremlins unleash
