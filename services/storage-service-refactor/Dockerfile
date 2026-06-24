# Stage 1: Build
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY pkg/go.mod pkg/go.sum ./pkg/
COPY services/storage-service-refactor/go.mod services/storage-service-refactor/go.sum ./services/storage-service-refactor/

RUN go work init && \
    go work use ./pkg && \
    go work use ./services/storage-service-refactor

WORKDIR /app/services/storage-service-refactor
RUN go mod download

WORKDIR /app
COPY pkg/ ./pkg/
COPY services/storage-service-refactor/ ./services/storage-service-refactor/

WORKDIR /app/services/storage-service-refactor
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/app ./cmd/main.go


# Stage 2: Runtime
FROM alpine:latest
WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/app .
COPY --from=builder /app/services/storage-service-refactor/config ./config

# Запускаем
CMD ["./app"]