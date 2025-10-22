# Makefile Quick Reference

## 🚀 Quick Start - Run Everything

```bash
# Run both API server and Tauri app together
make start
```

This single command will:
1. Build the Go binary
2. Start the API server on http://localhost:8765
3. Start the Tauri desktop app
4. Keep both running until you press Ctrl+C

Press **Ctrl+C** to stop both processes gracefully.

## Individual Components

### Run Only the API Server
```bash
make serve
```
Starts only the Go REST API server on http://localhost:8765

### Run Only the Tauri App
```bash
make tauri-dev
```
Starts only the Tauri desktop application (frontend)

### Stop All Processes
```bash
make stop
```
Stops all running Caravela AI processes (server and Tauri)

## Common Workflows

### Development Workflow
```bash
# First time setup
make deps setup

# Start everything
make start

# In another terminal - run tests
make test

# Format code
make fmt

# Check for issues
make lint
```

### Database Operations
```bash
# Run demo to populate data
make demo

# Quick view of database
make db-query

# Open database in browser
make db-view
```

### Building and Testing
```bash
# Build only
make build

# Run tests
make test

# Run tests with coverage
make test-cover

# Clean build artifacts
make clean
```

## All Available Commands

### Main Targets
| Command | Description |
|---------|-------------|
| `make start` | 🚀 Run both API server and Tauri app (recommended) |
| `make serve` | Run only the API server |
| `make tauri-dev` | Run only the Tauri frontend |
| `make stop` | Stop all running processes |

### Build Targets
| Command | Description |
|---------|-------------|
| `make all` | Build the application (default) |
| `make build` | Build the application |
| `make run` | Run the CLI application |
| `make clean` | Clean build artifacts |

### Development
| Command | Description |
|---------|-------------|
| `make dev` | Start development environment (Go hot reload) |
| `make deps` | Install dependencies |
| `make setup` | Setup development environment (including Git hooks) |
| `make fmt` | Format code |
| `make lint` | Run linters |

### Testing
| Command | Description |
|---------|-------------|
| `make test` | Run tests |
| `make test-cover` | Run tests with coverage |
| `make test-api` | Test REST API endpoints |
| `make demo` | Run full CLI demonstration |

### Database
| Command | Description |
|---------|-------------|
| `make db-migrate` | Run database migrations |
| `make db-view` | Open database viewer in browser |
| `make db-query` | Quick view of database contents |

### Other
| Command | Description |
|---------|-------------|
| `make docs` | Generate documentation |
| `make version` | Print version information |
| `make help` | Print help message |

## Examples

### Example 1: First Time Setup
```bash
# Install dependencies and setup
make deps setup

# Populate sample data
make demo

# Start everything
make start
```

### Example 2: Daily Development
```bash
# Start your work
make start

# The server and app are now running
# Make changes to your code
# Press Ctrl+C when done

# Format and test
make fmt test
```

### Example 3: Testing API Only
```bash
# Start just the API server
make serve

# In another terminal, test endpoints
curl http://localhost:8765/api/health
curl http://localhost:8765/api/stats

# Stop the server
make stop
```

### Example 4: Working on Frontend Only
```bash
# Start the API in background
make serve &

# Work on Tauri app
make tauri-dev

# When done
make stop
```

### Example 5: Testing the API
```bash
# Start the server
make serve

# In another terminal, run API tests
make test-api

# Or manually test endpoints
curl http://localhost:8765/api/health
curl http://localhost:8765/api/stats | jq
```

## Tips

1. **Use `make start`** for the full development experience - it runs both server and UI together

2. **Press Ctrl+C once** to stop both processes gracefully when running `make start`

3. **Check logs**: Both server and Tauri logs will appear in the same terminal when using `make start`

4. **Database location**: By default uses `caravela.db` in the project root

5. **API port**: Default is 8765, configure in the serve command or use flags:
   ```bash
   ./bin/caravela-ai serve --port 3000
   ```

6. **Separate terminals**: For more control, you can run `make serve` in one terminal and `make tauri-dev` in another

## Troubleshooting

### Port Already in Use
If port 8765 is already in use:
```bash
# Stop all processes
make stop

# Or manually kill the process
lsof -ti:8765 | xargs kill -9
```

### Build Errors
```bash
# Clean and rebuild
make clean
make build
```

### Dependencies Issues
```bash
# Reinstall dependencies
make deps
```

### Database Issues
```bash
# Check database contents
make db-query

# Or view in browser
make db-view
```

## Need Help?

```bash
# Show all commands
make help

# Or read the documentation
cat SETUP_COMPLETE.md
cat docs/QUICKSTART.md
```

