.PHONY: all build run test clean lint deps dev-tools dev dev-quick fmt setup setup-ai demo db-view db-query submodule-init submodule-update serve tauri-dev start stop test-api swagger build-go build-tauri ollama-install ollama-start ollama-stop ollama-health fetch fetch-dry register-fake-services setup-env

# Default target
all: deps build

# Directories
BIN_DIR := ./bin
SRC_DIR := ./src

# Go settings
GO      := go
GOFLAGS :=
BINARY  := caravela-ai

# Ollama settings (keep in sync with docs/AI_INTEGRATION.md and EnhancedAISettings.tsx)
DEFAULT_OLLAMA_MODEL       := llama3.2:3b
DEFAULT_OLLAMA_EMBED_MODEL := nomic-embed-text
# All models the app may reference: default chat, UI download options, RAG embeddings
OLLAMA_MODELS              := $(DEFAULT_OLLAMA_MODEL) phi3.5:3.8b gemma2:2b $(DEFAULT_OLLAMA_EMBED_MODEL)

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
	@if [ ! -d "src/ui/node_modules" ]; then \
		echo "📦 Installing npm dependencies first..."; \
		cd src/ui && npm install; \
	fi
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

# Create local .env files from .env.example (does not overwrite existing .env)
setup-env:
	@if [ ! -f .env ]; then \
		cp .env.example .env && echo "Created .env from .env.example"; \
	else \
		echo ".env already exists — left unchanged"; \
	fi
	@if [ ! -f src/ui/.env ]; then \
		cp src/ui/.env.example src/ui/.env && echo "Created src/ui/.env from src/ui/.env.example"; \
	else \
		echo "src/ui/.env already exists — left unchanged"; \
	fi

# Install Ollama (if needed), start it, and pull chat + embedding models for local AI / RAG insights
setup-ai: ollama-install ollama-start
	@echo ""
	@echo "✅ Local AI setup complete."
	@echo "   Pulled / verified models: $(OLLAMA_MODELS)"
	@echo "   Default chat: $(DEFAULT_OLLAMA_MODEL)  |  RAG embeddings: $(DEFAULT_OLLAMA_EMBED_MODEL)"
	@echo "   Enable AI in the app settings, then sync integrations."

# Install developer tools
dev-tools: ollama-install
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

# Install Ollama if not already installed
ollama-install:
	@if ! command -v ollama >/dev/null 2>&1; then \
		echo "Installing Ollama..."; \
		OS=$$(uname -s); \
		case $$OS in \
			Darwin) \
				echo "Installing Ollama on macOS..."; \
				if command -v brew >/dev/null 2>&1; then \
					brew install ollama; \
				else \
					echo "❌ Homebrew not found. Please install Homebrew first:"; \
					echo "   /bin/bash -c \"\$$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)\""; \
					echo "   Then run: make ollama-install"; \
					exit 1; \
				fi; \
				;; \
			Linux) \
				echo "Installing Ollama on Linux..."; \
				curl -fsSL https://ollama.com/install.sh | sh; \
				;; \
			*) \
				echo "❌ Unsupported operating system: $$OS"; \
				echo "Please install Ollama manually from: https://ollama.com/download"; \
				exit 1; \
				;; \
		esac; \
	else \
		echo "✅ Ollama is already installed"; \
	fi

# Start Ollama server and ensure default model is available
ollama-start:
	@echo "🤖 Starting Ollama server..."
	@if ! pgrep -f "ollama serve" >/dev/null 2>&1; then \
		if command -v ollama >/dev/null 2>&1; then \
			ollama serve & \
			OLLAMA_PID=$$!; \
			echo "Ollama server started with PID $$OLLAMA_PID"; \
			sleep 3; \
			echo "✅ Ollama server is running on http://localhost:11434"; \
		else \
			echo "❌ Ollama is not installed. Run 'make ollama-install' first."; \
			exit 1; \
		fi; \
	else \
		echo "✅ Ollama server is already running"; \
	fi
	@echo ""
	@echo "📥 Ensuring Ollama models (chat alternatives + RAG embedding)..."
	@if command -v ollama >/dev/null 2>&1; then \
		for m in $(OLLAMA_MODELS); do \
			echo ""; \
			echo "🔍 $$m"; \
			if ollama list 2>/dev/null | tail -n +2 | awk '{print $$1}' | grep -Fxq "$$m"; then \
				echo "   ✅ already available"; \
			else \
				echo "   ⏳ Pulling (first run may take several minutes)..."; \
				ollama pull "$$m" || exit 1; \
				echo "   ✅ done"; \
			fi; \
		done; \
	else \
		echo "❌ ollama not in PATH"; \
		exit 1; \
	fi

