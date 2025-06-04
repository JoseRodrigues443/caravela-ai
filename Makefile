.PHONY: all build run test clean lint deps dev-tools dev fmt setup submodule-init submodule-update

# Default target
all: deps build

# Directories
BIN_DIR := ./bin
CMD_DIR := ./cmd
SRC_DIR := ./src

# Go settings
GO      := go
GOFLAGS :=
BINARY  := caravela-ai

# Build configurations
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.Version=$(VERSION)"

# Build the application
build:
	mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BIN_DIR)/$(BINARY) .

# Run the application
run: build
	$(BIN_DIR)/$(BINARY)

# Run tests
test:
	$(GO) test -v ./...

# Run tests with coverage
test-cover:
	$(GO) test -v -cover ./...

# Clean build artifacts
clean:
	rm -rf $(BIN_DIR)
	$(GO) clean

# Run linters
lint: dev-tools
	golangci-lint run

# Format code
fmt:
	$(GO) fmt ./...

# Install required development dependencies
deps: setup
	$(GO) mod download
	$(GO) get -u github.com/machinebox/graphql
	$(GO) mod tidy

# Setup development environment
setup: dev-tools
	@echo "Setting up Git hooks..."
	@chmod +x scripts/setup-hooks.sh
	@./scripts/setup-hooks.sh

# Install developer tools
dev-tools:
	# Install golangci-lint if not already installed
	which golangci-lint || (go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	# Install air for hot reloading if not already installed
	which air || (go install github.com/air-verse/air@latest)

# Start development environment
dev:
	air -c .air.toml

# Database operations
db-migrate:
	go run ./src/cmd/migrate.go

# Generate documentation
docs:
	$(GO) doc -all > docs/api.md

# Print version information
version:
	@echo $(VERSION)

# Help target
help:
	@echo "Caravela-AI Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make <target>"
	@echo ""
	@echo "Targets:"
	@echo "  all             Build the application (default)"
	@echo "  build           Build the application"
	@echo "  run             Run the application"
	@echo "  test            Run tests"
	@echo "  test-cover      Run tests with coverage"
	@echo "  clean           Clean build artifacts"
	@echo "  lint            Run linters"
	@echo "  fmt             Format code"
	@echo "  deps            Install dependencies"
	@echo "  setup           Setup development environment (including Git hooks)"
	@echo "  dev             Start development environment"
	@echo "  db-migrate      Run database migrations"
	@echo "  docs            Generate documentation"
	@echo "  version         Print version information"
	@echo "  submodule-init  Initialize Git submodules"
	@echo "  submodule-update Update Git submodules to their latest commits"
	@echo "  help            Print this help message"

# Submodule operations
submodule-init:
	git submodule init
	git submodule update --init --recursive

submodule-update:
	git submodule update --remote --merge