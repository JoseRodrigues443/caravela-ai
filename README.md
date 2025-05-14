# caravela-ai
Navigate the sea of complexity at your workplace


```bash

# Project root
project-root/
├── go.mod
├── go.sum
├── README.md
├── cmd/
│   ├── cli/
│   │   └── main.go        # CLI entry point
│   └── server/
│       └── main.go        # API server entry point
├── core/
│   ├── internal/
│   │   ├── database/
│   │   │   ├── sqlite.go  # SQLite implementation
│   │   │   └── models.go  # Data models
│   │   ├── services/
│   │   │   └── service.go # Business logic
│   │   └── credentials/
│   │       ├── store.go   # Credential store interface
│   │       └── secure.go  # Secure implementation
│   ├── api/
│   │   ├── server.go      # gRPC server setup
│   │   ├── handlers.go    # API handlers
│   │   └── proto/         # Protocol buffer definitions
│   │       ├── api.proto
│   │       └── api.pb.go  # Generated code
│   └── ui/
│       ├── templates/     # UI templates
│       └── assets/        # Static assets
├── pkg/                   # Public packages that can be imported by other projects
│   └── utils/
│       ├── logger.go
│       └── config.go
└── configs/
    └── config.yaml        # Application configuration

```# test

## Development Setup

### Git Hooks

This repository uses Git hooks to ensure code quality and consistency. The hooks are automatically installed when you run:

```bash
make deps
```

Or you can set them up separately with:

```bash
make setup
```

The following hooks will be installed:
- **pre-commit**: Runs before each commit to ensure code quality
  - Enforces branch naming conventions
  - Checks commit size
  - Runs code formatters and linters
  - Runs tests
  - Checks for sensitive data
  - And more...

If you need to bypass the hooks in exceptional cases, you can use:
```bash
git commit --no-verify
```
