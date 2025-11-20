# Makefile for iq-azure-sync project

# Default target
all: build

# Build the binary
build: macos-arm64 linux-amd64 windows-amd64

# Build for macOS ARM64
macos-arm64:
	GOOS=darwin GOARCH=arm64 go build -o bin/iq-sync-darwin-arm64 main.go

# Build for Linux AMD64
linux-amd64:
	GOOS=linux GOARCH=amd64 go build -o bin/iq-sync-linux-amd64 main.go

# Build for Windows AMD64
windows-amd64:
	GOOS=windows GOARCH=amd64 go build -o bin/iq-sync-windows-amd64.exe main.go

# Run the application
run:
	go run main.go

# Clean build artifacts
clean:
	rm -rf bin/
	go clean

# Install dependencies
deps:
	go mod tidy

# Help
help:
	@echo "Available targets: all, build, run, clean, deps, help"

