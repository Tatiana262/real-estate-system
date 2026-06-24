# Stage 1: Build
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY pkg/go.mod pkg/go.sum ./pkg/
COPY services/datalake-service/go.mod services/datalake-service/go.sum ./services/datalake-service/

RUN go work init && \
    go work use ./pkg && \
    go work use ./services/datalake-service

WORKDIR /app/services/datalake-service
RUN go mod download

WORKDIR /app
COPY pkg/ ./pkg/
COPY services/datalake-service/ ./services/datalake-service/

WORKDIR /app/services/datalake-service
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/app ./cmd/main.go


# Stage 2: Runtime
FROM alpine:latest
WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/app .
COPY --from=builder /app/services/datalake-service/config ./config

# Запускаем
CMD ["./app"]