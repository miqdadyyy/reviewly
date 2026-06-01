FROM golang:1.26 AS builder

# Set workdir for build to /app
WORKDIR /build
# Copy go mod files to current directory
COPY go.mod go.sum ./
# Download all dependency files
RUN go mod download -x
# Copy rest of the application source code
COPY . .
# Build single CLI binary
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/cli ./cmd/cli

# Create separated image to reduce image size
FROM alpine
# Set workdir to /app
WORKDIR /app
# Copy binary file from builder to alpine image
COPY --from=builder /build/bin/cli .
# Copy config files
COPY --from=builder /build/config ./config
# Copy storage files
COPY --from=builder /build/storage ./storage
# Copy tools files
COPY --from=builder /build/tools ./tools
# App Environment
ENV APP_ENV=production
# Exposing app ports
EXPOSE 8080
# Auto-run all services on container start
ENTRYPOINT ["/app/cli", "start", "--foreground"]
