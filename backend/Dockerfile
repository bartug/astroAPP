# Build stage
FROM golang:1.22-bookworm AS builder

# Install Swiss Ephemeris development files
RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy go mod files first for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build with CGO for Swiss Ephemeris
RUN CGO_ENABLED=1 GOOS=linux go build -o stellara -ldflags="-s -w" ./cmd/api

# Runtime stage
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy binary and assets
COPY --from=builder /app/stellara ./stellara
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/locales ./locales

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
    CMD curl -f http://localhost:8080/health || exit 1

CMD ["./stellara"]
