# -------- Builder stage --------
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy go mod files first and download deps (better layer caching)
COPY go.mod ./
RUN go mod download

# Copy the rest of the source
COPY . .

# Build a static binary
RUN CGO_ENABLED=0 GOOS=linux go build -o hello-service ./...

# -------- Runtime stage --------
FROM alpine:3.20

# Create non-root user
RUN adduser -D -g '' appuser

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/hello-service .

# Expose the app port
EXPOSE 8080

USER appuser

# Optionally you could set a default subject here (the app already defaults to World)
# ENV HELLO_SUBJECT=World

ENTRYPOINT ["./hello-service"]
