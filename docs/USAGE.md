# Caravela AI Usage Guide

This guide explains how to use the Caravela AI CLI to register services and run data collection pipelines.

## Table of Contents

- [Getting Started](#getting-started)
- [Registering Services](#registering-services)
- [Running Pipelines](#running-pipelines)
- [Dry Run Mode](#dry-run-mode)
- [Environment Variables](#environment-variables)
- [Examples](#examples)

## Getting Started

Build the CLI:

```bash
make build
# or
go build -o bin/caravela-ai ./src/cmd/
```

## Registering Services

Use the `register` command to add new service integrations.

### Basic Syntax

```bash
caravela-ai register --name <NAME> --type <TYPE> --config <JSON_CONFIG> [--active]
```

### Supported Service Types

- `github` - GitHub integration
- `slack` - Slack integration
- `jira` - Jira integration

### Examples

#### Register a GitHub Service

```bash
caravela-ai register \
  --name "My GitHub" \
  --type github \
  --config '{"token":"ghp_xxxxxxxxxxxxx","username":"myuser","repositories":["owner/repo1","owner/repo2"]}' \
  --active
```

#### Register a Slack Service

```bash
caravela-ai register \
  --name "Team Slack" \
  --type slack \
  --config '{"token":"xoxb-xxxxxxxxxxxxx","botToken":"xoxb-bot-token","userID":"U123456"}' \
  --active
```

#### Register a Jira Service

```bash
caravela-ai register \
  --name "Project Jira" \
  --type jira \
  --config '{"baseURL":"https://your-domain.atlassian.net","username":"your-email@example.com","apiToken":"your-api-token","projectKeys":["PROJ1","PROJ2"]}' \
  --active
```

#### Register from a Configuration File

Create a JSON file (e.g., `github-config.json`):

```json
{
  "token": "ghp_xxxxxxxxxxxxx",
  "username": "myuser",
  "organizations": ["myorg"],
  "repositories": ["myorg/repo1", "myorg/repo2"]
}
```

Then register:

```bash
caravela-ai register \
  --name "My GitHub" \
  --type github \
  --config-file github-config.json \
  --active
```

## Running Pipelines

Use the `run` command to execute data collection pipelines for all active services.

### Basic Syntax

```bash
caravela-ai run [--dry-run] [--timeout SECONDS]
```

### Options

- `--dry-run` - Run in dry-run mode with fake data (no real API calls)
- `--timeout` - Timeout in seconds for pipeline execution (default: 300)

### Examples

#### Run with Real API Calls

```bash
caravela-ai run
```

Output:
```
🚀 Starting pipeline execution...
   Mode: LIVE (calling real APIs)

✓ Pipeline execution completed successfully!
```

#### Run in Dry-Run Mode

```bash
caravela-ai run --dry-run
```

Output:
```
🚀 Starting pipeline execution...
   Mode: DRY RUN (using fake data)

✓ Pipeline execution completed successfully!
```

#### Run with Custom Timeout

```bash
caravela-ai run --timeout 600
```

## Dry Run Mode

Dry-run mode allows you to test your pipeline setup without making real API calls. Instead of calling external APIs, the integrations will return fake data generated using the [go-faker](https://github.com/go-faker/faker) library.

### When to Use Dry Run Mode

- **Testing** - Test your pipeline configuration without consuming API rate limits
- **Development** - Develop and debug pipeline logic without real data
- **Demonstrations** - Show how the system works without needing real credentials

### How It Works

When you run pipelines with the `--dry-run` flag:

1. The system creates all configured integrations
2. Each integration is set to dry-run mode
3. Instead of making API calls, integrations return fake data:
   - GitHub: Fake issues, pull requests, notifications
   - Slack: Fake messages, channels, users
   - Jira: Fake work items, issues, notifications

### Example: Testing a GitHub Integration

```bash
# Register a GitHub service (can use dummy credentials in dry-run mode)
caravela-ai register \
  --name "Test GitHub" \
  --type github \
  --config '{"token":"dummy","username":"testuser"}' \
  --active

# Run in dry-run mode to test
caravela-ai run --dry-run
```

This will:
- Return 5 fake pull requests
- Return 5 fake issues
- Return 4 fake notifications
- Return 3 fake users
- All with realistic-looking fake data

## Environment Variables

### Database Configuration

- `CARAVELA_DB_PATH` - Path to the SQLite database file (default: `./caravela.db`)
- `CARAVELA_MASTER_PASSWORD` - Master password for encrypting credentials (default: `default-master-password`)

**⚠️ Security Note**: In production, always set a strong master password via the environment variable.

### Example

```bash
export CARAVELA_DB_PATH="/var/lib/caravela/data.db"
export CARAVELA_MASTER_PASSWORD="your-strong-password-here"

caravela-ai run
```

## Examples

### Complete Workflow

1. **Set up environment**:

```bash
export CARAVELA_DB_PATH="./my-caravela.db"
export CARAVELA_MASTER_PASSWORD="my-secure-password"
```

2. **Register a GitHub integration**:

```bash
caravela-ai register \
  --name "Production GitHub" \
  --type github \
  --config '{"token":"ghp_your_token","username":"your_username"}' \
  --active
```

3. **Test with dry-run**:

```bash
caravela-ai run --dry-run
```

4. **Run with real data**:

```bash
caravela-ai run
```

### Testing Multiple Integrations

```bash
# Register multiple services
caravela-ai register --name "GitHub" --type github --config '{"token":"...","username":"user"}' --active
caravela-ai register --name "Slack" --type slack --config '{"token":"...","userID":"U123"}' --active
caravela-ai register --name "Jira" --type jira --config '{"baseURL":"...","username":"...","apiToken":"..."}' --active

# Test all integrations with fake data
caravela-ai run --dry-run

# Run all pipelines with real data
caravela-ai run
```

## Command Reference

### Global Flags

- `--config string` - Config file path (default: `$HOME/.myproject.yaml`)
- `-v, --verbose` - Enable verbose output
- `-h, --help` - Show help information

### Commands

#### `register`

Register a new service integration.

**Flags:**
- `--name string` - Service name (required)
- `--type string` - Service type: github, slack, jira (required)
- `--config string` - Configuration as JSON string
- `--config-file string` - Path to configuration JSON file
- `--active` - Set service as active (default: true)

#### `run`

Execute data collection pipelines.

**Flags:**
- `--dry-run` - Use fake data instead of real API calls
- `--timeout int` - Timeout in seconds (default: 300)

#### `version`

Print the version number.

## Troubleshooting

### Database Initialization Errors

If you see database initialization errors, ensure:
- The database path is writable
- You have set `CARAVELA_MASTER_PASSWORD`

### Service Registration Errors

If service registration fails:
- Verify your JSON configuration is valid
- Check that all required fields are provided
- Ensure the service type is supported

### Pipeline Execution Errors

If pipeline execution fails:
- Try running with `--dry-run` first to test your setup
- Check that your API credentials are valid
- Increase the timeout if operations are timing out

## Next Steps

- Explore other commands: `service`, `credential`, `user`
- Set up automated pipeline runs with cron or systemd timers
- Integrate with your existing workflows

For more information, see the [README](./README.md) or run `caravela-ai --help`.
