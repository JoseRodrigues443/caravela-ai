.PHONY: all build run test clean lint deps dev-tools dev dev-quick fmt setup demo db-view db-query submodule-init submodule-update serve tauri-dev start stop test-api swagger build-go build-tauri

# Default target
all: deps build

# Directories
BIN_DIR := ./bin
SRC_DIR := ./src

# Go settings
GO      := go
GOFLAGS :=
BINARY  := caravela-ai

# Build configurations
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.Version=$(VERSION)"

# Build the application
build-go:
	mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BIN_DIR)/$(BINARY) .

# Build Tauri application
build-tauri:
	@echo "🎨 Building Tauri application with Caravela AI branding..."
	@cd src/ui && npm run tauri build

build: build-go build-tauri

# Run the application
run: build
	$(BIN_DIR)/$(BINARY)

# Run tests
test:
	$(GO) test -v ./...

# Run tests with coverage
test-cover:
	$(GO) test -v -cover ./...

# Test the REST API endpoints
test-api:
	@echo "Testing REST API endpoints..."
	@./scripts/test-api.sh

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
	@if ! command -v golangci-lint >/dev/null 2>&1; then \
		echo "Installing golangci-lint..."; \
		go clean -modcache >/dev/null 2>&1 || true; \
		go clean -cache >/dev/null 2>&1 || true; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest || \
		(echo "Failed to install golangci-lint via go install, trying alternative method..." && \
		 curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v1.64.8); \
	fi
	# Install air for hot reloading if not already installed
	@if ! command -v air >/dev/null 2>&1; then \
		echo "Installing air..."; \
		go install github.com/air-verse/air@latest; \
	fi

# Start development environment (Backend + Frontend with hot reload)
dev: dev-tools
	@echo "🚀 Starting Caravela AI Development Environment..."
	@echo ""
	@echo "Backend (hot reload): http://localhost:8765"
	@echo "Frontend: Tauri Dev Mode"
	@echo ""
	@echo "Press Ctrl+C to stop both processes"
	@echo ""
	@trap 'kill 0' EXIT; \
	PATH="$(HOME)/go/bin:$(PATH)" air -c .air.toml & \
	AIR_PID=$$!; \
	sleep 3; \
	cd src/ui && npm run dev & \
	VITE_PID=$$!; \
	wait


# Quick dev target that skips all tool installations
dev-quick:
	@echo "🚀 Starting Caravela AI Development Environment (Quick Mode)..."
	@echo ""
	@echo "Backend: http://localhost:8765"
	@echo "Frontend: http://localhost:1420"
	@echo ""
	@echo "Press Ctrl+C to stop both processes"
	@echo ""
	@trap 'kill 0' EXIT; \
	go run main.go serve & \
	GO_PID=$$!; \
	sleep 2; \
	cd src/ui && npm run dev & \
	VITE_PID=$$!; \
	wait

# Build and run the API server
serve: build
	@echo "🚀 Starting API server on http://localhost:8765"
	$(BIN_DIR)/$(BINARY) serve

# Run Tauri in development mode
tauri-dev:
	@echo "🎨 Starting Tauri frontend..."
	@cd src/ui && npm run tauri dev

# Run both server and Tauri in parallel
start: build
	@echo "🚀 Starting Caravela AI (API + Tauri)..."
	@echo ""
	@echo "API Server: http://localhost:8765"
	@echo "Tauri App: Starting..."
	@echo ""
	@echo "Press Ctrl+C to stop both processes"
	@echo ""
	@trap 'kill 0' EXIT; \
	$(BIN_DIR)/$(BINARY) serve & \
	SERVER_PID=$$!; \
	sleep 2; \
	cd src/ui && npm run tauri dev & \
	TAURI_PID=$$!; \
	wait

# Stop all running processes
stop:
	@echo "🛑 Stopping all Caravela AI processes..."
	@pkill -f "$(BINARY) serve" || true
	@pkill -f "tauri dev" || true
	@echo "✅ All processes stopped"

# Database operations
db-migrate:
	@echo "⚠️  Database migrations not yet implemented"
	@echo "The database schema is automatically initialized on first run"

# Generate Swagger documentation
swagger:
	@echo "📚 Generating Swagger documentation..."
	@which swag >/dev/null 2>&1 || (echo "Installing swag..." && go install github.com/swaggo/swag/cmd/swag@latest)
	@PATH="$(HOME)/go/bin:$(PATH)" swag init --generalInfo src/api/doc.go --output docs/swagger --parseDependency --parseInternal
	@echo "✓ Swagger docs generated at docs/swagger/"

# Generate documentation
docs:
	$(GO) doc -all > docs/api.md

# Print version information
version:
	@echo $(VERSION)

# Demo - Run full demonstration of CLI features
demo:
	@echo "Running Caravela AI Demo..."
	@./scripts/demo.sh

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
	@echo "Main Targets:"
	@echo "  start           🚀 Run both API server and Tauri app (recommended)"
	@echo "  serve           Run only the API server"
	@echo "  tauri-dev       Run only the Tauri frontend"
	@echo "  stop            Stop all running processes"
	@echo ""
	@echo "Build Targets:"
	@echo "  all             Build the application (default)"
	@echo "  build           Build the application"
	@echo "  build-tauri     Build Tauri application with Caravela AI branding"
	@echo "  run             Run the CLI application"
	@echo "  clean           Clean build artifacts"
	@echo ""
	@echo "Development:"
	@echo "  dev             Start dev environment (Backend hot reload + Vite frontend)"
	@echo "  dev-quick       Start dev environment (quick mode, no tool installations)"
	@echo "  deps            Install dependencies"
	@echo "  setup           Setup development environment (including Git hooks)"
	@echo "  fmt             Format code"
	@echo "  lint            Run linters"
	@echo ""
	@echo "Testing:"
	@echo "  test            Run tests"
	@echo "  test-cover      Run tests with coverage"
	@echo "  test-api        Test REST API endpoints"
	@echo "  demo            Run full CLI demonstration"
	@echo ""
	@echo "Database:"
	@echo "  db-migrate      Run database migrations"
	@echo "  db-view         Open database viewer in browser"
	@echo "  db-query        Quick view of database contents"
	@echo ""
	@echo "Other:"
	@echo "  docs            Generate documentation"
	@echo "  swagger         Generate Swagger/OpenAPI documentation"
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