# Stop Ollama server
ollama-stop:
	@echo "🛑 Stopping Ollama server..."
	@pkill -f "ollama serve" || true
	@echo "✅ Ollama server stopped"

# Check Ollama health and ensure default model is available
ollama-health:
	@echo "🔍 Checking Ollama health..."
	@if command -v ollama >/dev/null 2>&1; then \
		if curl -s http://localhost:11434/api/tags >/dev/null 2>&1; then \
			echo "✅ Ollama server is healthy"; \
			echo "📋 Available models:"; \
			ollama list || echo "No models installed"; \
			echo ""; \
			echo "💡 Missing models? Run: make ollama-start   (pulls: $(OLLAMA_MODELS))"; \
		else \
			echo "❌ Ollama server is not responding"; \
			echo "💡 Start it with: make ollama-start"; \
		fi; \
	else \
		echo "❌ Ollama is not installed"; \
		echo "💡 Install it with: make ollama-install"; \
		echo ""; \
		echo "Supported platforms:"; \
		echo "  • macOS: Uses Homebrew (brew install ollama)"; \
		echo "  • Linux: Uses official install script"; \
		echo "  • Other: Manual installation from https://ollama.com/download"; \
	fi

# Start development environment (Backend + Frontend with hot reload)
dev: dev-tools ollama-start register-fake-services fetch-dry
	@echo "🚀 Starting Caravela AI Development Environment..."
	@echo ""
	@echo "Backend (hot reload): http://localhost:8765"
	@echo "Frontend: Tauri Dev Mode"
	@echo "AI Server (Ollama): http://localhost:11434"
	@echo ""
	@echo "Press Ctrl+C to stop all processes"
	@echo ""
	@trap 'kill 0' EXIT; \
	PATH="$(HOME)/go/bin:$(PATH)" air -c .air.toml & \
	AIR_PID=$$!; \
	sleep 3; \
	cd src/ui && npm run dev & \
	VITE_PID=$$!; \
	wait


# Quick dev target that skips all tool installations
dev-quick: ollama-start register-fake-services fetch-dry
	@echo "🚀 Starting Caravela AI Development Environment (Quick Mode)..."
	@echo ""
	@echo "Backend: http://localhost:8765"
	@echo "Frontend: http://localhost:1420"
	@echo "AI Server (Ollama): http://localhost:11434"
	@echo ""
	@echo "Press Ctrl+C to stop all processes"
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
start: build ollama-start
	@echo "🚀 Starting Caravela AI (API + Tauri + Ollama)..."
	@echo ""
	@echo "API Server: http://localhost:8765"
	@echo "AI Server (Ollama): http://localhost:11434"
	@echo "Tauri App: Starting..."
	@echo ""
	@echo "Press Ctrl+C to stop all processes"
	@echo ""
	@trap 'kill 0' EXIT; \
	$(BIN_DIR)/$(BINARY) serve & \
	SERVER_PID=$$!; \
	sleep 2; \
	cd src/ui && npm run tauri dev & \
	TAURI_PID=$$!; \
	wait

# Stop all running processes
stop: ollama-stop
	@echo "🛑 Stopping all Caravela AI processes..."
	@# Stop backend processes by pattern
	@pkill -9 -f "air -c .air.toml" 2>/dev/null || true
	@pkill -9 -f "go run main.go serve" 2>/dev/null || true
	@pkill -9 -f "$(BINARY) serve" 2>/dev/null || true
	@pkill -9 -f "caravela-ai serve" 2>/dev/null || true
	@pkill -9 -f "bin/caravela-ai" 2>/dev/null || true
	@# Stop any process listening on port 8765 (API server)
	@lsof -ti:8765 | xargs kill -9 2>/dev/null || true
	@# Stop frontend processes
	@pkill -9 -f "npm run dev" 2>/dev/null || true
	@pkill -9 -f "npm run tauri dev" 2>/dev/null || true
	@pkill -9 -f "tauri dev" 2>/dev/null || true
	@pkill -9 -f "vite.*src/ui" 2>/dev/null || true
	@pkill -9 -f "node.*vite" 2>/dev/null || true
	@# Stop any remaining Vite dev server (usually port 5173 or 1420)
	@lsof -ti:5173 | xargs kill -9 2>/dev/null || true
	@lsof -ti:1420 | xargs kill -9 2>/dev/null || true
	@sleep 1
	@echo "✅ All processes stopped"

