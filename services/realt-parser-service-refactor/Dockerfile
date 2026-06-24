# Stage 1: Build
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY pkg/go.mod pkg/go.sum ./pkg/
COPY services/realt-parser-service-refactor/go.mod services/realt-parser-service-refactor/go.sum ./services/realt-parser-service-refactor/

RUN go work init && \
    go work use ./pkg && \
    go work use ./services/realt-parser-service-refactor

WORKDIR /app/services/realt-parser-service-refactor
RUN go mod download

WORKDIR /app
COPY pkg/ ./pkg/
COPY services/realt-parser-service-refactor/ ./services/realt-parser-service-refactor/

WORKDIR /app/services/realt-parser-service-refactor
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/app ./cmd/main.go


# Stage 2: Runtime
FROM alpine:latest
WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/app .
COPY --from=builder /app/services/realt-parser-service-refactor/config ./config

# Запускаем
CMD ["./app"]