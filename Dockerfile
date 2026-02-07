# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o worldanvil-mcp-server main.go

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/worldanvil-mcp-server .

# Expose port for HTTP mode
EXPOSE 8080

# Run in HTTP mode by default (override for stdio)
ENTRYPOINT ["./worldanvil-mcp-server"]
CMD ["-http", ":8080"]
