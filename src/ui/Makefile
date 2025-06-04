.PHONY: install dev build clean android-dev ios-dev android-init ios-init help

# Default target
all: install

# Install dependencies
install:
	pnpm install

# Development
dev:
	pnpm tauri dev

# Development
web:
	pnpm dev

# Build for production
build:
	pnpm tauri build

# Clean build artifacts
clean:
	rm -rf src-tauri/target
	rm -rf dist

# Android development
android-dev:
	pnpm tauri android dev

# iOS development
ios-dev:
	pnpm tauri ios dev

# Initialize Android
android-init:
	pnpm tauri android init

# Initialize iOS
ios-init:
	pnpm tauri ios init

# Help target
help:
	@echo "Available targets:"
	@echo "  install     - Install dependencies"
	@echo "  dev         - Run development server"
	@echo "  build       - Build for production"
	@echo "  clean       - Clean build artifacts"
	@echo "  android-dev - Run Android development"
	@echo "  ios-dev     - Run iOS development"
	@echo "  android-init - Initialize Android project"
	@echo "  ios-init    - Initialize iOS project" 