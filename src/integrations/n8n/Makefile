# Makefile for Caravela AI n8n Integration

# Variables
GO=go
GOFMT=gofmt
GOTEST=$(GO) test
GOMOD=$(GO) mod
BUILD_DIR=build
COVER_PROFILE=coverage.out

# Default target
.PHONY: all
all: fmt test

# Formatting
.PHONY: fmt
fmt:
	$(GOFMT) -w .

# Build
.PHONY: build
build:
	mkdir -p $(BUILD_DIR)
	$(GO) build -o $(BUILD_DIR)/n8n-integration .

# Testing
.PHONY: test
test:
	$(GOTEST) -v .

# Run package tests that do not require live credentials (default unit tests)
.PHONY: test-mock
test-mock:
	$(GOTEST) -v -run TestN8nIntegration_ .

# Run tests with code coverage
.PHONY: test-coverage
test-coverage:
	$(GOTEST) -v -coverprofile=$(COVER_PROFILE) .
	$(GO) tool cover -html=$(COVER_PROFILE)

# Clean
.PHONY: clean
clean:
	rm -rf $(BUILD_DIR)
	rm -f $(COVER_PROFILE)

# Dependencies
.PHONY: deps
deps:
	$(GOMOD) tidy

# Setup environment (refresh .env.example template)
.PHONY: setup-env
setup-env:
	@echo "Writing .env.example..."
	@echo '# n8n instance root URL (no /api/v1 path)' > .env.example
	@echo 'N8N_BASE_URL=https://your-instance.app.n8n.cloud' >> .env.example
	@echo '# Settings → n8n API → Create API key (sent as X-N8N-API-KEY)' >> .env.example
	@echo 'N8N_API_KEY=' >> .env.example
	@echo "Done. Copy to .env and fill in (see SETUP.md)."

# Load environment variables from .env file and run tests
.PHONY: test-with-env
test-with-env:
	@if [ -f .env ]; then \
		export $$(cat .env | grep -v '#' | xargs) && $(GOTEST) -v .; \
	else \
		echo "No .env file found. Run 'make setup-env' to create an example."; \
		exit 1; \
	fi

# Help
.PHONY: help
help:
	@echo "Caravela AI n8n Integration Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  all            - Run formatting and tests"
	@echo "  fmt            - Format code using gofmt"
	@echo "  build          - Build the n8n integration package"
	@echo "  test           - Run all tests"
	@echo "  test-mock      - Run unit tests (TestN8nIntegration_*)"
	@echo "  test-coverage  - Run tests with coverage reporting"
	@echo "  clean          - Remove build artifacts"
	@echo "  deps           - Update dependencies"
	@echo "  setup-env      - Create .env.example"
	@echo "  test-with-env  - Load .env and run tests"
	@echo "  help           - Show this help message"
