.PHONY: all build run clean lint test deps help

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

# Default target
all: build

# Build the application
build:
	go build -ldflags "$(LDFLAGS)" -o bin/termagotchi ./cmd/termagotchi

# Run the application
run: build
	./bin/termagotchi

# Clean build artifacts
clean:
	rm -f bin/termagotchi

lint:
	golangci-lint run

# Run tests
test:
	go test -race ./...

# Install dependencies
deps:
	go mod tidy

# Show help
help:
	@echo "Available commands:"
	@echo "  build  - Build the termagotchi application"
	@echo "  run    - Build and run the application"
	@echo "  clean  - Remove build artifacts"
	@echo "  test   - Run tests (with the race detector)"
	@echo "  lint   - Run linter"
	@echo "  deps   - Install dependencies"
	@echo "  help   - Show this help message"
