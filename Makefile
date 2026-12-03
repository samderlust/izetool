VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

.PHONY: izetool install build test lint

# Install the ize binary into $(go env GOPATH)/bin.
izetool install:
	go install -ldflags "$(LDFLAGS)" ./ize

build:
	go build -ldflags "$(LDFLAGS)" -o bin/ize ./ize

test:
	go test -race ./...

lint:
	golangci-lint run
