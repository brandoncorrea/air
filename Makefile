.PHONY: check mutate

check:
	go mod verify
	golangci-lint run
	go test -race ./...
	go mod tidy -diff
	go tool govulncheck ./...

mutate:
	go tool gremlins unleash
