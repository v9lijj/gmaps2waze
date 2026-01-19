# Multi-stage build for minimal image size
FROM golang:1.23-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Working directory
WORKDIR /build

# Copy go.mod and go.sum for dependency caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build optimized binary for target architecture
RUN CGO_ENABLED=0 go build \
    -ldflags="-w -s" \
    -o gmaps2waze \
    ./cmd/gmaps2waze

# Final image based on Alpine (minimal size)
FROM alpine:latest

# Image metadata
LABEL org.opencontainers.image.source="https://github.com/v9lijj/gmaps2waze"
LABEL org.opencontainers.image.description="Telegram bot for converting Google Maps links to Waze"
LABEL org.opencontainers.image.licenses="MIT"

# Install CA certificates for HTTPS
RUN apk --no-cache add ca-certificates tzdata

# Create non-privileged user
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

# Working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/gmaps2waze .

# Set executable permissions
RUN chmod +x gmaps2waze

# Switch to non-privileged user
USER appuser

# Healthcheck (optional, if you add an endpoint)
# HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
#   CMD ["/app/gmaps2waze", "healthcheck"]

# Run application
ENTRYPOINT ["/app/gmaps2waze"]
