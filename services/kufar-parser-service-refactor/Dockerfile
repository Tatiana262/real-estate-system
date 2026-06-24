# Stage 1: Build
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY pkg/go.mod pkg/go.sum ./pkg/
COPY services/kufar-parser-service-refactor/go.mod services/kufar-parser-service-refactor/go.sum ./services/kufar-parser-service-refactor/

RUN go work init && \
    go work use ./pkg && \
    go work use ./services/kufar-parser-service-refactor

WORKDIR /app/services/kufar-parser-service-refactor
RUN go mod download

WORKDIR /app
COPY pkg/ ./pkg/
COPY services/kufar-parser-service-refactor/ ./services/kufar-parser-service-refactor/

WORKDIR /app/services/kufar-parser-service-refactor
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/app ./cmd/main.go


# Stage 2: Runtime
FROM alpine:latest
WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/app .
COPY --from=builder /app/services/kufar-parser-service-refactor/config ./config

# Запускаем
CMD ["./app"]