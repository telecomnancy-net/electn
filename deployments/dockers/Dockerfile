# syntax=docker/dockerfile:1
FROM golang:1.24.6-alpine AS builder

# Install dependencies
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code (.dockerignore keeps secrets and postgres_data out)
COPY . .

# Build the application
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o server ./cmd/server

# Final stage: pinned base, non-root user, no shell tooling needed at runtime.
FROM alpine:3.22

RUN apk --no-cache add ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app

WORKDIR /app

COPY --from=builder /app/server ./server

USER app

EXPOSE 8080

CMD ["./server"]
