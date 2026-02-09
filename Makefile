.PHONY: build build-legacy install clean test lint coverage check fmt vet race

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "0.1.0-dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS := -ldflags "-X github.com/Mercury0226/vibevault/internal/cli.Version=$(VERSION) -X github.com/Mercury0226/vibevault/internal/cli.Commit=$(COMMIT)"

build:
	go build $(LDFLAGS) -o vibevault ./cmd/vibevault

build-legacy:
	go build $(LDFLAGS) -o vibekey ./cmd/vibekey

install:
	go install $(LDFLAGS) ./cmd/vibevault

clean:
	rm -f vibevault vibevault.exe vibekey vibekey.exe
	rm -rf dist/ coverage.out coverage.html

test:
	go test ./... -v -count=1 -cover

race:
	go test ./... -v -count=1 -race

fmt:
	gofmt -w .

vet:
	go vet ./...

lint:
	golangci-lint run ./...

coverage:
	go test ./... -coverprofile=coverage.out -cover
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

check: fmt vet lint test
	@echo "All checks passed"

# Cross-compile for releases (use GoReleaser for actual releases)
dist: dist/vibevault-linux-amd64 dist/vibevault-linux-arm64 dist/vibevault-darwin-amd64 dist/vibevault-darwin-arm64 dist/vibevault-windows-amd64.exe

dist/vibevault-linux-amd64:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $@ ./cmd/vibevault

dist/vibevault-linux-arm64:
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $@ ./cmd/vibevault

dist/vibevault-darwin-amd64:
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $@ ./cmd/vibevault

dist/vibevault-darwin-arm64:
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $@ ./cmd/vibevault

dist/vibevault-windows-amd64.exe:
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $@ ./cmd/vibevault
