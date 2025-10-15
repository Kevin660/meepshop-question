# Banking System Makefile

.PHONY: help build run test test-unit test-integration test-coverage clean docker-build docker-run

# Default target
help:
	@echo "Banking System - Available Commands:"
	@echo ""
	@echo "  build          - Build the application"
	@echo "  run            - Run the server"
	@echo "  test           - Run all tests"
	@echo "  deps           - Install dependencies"
	@echo "  generate-mocks - Generate mocks"
	@echo "  install-mockgen - Install mockgen"

# Build the application
build:
	@echo "Building banking system..."
	go build -o banking-api ./cmd/server

# Run the server
run:
	@echo "Starting banking API server..."
	go run ./cmd/server

# Run all tests
test:
	@echo "Running all tests..."
	go test -v ./...

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod tidy
	go mod download

# Generate mocks using uber-go/mock
generate-mocks:
	@echo "Installing mockgen if not present..."
	@which mockgen > /dev/null || go install go.uber.org/mock/mockgen@latest
	@echo "Generating mocks using uber-go/mock..."
	go generate ./...
	@echo "Mocks generated successfully!"

# Install mockgen if not present
install-mockgen:
	@echo "Installing mockgen..."
	go install go.uber.org/mock/mockgen@latest
