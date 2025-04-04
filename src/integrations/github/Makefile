# Makefile for Caravela AI GitHub Integration

# Variables
GO=go
GOFMT=gofmt
GOTEST=$(GO) test
GOMOD=$(GO) mod
GOGET=$(GO) get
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
	$(GO) build -o $(BUILD_DIR)/github-integration .

# Testing
.PHONY: test
test:
	$(GOTEST) -v .

# Run only mock tests (doesn't require credentials)
.PHONY: test-mock
test-mock:
	$(GOTEST) -v -run TestMockGitHubIntegration .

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
	$(GOGET) github.com/machinebox/graphql

# Setup environment (create example .env file)
.PHONY: setup-env
setup-env:
	@echo "Creating .env.example file..."
	@echo "# GitHub Integration Environment Variables" > .env.example
	@echo "GITHUB_TOKEN=your-github-personal-access-token" >> .env.example
	@echo "GITHUB_USERNAME=your-github-username" >> .env.example
	@echo "GITHUB_REPO=owner/repository-name" >> .env.example
	@echo ".env.example created. Copy to .env and fill in your values."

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
	@echo "Caravela AI GitHub Integration Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  all            - Run formatting and tests"
	@echo "  fmt            - Format code using gofmt"
	@echo "  build          - Build the GitHub integration"
	@echo "  test