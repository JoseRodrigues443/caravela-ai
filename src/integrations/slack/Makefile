# Makefile for Caravela AI Slack Integration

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
	$(GO) build -o $(BUILD_DIR)/slack-integration .

# Testing
.PHONY: test
test:
	$(GOTEST) -v .

# Run only mock tests (doesn't require credentials)
.PHONY: test-mock
test-mock:
	$(GOTEST) -v -run TestMockSlackIntegration .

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
	$(GOGET) github.com/slack-go/slack

# Setup environment (create example .env file)
.PHONY: setup-env
setup-env:
	@echo "Creating .env.example file..."
	@echo "# Slack Integration Environment Variables" > .env.example
	@echo "SLACK_TOKEN=xoxp-your-slack-user-token" >> .env.example
	@echo "SLACK_BOT_TOKEN=xoxb-your-slack-bot-token" >> .env.example
	@echo "SLACK_USER_ID=U01ABCD1234" >> .env.example
	@echo "SLACK_CHANNEL=C01ABCD5678" >> .env.example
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
	@echo "Caravela AI Slack Integration Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  all            - Run formatting and tests"
	@echo "  fmt            - Format code using gofmt"
	@echo "  build          - Build the Slack integration"
	@echo "  test           - Run all tests"
	@echo "  test-mock      - Run only mock tests (no credentials needed)"
	@echo "  test-coverage  - Run tests with coverage reporting"
	@echo "  clean          - Remove build artifacts"
	@echo "  deps           - Update dependencies"
	@echo "  setup-env      - Create an example .env file"
	@echo "  test-with-env  - Load environment from .env and run tests"
	@echo "  help           - Show this help message"