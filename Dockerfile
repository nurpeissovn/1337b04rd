# Stage 1: Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy everything (includes go.mod, go.sum, source code, templates, etc.)
COPY . .

# Build the Go binary
RUN go build -o main cmd/main.go

# Stage 2: Minimal runtime image
FROM alpine

WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /app/main .

EXPOSE 8080

# Correct spelling: ENTRYPOINT (not ENtrypoint)
ENTRYPOINT ["./main"]
