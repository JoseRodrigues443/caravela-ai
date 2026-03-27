# Makefile for Caravela AI MCP Integration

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
	$(GO) build -o $(BUILD_DIR)/mcp-integration .

# Testing
.PHONY: test
test:
	$(GOTEST) -v .

# Run package tests that do not require a live MCP server (default unit tests)
.PHONY: test-mock
test-mock:
	$(GOTEST) -v -run TestMCPIntegration_ .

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
	@echo '# Transport: stdio (subprocess) or http (streamable HTTP)' > .env.example
	@echo 'MCP_TRANSPORT=stdio' >> .env.example
	@echo '# Stdio: executable (e.g. npx, uvx, path to binary)' >> .env.example
	@echo 'MCP_COMMAND=npx' >> .env.example
	@echo '# JSON array of arguments, e.g. ["-y","@modelcontextprotocol/server-filesystem","/tmp"]' >> .env.example
	@echo 'MCP_ARGS=' >> .env.example
	@echo '# Optional JSON object of extra env vars for the subprocess' >> .env.example
	@echo 'MCP_ENV=' >> .env.example
	@echo '# HTTP transport: streamable MCP endpoint URL' >> .env.example
	@echo 'MCP_HTTP_URL=' >> .env.example
	@echo '# Optional JSON object of HTTP headers, e.g. {"Authorization":"Bearer …"}' >> .env.example
	@echo 'MCP_HTTP_HEADERS=' >> .env.example
	@echo '# Optional: true to disable the standalone SSE stream (HTTP only)' >> .env.example
	@echo 'MCP_DISABLE_STANDALONE_SSE=false' >> .env.example
	@echo '# Per-operation timeout (Go duration), e.g. 60s, 2m' >> .env.example
	@echo 'MCP_OPERATION_TIMEOUT=60s' >> .env.example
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
	@echo "Caravela AI MCP Integration Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  all            - Run formatting and tests"
	@echo "  fmt            - Format code using gofmt"
	@echo "  build          - Build the MCP integration package"
	@echo "  test           - Run all tests"
	@echo "  test-mock      - Run unit tests (TestMCPIntegration_*)"
	@echo "  test-coverage  - Run tests with coverage reporting"
	@echo "  clean          - Remove build artifacts"
	@echo "  deps           - Update dependencies"
	@echo "  setup-env      - Create .env.example"
	@echo "  test-with-env  - Load .env and run tests"
	@echo "  help           - Show this help message"
