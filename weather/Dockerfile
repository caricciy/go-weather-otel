# Stage 1: Build
FROM golang:1.24.1-alpine AS builder

WORKDIR /build

# Install CA certificates for HTTPS
RUN apk --no-cache add ca-certificates

# Copy go.mod and go.sum first (for caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /build/app ./cmd/main.go

# Stage 2: Runtime
FROM alpine:latest

# Install CA certificates (for HTTPS requests)
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /build/app /application/app

# Expose port
EXPOSE 8001

# Run as non-root user (optional but recommended)
RUN adduser -D -u 1000 appuser
USER appuser

# Entrypoint
ENTRYPOINT ["/application/app"]