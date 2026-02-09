# Pure Go build -- no CGO required
FROM golang:1.25-alpine AS builder

WORKDIR /src

# Cache dependencies separately for faster rebuilds
COPY go.mod go.sum ./
RUN go mod download

# Build the binary
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build \
    -ldflags "-s -w -X github.com/Mercury0226/vibekey/internal/cli.Version=${VERSION}" \
    -o /vibekey ./cmd/vibekey

# Minimal runtime image
FROM alpine:3.21

RUN apk add --no-cache ca-certificates && \
    adduser -D -h /home/vibekey vibekey

COPY --from=builder /vibekey /usr/local/bin/vibekey

USER vibekey
ENTRYPOINT ["vibekey"]
