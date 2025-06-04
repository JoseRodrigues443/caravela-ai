# Tauri + React + Typescript

This template should help get you started developing with Tauri, React and Typescript in Vite.

## Prerequisites

### Rust Installation

Install Rust and Cargo using rustup:

```bash
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh
```

After installation, source the environment:

```bash
source "$HOME/.cargo/env"
```

## Recommended IDE Setup

- [VS Code](https://code.visualstudio.com/) + [Tauri](https://marketplace.visualstudio.com/items?itemName=tauri-apps.tauri-vscode) + [rust-analyzer](https://marketplace.visualstudio.com/items?itemName=rust-lang.rust-analyzer)

## Available Commands

The following commands are available through the Makefile:

- `make install` - Install dependencies
- `make dev` - Run development server
- `make build` - Build for production
- `make clean` - Clean build artifacts
- `make android-dev` - Run Android development
- `make ios-dev` - Run iOS development
- `make android-init` - Initialize Android project
- `make ios-init` - Initialize iOS project
