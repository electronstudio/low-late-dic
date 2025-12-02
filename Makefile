# Go Makefile for low-late-dic speech recognition

.PHONY: all build clean run test deps

# Default target
all: build

# Build the application
build:
	go build -o stream .

# Clean build artifacts
clean:
	go clean
	rm -f stream

# Run the application
run: build
	./stream

# Run tests
test:
	go test -v ./...

# Download dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Build for different platforms
build-linux:
	GOOS=linux GOARCH=amd64 go build -o stream-linux .

build-windows:
	GOOS=windows GOARCH=amd64 go build -o stream-windows.exe .

build-mac:
	GOOS=darwin GOARCH=amd64 go build -o stream-mac .

# Development mode with hot reload (requires air)
dev:
	air -c .air.toml