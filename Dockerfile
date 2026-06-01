FROM golang:1.26 AS builder

# Set workdir for build to /app
WORKDIR /build
# Copy go mod files to current directory
COPY go.mod go.sum ./
# Download all dependency files
RUN go mod download -x
# Copy rest of the application source code
COPY . .
# Build application
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/http ./cmd/http
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/nsq ./cmd/nsq
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/cron ./cmd/cron
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/cli ./cmd/cli

# Create separated image to reduce image size
FROM alpine
# Set workdir to /app
WORKDIR /app
# Copy binary file from builder to alpine image
COPY --from=builder /build/bin/http .
COPY --from=builder /build/bin/nsq .
COPY --from=builder /build/bin/cron .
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
# Set entrypoint to binary files
CMD ["/app/http"]
