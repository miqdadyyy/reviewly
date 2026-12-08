FROM oven/bun:1 AS web-builder

WORKDIR /web
# Copy manifest and lockfile first to leverage layer caching
COPY web/package.json web/bun.lock ./
# Install dependencies from the frozen lockfile
RUN bun install --frozen-lockfile
# Copy the rest of the frontend source
COPY web/ ./
# Build the production frontend bundle into /web/dist
RUN bun run build

FROM golang:1.26-alpine AS builder

WORKDIR /build
# CGO toolchain is required by the SQLite driver (github.com/mattn/go-sqlite3)
RUN apk add --no-cache gcc musl-dev
# Copy go mod files to current directory
COPY go.mod go.sum ./
# Download all dependency files
RUN go mod download -x
# Copy rest of the application source code
COPY . .
# Build with CGO enabled so the SQLite driver works at runtime
RUN CGO_ENABLED=1 GOOS=linux go build -o bin/cli ./cmd/cli

# Create separated image to reduce image size
FROM alpine:3.21
# Set workdir to /app
WORKDIR /app
# musl runtime libs needed by the CGO-linked SQLite binary
RUN apk add --no-cache libc6-compat
# Copy binary file from builder to alpine image
COPY --from=builder /build/bin/cli .
# Copy config files
COPY --from=builder /build/config/production.yaml ./config/production.yaml
# Copy the built frontend so the HTTP server can serve it from ./web/dist
COPY --from=web-builder /web/dist ./web/dist
# Run create storage dir for sqlite
RUN mkdir -p /app/storage
# App Environment
ENV APP_ENV=production
# SQLite database, NATS store and feature flags live here; mount it to keep data across upgrades
VOLUME /app/storage
# Exposing app ports
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
# Auto-run all services on container start
ENTRYPOINT ["/app/cli", "start", "--foreground"]