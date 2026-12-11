# --- Stage 1 ---
    FROM golang:1.27.4-alpine AS builder

    # Certificates for HTTPS-requests
    RUN apk add --no-cache ca-certificates git

    WORKDIR /app

    # Copy go.mod and go.sum for dependencies
    COPY go.mod go.sum ./
    RUN go mod download

    # Copy code
    COPY cmd/ ./cmd/
    COPY internal/ ./internal/

    RUN go vet ./...

    # Build binary for Linux
    RUN CGO_ENABLED=0 GOOS=linux go build \
        -trimpath \
        -ldflags="-s -w" \
        -buildvcs=false \
        -o /app/bin/api \
        ./cmd/api

# --- Stage 2 ---
    FROM alpine:3.20

    # Certificates for HTTPS-requests
    RUN apk --no-cache add ca-certificates

    # Non root user
    RUN addgroup -S appgroup && adduser -S appuser -G appgroup

    WORKDIR /app

    # Copy binary file only
    COPY --from=builder /app/bin/api ./api

    USER appuser

    CMD ["./api"]