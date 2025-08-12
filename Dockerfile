# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY main.go .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o healthcheck .

# Runtime stage
FROM alpine:latest

# Install required packages for system monitoring
RUN apk --no-cache add \
    procfs \
    coreutils \
    systemd \
    curl \
    ca-certificates

# Create non-root user
RUN addgroup -g 1001 healthcheck && \
    adduser -D -s /bin/sh -u 1001 -G healthcheck healthcheck

WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/healthcheck .

# Change ownership
RUN chown healthcheck:healthcheck /app/healthcheck

# Switch to non-root user
USER healthcheck

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/ping || exit 1

# Run the application
CMD ["./healthcheck"]