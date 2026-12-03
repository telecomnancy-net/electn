# syntax=docker/dockerfile:1
FROM golang:1.24.6-alpine AS builder

# Install dependencies
RUN apk add --no-cache git

# Set working directory
WORKDIR /src

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies (cached between builds)
RUN --mount=type=cache,target=/go/pkg/mod go mod download

# Copy source code (.dockerignore keeps secrets and postgres_data out)
COPY . .

# Build the application
RUN --mount=type=cache,target=/go/pkg/mod \
	--mount=type=cache,target=/root/.cache/go-build \
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# Final stage: pinned base, non-root user, no shell tooling needed at runtime.
FROM alpine:3.22

RUN apk --no-cache add ca-certificates \
	&& addgroup -S app \
	&& adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/server ./server

USER app

EXPOSE 8080

# Matches the default in internal/config (PORT overrides it at runtime).
ENV PORT=8080

HEALTHCHECK --interval=15s --timeout=5s --start-period=20s --retries=5 \
	CMD wget -qO- "http://127.0.0.1:${PORT}/health" >/dev/null 2>&1 || exit 1

CMD ["./server"]
