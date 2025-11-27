FROM golang:1.25.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download && go mod verify

COPY . .

RUN --mount=type=cache,target=/root/.cache/go-build \
        CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
        go build -trimpath -ldflags="-s -w" -o /sheet-service ./cmd/sheet-service

FROM alpine:3.22 AS final

RUN apk upgrade --no-cache && \
    apk add --no-cache ca-certificates && \
    addgroup -S app && adduser -S app -G app && \
    rm -rf /var/cache/apk/* /tmp/*

WORKDIR /app

COPY --from=builder --chown=app:app /sheet-service .
COPY --chown=app:app migrations ./migrations/

RUN chown -R app:app /app

USER app

HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://localhost:8082/health > /dev/null 2>&1 || exit 1

EXPOSE 8082

STOPSIGNAL SIGTERM

CMD ["./sheet-service"]