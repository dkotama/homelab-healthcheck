# Build stage
FROM golang:1.24.6-alpine AS builder

WORKDIR /app

# Copy go mod files (go.sum may not exist if no dependencies)
COPY go.mod ./

# Download dependencies
RUN go mod download

# Copy source code
COPY main.go .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o healthcheck .

# Runtime stage
FROM alpine:latest

# Install required packages for system healthcheck
RUN apk --no-cache add \
    coreutils \
    util-linux \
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