.PHONY: build test lint fmt fmt-check check clean gallery

build:
	go build -o bin/wallforge ./cmd/wallforge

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

gallery: build
	sh docs/gallery/make.sh
