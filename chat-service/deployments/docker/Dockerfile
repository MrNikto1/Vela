# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata gcc musl-dev

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build with optimizations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X main.Version=$(git describe --tags 2>/dev/null || echo 'dev')" \
    -o /chat-service ./cmd/api/

# === Runtime stage ===
FROM alpine:3.19

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata curl openssl ffmpeg opus-tools

# Create non-root user
RUN addgroup -S app && adduser -S -G app app

# Copy binary and config
COPY --from=builder /chat-service /usr/local/bin/chat-service
COPY configs/ /etc/vela/chat-service/configs/
COPY --chown=app:app .env /etc/vela/chat-service/.env

# Create directories
RUN mkdir -p /var/log/vela/chat-service \
    && mkdir -p /tmp/uploads \
    && chown -R app:app /var/log/vela /tmp/uploads

WORKDIR /etc/vela/chat-service

USER app

EXPOSE 8080 8081 9090

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:8080/api/v1/health || exit 1

ENTRYPOINT ["/usr/local/bin/chat-service"]