# Database operations
db-migrate:
	@echo "⚠️  Database migrations not yet implemented"
	@echo "The database schema is automatically initialized on first run"

# Fetch fresh data from all active services
fetch:
	@echo "🔄 Fetching fresh data from all active services..."
	@echo "This will collect data from all registered and active integrations"
	@echo ""
	@if [ ! -f ./bin/caravela-ai ]; then \
		echo "❌ Binary not found. Building first..."; \
		make build-go; \
	fi
	@./bin/caravela-ai run --timeout 600
	@echo ""
	@echo "✅ Data fetch completed! Fresh data is now available in the database."

# Register fake services for development
register-fake-services:
	@echo "🧹 Cleaning previous database to start from scratch..."
	@rm -f caravela.db demo.db
	@echo "🛠️  Registering fake services..."
	@if [ ! -f ./bin/caravela-ai ]; then \
		echo "❌ Binary not found. Building first..."; \
		make build-go; \
	fi
	@-./bin/caravela-ai register --name "Demo GitHub" --type github --config '{"token":"fake","username":"demo","dry_run":true}' --active >/dev/null 2>&1 || true
	@-./bin/caravela-ai register --name "Demo GitHub 2" --type github --config '{"token":"fake","username":"demo","dry_run":true}' --active >/dev/null 2>&1 || true
	@-./bin/caravela-ai register --name "Demo Slack" --type slack --config '{"token":"fake","botToken":"fake","userID":"U123456","user_id":"U123456","dry_run":true}' --active >/dev/null 2>&1 || true
	@-./bin/caravela-ai register --name "Demo Jira" --type jira --config '{"baseURL":"https://demo.atlassian.net","username":"demo@example.com","apiToken":"fake","projectKeys":["DEMO","TEST"],"dry_run":true}' --active >/dev/null 2>&1 || true
	@echo "✅ Fake services registered."

# Fetch fresh data with dry-run (fake data for testing)
fetch-dry:
	@echo "🔄 Fetching fresh fake data for testing..."
	@echo "This will generate fake data for all registered integrations"
	@echo ""
	@if [ ! -f ./bin/caravela-ai ]; then \
		echo "❌ Binary not found. Building first..."; \
		make build-go; \
	fi
	@-./bin/caravela-ai run --dry-run --timeout 300 || echo "⚠️  Warning: Fetch completed with errors, continuing..."
	@echo ""
	@echo "✅ Fake data fetch process finished."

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
	@echo "  start           🚀 Run API server, Tauri app, and Ollama (recommended)"
	@echo "  serve           Run only the API server"
	@echo "  tauri-dev       Run only the Tauri frontend"
	@echo "  stop            Stop all running processes (including Ollama)"
	@echo ""
	@echo "Build Targets:"
	@echo "  all             Build the application (default)"
	@echo "  build           Build the application"
	@echo "  build-tauri     Build Tauri application with Caravela AI branding"
	@echo "  run             Run the CLI application"
	@echo "  clean           Clean build artifacts"
	@echo ""
	@echo "Development:"
	@echo "  dev             Start dev environment (Backend hot reload + Vite frontend + Ollama)"
	@echo "  dev-quick       Start dev environment (quick mode, no tool installations + Ollama)"
	@echo "  setup-env       Create .env and src/ui/.env from .env.example (skip if they exist)"
	@echo "  setup-ai        Install/start Ollama and pull chat + embedding models (RAG insights)"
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
	@echo "  fetch           Fetch fresh data from all active services"
	@echo "  fetch-dry       Fetch fresh fake data for testing"
	@echo ""
	@echo "AI (Ollama):"
	@echo "  setup-ai        Full local AI setup: ollama-install + ollama-start (pulls: $(OLLAMA_MODELS))"
	@echo "  ollama-install  Install Ollama if not already installed"
	@echo "  ollama-start    Start Ollama and ensure chat + embedding models exist"
	@echo "  ollama-stop     Stop Ollama server"
	@echo "  ollama-health   Check Ollama health and list available models"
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