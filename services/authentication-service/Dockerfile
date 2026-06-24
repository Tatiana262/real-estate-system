# Stage 1: Build
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY pkg/go.mod pkg/go.sum ./pkg/
COPY services/authentication-service/go.mod services/authentication-service/go.sum ./services/authentication-service/

RUN go work init && \
    go work use ./pkg && \
    go work use ./services/authentication-service

WORKDIR /app/services/authentication-service
RUN go mod download

WORKDIR /app
COPY pkg/ ./pkg/
COPY services/authentication-service/ ./services/authentication-service/

WORKDIR /app/services/authentication-service
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/app ./cmd/main.go


# Stage 2: Runtime
FROM alpine:latest
WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/app .
COPY --from=builder /app/services/authentication-service/config ./config

# Запускаем
CMD ["./app"]