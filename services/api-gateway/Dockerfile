FROM golang:1.25.3-alpine3.22 AS builder

WORKDIR /app

ENV GOPROXY=https://proxy.golang.org,direct
ENV GOSUMDB=off

COPY services/api-gateway/go.mod services/api-gateway/go.sum ./
RUN go mod download && go mod verify

COPY services/api-gateway/ .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w -extldflags=-static" \
    -o /api-gateway ./cmd/main.go

FROM alpine:3.22 AS final

RUN apk upgrade --no-cache && \
    apk add --no-cache ca-certificates wget && \
    addgroup -S app && adduser -S app -G app && \
    rm -rf /var/cache/apk/* /tmp/*

WORKDIR /app

COPY --from=builder --chown=app:app /api-gateway .
COPY --chown=app:app services/api-gateway/migrations/ ./migrations/

USER app

HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO- http://localhost:8080/health >/dev/null 2>&1 || exit 1

EXPOSE 8080
STOPSIGNAL SIGTERM

CMD ["./api-gateway"]
