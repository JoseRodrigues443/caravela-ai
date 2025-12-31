# caravela-ai

🌊 Navigate the sea of complexity at your workplace

Caravela AI is a unified data aggregation platform that collects and normalizes data from multiple workplace tools (GitHub, Jira, Slack, etc.) into a single API and dashboard.

## Quick Start

### 1. Install Dependencies and Build

```bash
make deps     # Install dependencies and setup Git hooks
make build    # Build the application
```

### 2. Register a Service with Fake Data

For testing, register a service and use fake data (no real credentials needed):

```bash
# Register a fake GitHub service
./bin/caravela-ai register \
  --name "Demo GitHub" \
  --type github \
  --config '{"token":"fake","username":"demo"}' \
  --active

# Pull fake data (no real API calls)
./bin/caravela-ai run --dry-run
```

This will populate your database with realistic fake data including:
- 5 fake pull requests
- 5 fake issues  
- 4 fake notifications
- 3 fake users

### 3. Run the Application (3 Terminals)

After installation and build, you'll typically need **3 terminals** to run the full application:

#### Terminal 1: Go API Server

Start the REST API server:

```bash
make serve
# Or directly: ./bin/caravela-ai serve

# API will be available at: http://localhost:8765
```

Test the API:

```bash
# Check health
curl http://localhost:8765/api/health

# Get statistics
curl http://localhost:8765/api/stats

# List issues
curl http://localhost:8765/api/issues?limit=5
```

**Swagger Documentation:**
- http://localhost:8765/swagger/index.html
- http://localhost:8765/swagger/doc.json

#### Terminal 2: Caravela UI (Tauri Frontend)

Start the Tauri desktop app:

```bash
cd src/ui
npm install        # First time only
npm run tauri dev
```

Or from the project root:

```bash
make tauri-dev
```

#### Terminal 3: Caravela CLI

Use the CLI to manage services, fetch data, and run commands:

```bash
# Fetch data from all active services
./bin/caravela-ai run

# Fetch fake data for testing
./bin/caravela-ai run --dry-run

# Register a new service
./bin/caravela-ai register --name "My Service" --type github --config '{"token":"..."}' --active

# List registered services
./bin/caravela-ai list

# View help
./bin/caravela-ai --help
```

### Alternative: Single Command (All-in-One)

If you prefer to run everything in one command:

```bash
make start  # Starts API server, Tauri app, and Ollama
```

## Usage with Real Data

To use real integrations instead of fake data:

### GitHub

```bash
./bin/caravela-ai register \
  --name "My GitHub" \
  --type github \
  --config '{"token":"ghp_YOUR_TOKEN","username":"your_username","repositories":["owner/repo1"]}' \
  --active

# Run without --dry-run flag
./bin/caravela-ai run
```

### Jira

```bash
./bin/caravela-ai register \
  --name "My Jira" \
  --type jira \
  --config '{"baseURL":"https://your-domain.atlassian.net","username":"email@example.com","apiToken":"YOUR_TOKEN","projectKeys":["PROJ"]}' \
  --active

./bin/caravela-ai run
```

### Slack

```bash
./bin/caravela-ai register \
  --name "My Slack" \
  --type slack \
  --config '{"token":"xoxb-YOUR_TOKEN","botToken":"xoxb-BOT_TOKEN","userID":"U123456"}' \
  --active

./bin/caravela-ai run
```

## Architecture

```
┌─────────────────┐      ┌──────────────┐      ┌─────────────────┐
│  Tauri Desktop  │ ───> │  REST API    │ ───> │ SQLite Database │
│  React + TS     │ HTTP │  Go Server   │ SQL  │  caravela.db    │
└─────────────────┘      └──────────────┘      └─────────────────┘
                              ▲
                              │
                         Integration
                           Adapters
                              │
                    ┌─────────┼─────────┐
                    │         │         │
                  GitHub    Jira     Slack
```

## Common Commands

### Build & Setup
| Command | Description |
|---------|-------------|
| `make deps` | Install dependencies and setup Git hooks |
| `make build` | Build the application (Go binary + Tauri) |
| `make help` | Show all available make targets |

### Running the Application
| Command | Description |
|---------|-------------|
| `make serve` | Start API server only (Terminal 1) |
| `make tauri-dev` | Start Tauri frontend only (Terminal 2) |
| `make start` | Start both API server and Tauri app (all-in-one) |
| `make stop` | Stop all running processes |
| `./bin/caravela-ai run` | Fetch data from services (Terminal 3 - CLI) |
| `./bin/caravela-ai run --dry-run` | Fetch fake data for testing |

### Development & Testing
| Command | Description |
|---------|-------------|
| `make test` | Run tests |
| `make test-api` | Test REST API endpoints |
| `make db-query` | Quick view of database contents |
| `make swagger` | Generate API documentation |

## Database

View your data:

```bash
# Quick CLI view
make db-query

# Open web-based viewer
make db-view

# Direct SQLite access
sqlite3 caravela.db "SELECT * FROM issues LIMIT 5;"
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/health` | Health check |
| GET | `/api/stats` | Summary statistics |
| GET | `/api/issues` | List issues (paginated) |
| GET | `/api/pull-requests` | List pull requests |
| GET | `/api/work-items` | List work items |
| GET | `/api/notifications` | List notifications |
| GET | `/api/messages` | List messages |
| GET | `/api/channels` | List channels |

See [docs/API.md](docs/API.md) for complete API documentation.

## Documentation

- 📘 [Quick Start Guide](docs/QUICKSTART.md) - Detailed setup instructions
- 📗 [Usage Guide](docs/USAGE.md) - Complete CLI reference
- 📙 [API Documentation](docs/API.md) - REST API endpoints
- 📕 [Database Schema](docs/DATABASE.md) - Database structure
- 📓 [Swagger/OpenAPI](docs/SWAGGER.md) - Interactive API docs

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

## License

See [LICENSE](LICENSE) file for details.
