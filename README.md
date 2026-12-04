# caravela-ai

🌊 Navigate the sea of complexity at your workplace

Caravela AI is a unified data aggregation platform that collects and normalizes data from multiple workplace tools (GitHub, Jira, Slack, etc.) into a single API and dashboard.

> [!NOTE]
> This project is open source and ready to be used, modified, and distributed freely under the [MIT License](LICENSE).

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

## Local AI & RAG insights (“Relevant AI insights”)

The home screen can show **Relevant AI insights** after integration data is indexed and analyzed. This uses a local **Ollama** instance: a **chat model** for generation and an **embedding model** for retrieval.

### One-time setup

```bash
# Install Ollama (macOS/Linux), start it, and pull all bundled models (see table below)
make setup-ai
```

This runs `make ollama-install` and `make ollama-start`. The Makefile variable **`OLLAMA_MODELS`** lists everything that gets pulled if missing:

| Model | Role |
|--------|------|
| `llama3.2:3b` | Default chat / completions (also used as an embedding fallback if the embed model is missing) |
| `phi3.5:3.8b` | Optional chat alternative (matches **Settings → Download AI model** in the UI) |
| `gemma2:2b` | Optional smaller/faster chat alternative (same UI picker) |
| `nomic-embed-text` | **RAG embeddings** — required for quality “Relevant AI insights” / vector search |

To pull one model manually:

```bash
ollama pull nomic-embed-text
```

Override names in AI settings / config if you use different Ollama models (`embeddingModel`, `localModel`). To change what `make ollama-start` installs, edit **`OLLAMA_MODELS`** in the `Makefile` (keep it aligned with `docs/AI_INTEGRATION.md` and `EnhancedAISettings.tsx`).

### App settings

1. **Enable AI** in the app settings (otherwise the API returns 403 for AI endpoints).
2. Run an **integration sync** (scheduled fetch or manual). After a successful fetch, analysis is **scheduled automatically** (short debounce so SQLite can finish writing). A **periodic** run also acts as a fallback.

### Troubleshooting

- **`model "nomic-embed-text" not found`** — Run `make ollama-start` again or `ollama pull nomic-embed-text`. The app may fall back to your chat model for embeddings only if Ollama supports `/api/embed` for that model; dedicated embedding models are recommended.
- **`database is locked`** — The app opens SQLite with WAL mode and a busy timeout to reduce contention between sync and RAG. Restart the API after upgrading if you still see locks under heavy load.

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
| `make setup-env` | Create `.env` files from `.env.example` (if missing) |
| `make setup-ai` | Install/start Ollama and pull chat + embedding models for RAG insights |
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

- 📘 [Quick Start Guide](docs/QUICKSTART.md) - Detailed setup instructions (see also **Local AI & RAG insights** above)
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

This project is open source and ready to be used, modified, and distributed freely under the [MIT License](LICENSE).
