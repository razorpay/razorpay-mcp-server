FROM golang:1.24.2-alpine@sha256:7772cb5322baa875edd74705556d08f0eeca7b9c4b5367754ce3f2f00041ccee AS builder

# Install git
RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

# Build arguments with defaults
ARG VERSION="dev"
ARG COMMIT
ARG BUILD_DATE

# Use build args if provided, otherwise use fallbacks
RUN if [ -z "$COMMIT" ]; then \
        COMMIT=$(git rev-parse HEAD 2>/dev/null || echo 'unknown'); \
    fi && \
    if [ -z "$BUILD_DATE" ]; then \
        BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ); \
    fi && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags "-X main.version=${VERSION} -X main.commit=${COMMIT} -X main.date=${BUILD_DATE}" -o razorpay-mcp-server ./cmd/razorpay-mcp-server

FROM alpine:latest@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

RUN apk --no-cache add ca-certificates

# Create a non-root user to run the application
RUN addgroup -S rzpgroup && adduser -S rzp -G rzpgroup

WORKDIR /app

COPY --from=builder /app/razorpay-mcp-server .

# Change ownership of the application to the non-root user
RUN chown -R rzp:rzpgroup /app

ENV CONFIG="" \
    RAZORPAY_KEY_ID="" \
    RAZORPAY_KEY_SECRET="" \
    PORT="8090" \
    MODE="stdio" \
    LOG_FILE=""

# Switch to the non-root user
USER rzp

# Use shell form to allow variable substitution and conditional execution.
# Credentials are read from RAZORPAY_KEY_ID / RAZORPAY_KEY_SECRET env vars by the
# server itself; never pass them as CLI args, as argv is visible to all local users.
# exec replaces the shell so the server runs as PID 1 and receives signals directly.
ENTRYPOINT ["sh", "-c", "exec ./razorpay-mcp-server stdio ${CONFIG:+--config ${CONFIG}} ${LOG_FILE:+--log-file ${LOG_FILE}}"]