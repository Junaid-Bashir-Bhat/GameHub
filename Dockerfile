# Stage 1: Build the Go application
FROM golang:1.25.6-alpine AS builder

WORKDIR /app

# Copy dependency files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy application source code
COPY . .

# Compile Go application
RUN CGO_ENABLED=0 GOOS=linux go build -o gamehub .

# Stage 2: Create lightweight runtime image
FROM alpine:3.22

WORKDIR /app

# Install CA certificates
RUN apk --no-cache add ca-certificates

# Copy compiled binary from builder
COPY --from=builder /app/gamehub .

# Application port
EXPOSE 8080

# Start application
CMD ["./gamehub"]
