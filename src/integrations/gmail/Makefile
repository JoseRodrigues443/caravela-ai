# Gmail Integration Makefile

.PHONY: test
test:
	@echo "Running Gmail integration tests..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

.PHONY: lint
lint:
	@echo "Running linter for Gmail integration..."
	golangci-lint run

.PHONY: build
build:
	@echo "Building Gmail integration..."
	go build -v ./...

.PHONY: clean
clean:
	@echo "Cleaning Gmail integration artifacts..."
	rm -f coverage.out coverage.html

.PHONY: help
help:
	@echo "Gmail Integration Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  test    - Run tests with race detection and generate coverage report"
	@echo "  lint    - Run golangci-lint"
	@echo "  build   - Build the integration"
	@echo "  clean   - Remove generated files"
	@echo "  help    - Show this help message"


