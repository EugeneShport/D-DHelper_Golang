FROM golang:1.25.3-alpine3.22 AS builder

WORKDIR /app

COPY services/battle-service/go.mod services/battle-service/go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download && go mod verify

COPY services/battle-service/ .

RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w -extldflags=-static" \
    -o /battle-service ./cmd/main.go

FROM alpine:3.22 AS final

RUN apk --no-cache add ca-certificates && \
    addgroup -S app && adduser -S app -G app

WORKDIR /app

COPY --from=builder --chown=app:app /battle-service .
COPY --chown=app:app services/battle-service/migrations ./migrations/

RUN chmod -R 755 /app/migrations && find /app/migrations -type f -exec chmod 644 {} \;

USER app

EXPOSE 8081

HEALTHCHECK --interval=15s --timeout=3s --start-period=15s --retries=5 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8081/health || exit 1

CMD ["./battle-service"]