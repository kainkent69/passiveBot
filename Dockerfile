# STAGE 1: Build the binary
FROM golang:1.26.1-alpine3.23 AS builder

# Install git/ca-certificates if your "Neural Network" needs them
RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Copy go.mod and go.sum first (Layer Caching for faster CI/CD)
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .

# CGO_ENABLED=0 ensures a static binary that runs on any Linux distro
RUN CGO_ENABLED=0 GOOS=linux go build -o /main main.go

# STAGE 2: The Final Production Image
FROM scratch

# Copy SSL certs from builder so your Go app can talk to HTTPS APIs
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
# Copy the compiled binary
COPY --from=builder /main /main

# Expose your "Pipe" port
EXPOSE 8080

# Run it
ENTRYPOINT ["/main"]
