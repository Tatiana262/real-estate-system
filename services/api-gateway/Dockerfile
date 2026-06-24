# Stage 1: Build
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY pkg/go.mod pkg/go.sum ./pkg/
COPY services/api-gateway/go.mod services/api-gateway/go.sum ./services/api-gateway/

RUN go work init && \
    go work use ./pkg && \
    go work use ./services/api-gateway

WORKDIR /app/services/api-gateway
RUN go mod download

WORKDIR /app
COPY pkg/ ./pkg/
COPY services/api-gateway/ ./services/api-gateway/

WORKDIR /app/services/api-gateway
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/app ./cmd/main.go


# Stage 2: Runtime
FROM alpine:latest
WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/app .
COPY --from=builder /app/services/api-gateway/config ./config

# Запускаем
CMD ["./app"]