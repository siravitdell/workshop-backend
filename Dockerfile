# KBTG Backend API Dockerfile
# Multi-stage build for optimized production image following KBTG security standards

# ==============================================================================
# Build Stage
# ==============================================================================
FROM golang:1.21-alpine AS builder

# Install build dependencies for CGO (SQLite requires CGO)
RUN apk add --no-cache \
    git \
    gcc \
    musl-dev \
    sqlite-dev \
    ca-certificates \
    tzdata

# Set working directory
WORKDIR /app

# Copy go mod files for dependency caching
COPY go.mod go.sum ./

# Download dependencies (cached layer if go.mod/go.sum unchanged)
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build arguments for version information
ARG VERSION=dev
ARG BUILD_TIME
ARG GIT_COMMIT

# Build the application with static linking for Alpine compatibility
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build \
    -a -installsuffix cgo \
    -ldflags "-extldflags '-static' -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME} -X main.gitCommit=${GIT_COMMIT}" \
    -o kbtg-backend \
    server.go

# ==============================================================================
# Production Stage
# ==============================================================================
FROM alpine:3.18

# Install runtime dependencies
RUN apk --no-cache add \
    ca-certificates \
    tzdata \
    sqlite \
    curl \
    && rm -rf /var/cache/apk/*

# Create non-root user for security
RUN addgroup -g 1001 -S kbtg && \
    adduser -D -S -u 1001 -G kbtg kbtg

# Set working directory
WORKDIR /app

# Create directories with proper permissions
RUN mkdir -p /app/data /app/logs /app/config && \
    chown -R kbtg:kbtg /app

# Copy binary from builder stage
COPY --from=builder --chown=kbtg:kbtg /app/kbtg-backend ./

# Copy configuration files
COPY --from=builder --chown=kbtg:kbtg /app/result.yaml ./

# Switch to non-root user
USER kbtg

# Health check configuration
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:${PORT:-3000}/health || exit 1

# Expose port (default 3000)
EXPOSE 3000

# Default environment variables
ENV PORT=3000 \
    DB_PATH=/app/data/users.db \
    LOG_LEVEL=info \
    ENVIRONMENT=production

# Volume for persistent data
VOLUME ["/app/data"]

# Command to run the application
CMD ["./kbtg-backend"]

# ==============================================================================
# Metadata Labels (following OCI specification)
# ==============================================================================
LABEL org.opencontainers.image.title="KBTG Backend API" \
      org.opencontainers.image.description="Modern REST API backend built with Go and Fiber framework" \
      org.opencontainers.image.vendor="KBTG (Kasikorn Business-Technology Group)" \
      org.opencontainers.image.authors="KBTG Engineering Team <team@kbtg.tech>" \
      org.opencontainers.image.url="https://github.com/kbtg-tech/kbtg-backend" \
      org.opencontainers.image.documentation="https://github.com/kbtg-tech/kbtg-backend/blob/main/README.md" \
      org.opencontainers.image.source="https://github.com/kbtg-tech/kbtg-backend" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.created="${BUILD_TIME}" \
      org.opencontainers.image.revision="${GIT_COMMIT}" \
      org.opencontainers.image.licenses="MIT"