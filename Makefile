.PHONY: build test lint fmt fmt-check check clean

build:
	go build -o bin/wallforge .

test:
	go test -race -count=1 ./...

lint:
	go vet ./...

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }

check: fmt-check lint test

clean:
	rm -f bin/wallforge
