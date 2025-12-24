# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-essential build-base

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -o zkvote ./cmd/zkvote

# Final stage
FROM alpine:latest

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/zkvote .

# Copy web files if they exist
COPY --from=builder /app/web ./web

# Create data directory
RUN mkdir -p data

# Expose API port
EXPOSE 8080

# Run the server
ENTRYPOINT ["./zkvote", "server", "start", "--port", "8080", "--host", "0.0.0.0"]
