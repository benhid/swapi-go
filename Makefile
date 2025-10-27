.PHONY: build run run-dev format test test-integration all

build:
	go build -o swapi-go ./cmd/server

run: build
	./swapi-go

run-dev:
	go run ./cmd/server/

format:
	go fmt ./...

test:
	go test ./... -v

test-integration:
	go test -tags=integration ./cmd/server -v

all: test build
