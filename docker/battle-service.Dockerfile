FROM golang:1.25.3-alpine3.22 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download && go mod verify

COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w -extldflags=-static" \
    -o /battle-service ./cmd/battle-service

FROM alpine:3.22 AS final

RUN apk upgrade --no-cache && \
    apk add --no-cache ca-certificates && \
    addgroup -S app && adduser -S app -G app && \
    rm -rf /var/cache/apk/* /tmp/*

WORKDIR /app

COPY --from=builder --chown=app:app /battle-service .

USER app

HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO- http://localhost:8081/health >/dev/null 2>&1 || exit 1

EXPOSE 8081

STOPSIGNAL SIGTERM

CMD ["./battle-service"]