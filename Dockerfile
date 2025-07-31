# Development stage
FROM golang:1.24.4-alpine AS development

# Install build dependencies and Air
RUN apk add --no-cache git ca-certificates tzdata
RUN go install github.com/air-verse/air@latest

# Set working directory
WORKDIR /app

# Copy go mod files first for better layer caching
COPY go.mod go.sum .air.toml ./
RUN go mod download

# Copy all backend source code
COPY . .

# Default command for development (will be overridden by docker-compose)
CMD ["air", "-c", "/app/.air.toml"]
