# --------------------
# Build Stage
# --------------------
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install certificates
RUN apk add --no-cache ca-certificates

# Copy dependency files first
COPY go.mod ./
COPY go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o quote-api .

# --------------------
# Runtime Stage
# --------------------
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /

# Copy binary
COPY --from=builder /app/quote-api /quote-api

# Application port
EXPOSE 8080

# Run as non-root
USER nonroot:nonroot

ENTRYPOINT ["/quote-api"]
