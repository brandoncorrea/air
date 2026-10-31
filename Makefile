.PHONY: check mutate

check:
	golangci-lint run
	go test -race ./...
	go mod tidy -diff
	go tool govulncheck ./...

mutate:
	go tool gremlins unleash
