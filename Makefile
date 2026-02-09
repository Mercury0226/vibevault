.PHONY: build install clean test lint coverage check fmt vet race

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "0.1.0-dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS := -ldflags "-X github.com/Mercury0226/vibekey/internal/cli.Version=$(VERSION) -X github.com/Mercury0226/vibekey/internal/cli.Commit=$(COMMIT)"

build:
	go build $(LDFLAGS) -o vibekey ./cmd/vibekey

install:
	go install $(LDFLAGS) ./cmd/vibekey

clean:
	rm -f vibekey vibekey.exe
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
dist: dist/vibekey-linux-amd64 dist/vibekey-linux-arm64 dist/vibekey-darwin-amd64 dist/vibekey-darwin-arm64 dist/vibekey-windows-amd64.exe

dist/vibekey-linux-amd64:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $@ ./cmd/vibekey

dist/vibekey-linux-arm64:
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $@ ./cmd/vibekey

dist/vibekey-darwin-amd64:
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $@ ./cmd/vibekey

dist/vibekey-darwin-arm64:
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $@ ./cmd/vibekey

dist/vibekey-windows-amd64.exe:
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $@ ./cmd/vibekey
