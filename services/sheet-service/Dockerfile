FROM golang:1.25.3-alpine AS builder

WORKDIR /app

COPY services/sheet-service/go.mod services/sheet-service/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download && go mod verify

COPY services/sheet-service/ .

RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w -extldflags=-static" \
    -o /sheet-service ./cmd/main.go

FROM alpine:3.22 AS final

RUN apk upgrade --no-cache && \
    apk add --no-cache ca-certificates wget && \
    addgroup -S app && adduser -S app -G app && \
    rm -rf /var/cache/apk/* /tmp/*

WORKDIR /app

COPY --from=builder --chown=app:app /sheet-service .
COPY --chown=app:app services/sheet-service/migrations/ ./migrations/

RUN chown -R app:app /app

USER app

HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://localhost:8082/health > /dev/null 2>&1 || exit 1

EXPOSE 8082

STOPSIGNAL SIGTERM

CMD ["./sheet-service"]