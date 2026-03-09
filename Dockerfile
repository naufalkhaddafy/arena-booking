# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install swaggo
RUN go install github.com/swaggo/swag/cmd/swag@latest

# Copy go mod and set up environment
COPY go.mod ./
# Remove go.sum from COPY to avoid requiring it locally on fresh clone
RUN go mod download || true

# Copy source code
COPY . .

# Generate swagger docs, run tidy
RUN go mod tidy
RUN swag init -g cmd/main.go -o docs/swagger

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/main.go

# Final stage
FROM alpine:latest

WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /app/main .
COPY --from=builder /app/.env* ./
COPY --from=builder /app/docs/swagger ./docs/swagger

# Expose port
EXPOSE 3000

# Command to run the application
CMD ["./main"]
