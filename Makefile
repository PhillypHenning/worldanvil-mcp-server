.PHONY: build test clean run install dev

# Build the binary
build:
	go build -o worldanvil-mcp-server main.go

# Build for multiple platforms
build-all:
	GOOS=darwin GOARCH=amd64 go build -o bin/worldanvil-mcp-server-darwin-amd64 main.go
	GOOS=darwin GOARCH=arm64 go build -o bin/worldanvil-mcp-server-darwin-arm64 main.go
	GOOS=linux GOARCH=amd64 go build -o bin/worldanvil-mcp-server-linux-amd64 main.go
	GOOS=windows GOARCH=amd64 go build -o bin/worldanvil-mcp-server-windows-amd64.exe main.go

# Run tests
test:
	go test -v ./...

# Run with race detector
test-race:
	go test -race -v ./...

# Clean build artifacts
clean:
	rm -f worldanvil-mcp-server
	rm -rf bin/

# Run the server
run:
	go run main.go

# Install dependencies
install:
	go mod download
	go mod tidy

# Development mode (HTTP mode on localhost:8080)
dev:
	go run main.go -http :8080

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Generate module documentation
docs:
	go doc -all

# Docker commands
docker-build:
	docker build --no-cache -t worldanvil-mcp-server .

docker-run:
	docker run --rm -p 8080:8080 --env-file .env worldanvil-mcp-server

docker-compose-up:
	docker-compose up -d

docker-compose-down:
	docker-compose down
