.PHONY: all build run test clean lint deps dev-tools dev fmt setup demo db-view db-query submodule-init submodule-update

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

# Demo - Run full demonstration of CLI features
demo:
	@echo "Running Caravela AI Demo..."
	@./demo.sh

# View database in web browser
db-view:
	@echo "Opening database viewer in browser..."
	@if command -v sqlite-web >/dev/null 2>&1; then \
		sqlite-web demo.db; \
	else \
		echo ""; \
		echo "❌ sqlite-web is not installed."; \
		echo ""; \
		echo "To install (choose one):"; \
		echo "  • Using pipx (recommended):"; \
		echo "    brew install pipx && pipx install sqlite-web"; \
		echo ""; \
		echo "  • Using uvx:"; \
		echo "    uvx sqlite-web demo.db"; \
		echo ""; \
		echo "  • Using pip:"; \
		echo "    pip install --user sqlite-web"; \
		echo ""; \
		echo "Then run: make db-view"; \
		echo ""; \
		echo "Alternative: Use DB Browser for SQLite (GUI)"; \
		echo "  brew install --cask db-browser-for-sqlite"; \
		echo ""; \
		echo "Quick view: make db-query"; \
		echo ""; \
	fi

# Quick database query (no installation required)
db-query:
	@echo "📊 Registered Services:"
	@echo "======================"
	@sqlite3 -column -header demo.db "SELECT id, name, type, CASE WHEN active=1 THEN '✓' ELSE '✗' END as active, endpoint FROM services;"
	@echo ""
	@echo "For full database exploration, see: DATABASE.md"
	@echo "Or run: make db-view"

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
	@echo "  db-view         Open database viewer in browser"
	@echo "  db-query        Quick view of database contents"
	@echo "  demo            Run full CLI demonstration"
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