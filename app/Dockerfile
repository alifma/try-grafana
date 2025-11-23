# TODO: Generate Dockerfile for the applicatin
# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install dependencies
COPY go.mod ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

# Install ca-certificates dan wget untuk HTTPS requests dan health check
RUN apk --no-cache add ca-certificates tzdata wget

# Create non-root user
RUN adduser -D -s /bin/sh appuser

# Create log directory with proper permissions
RUN mkdir -p /app/logs && chown appuser:appuser /app/logs

WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/main .
COPY --chown=appuser:appuser --from=builder /app/main .

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Set environment variables
ENV APP_ENV=production
ENV LOG_OUTPUT=file
ENV PORT=8080

# Run the application
CMD ["./main"]