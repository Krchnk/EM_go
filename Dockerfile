# Build stage
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

# Copy everything first so go mod tidy can resolve imports from source
COPY . .

# Tidy will generate go.sum if not present and download all deps
RUN go mod tidy

# Install swag and generate Swagger docs
RUN go install github.com/swaggo/swag/cmd/swag@latest && \
    swag init -g cmd/api/main.go -o docs

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /api ./cmd/api

# Run stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /api             ./api
COPY --from=builder /app/migrations  ./migrations

EXPOSE 8080

CMD ["./api"]
