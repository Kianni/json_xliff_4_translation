# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o jsonxlifflab ./cmd/jsonxlifflab

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/jsonxlifflab .

# Copy templates
COPY --from=builder /app/templates ./templates

# Copy migrations (embedded, but kept for reference)
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./jsonxlifflab"]
