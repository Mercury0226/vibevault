# Pure Go build -- no CGO required
FROM golang:1.25-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build \
    -ldflags "-X github.com/Mercury0226/vibekey/internal/cli.Version=$(git describe --tags --always 2>/dev/null || echo dev)" \
    -o /vibekey ./cmd/vibekey

# Minimal runtime image
FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=builder /vibekey /usr/local/bin/vibekey
ENTRYPOINT ["vibekey"]
