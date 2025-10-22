# Quick Start Guide

## Overview

Caravela AI consists of two main components:
1. **Go Backend** - Collects data from integrations and exposes it via REST API
2. **Tauri Frontend** - Desktop UI for viewing and managing the data

## Prerequisites

- Go 1.22+ (for backend)
- Node.js 18+ (for frontend)
- SQLite3

## Step 1: Start the Backend API Server

First, build and start the Go REST API server:

```bash
# Build the project
go build -o caravela ./src/cmd/

# Start the API server (default: localhost:8765)
./caravela serve

# Or with custom settings
./caravela serve --host localhost --port 8765 --database caravela.db
```

The server will:
- Initialize the SQLite database
- Create necessary tables
- Start listening on http://localhost:8765
- Enable CORS for the Tauri frontend

### Verify the API is running:

```bash
# Check health
curl http://localhost:8765/api/health

# Get stats
curl http://localhost:8765/api/stats

# Get issues
curl http://localhost:8765/api/issues?limit=5
```

## Step 2: Configure the Frontend

Navigate to the UI directory and set up the API connection:

```bash
cd src/ui

# Create .env file (or use config.ts)
echo "VITE_API_BASE_URL=http://localhost:8765" > .env
```

## Step 3: Run the Tauri App

```bash
# Install dependencies (if not already done)
npm install

# Run in development mode
npm run tauri dev

# Or build for production
npm run tauri build
```

## Step 4: Populate Data

Use the CLI commands to register services and run data collection:

```bash
# Register a GitHub integration
./caravela register --help

# Run data collection
./caravela run --help
```

Or use the demo script for testing:

```bash
./scripts/demo.sh
```

## Architecture

```
┌──────────────────────────────────────┐
│         Tauri Desktop App            │
│  (React + TypeScript + Tailwind)    │
│                                      │
│  Components:                         │
│  - Dashboard (shows stats, issues)   │
│  - useAPI hooks (data fetching)      │
│  - API Client (HTTP requests)        │
└──────────────┬───────────────────────┘
               │
               │ HTTP REST
               │ (localhost:8765)
               │
┌──────────────▼───────────────────────┐
│          Go API Server               │
│  (net/http - native Go 1.22 routing) │
│                                      │
│  Endpoints:                          │
│  - GET /api/health                   │
│  - GET /api/stats                    │
│  - GET /api/issues                   │
│  - GET /api/issues/{id}              │
│  - GET /api/pull-requests            │
│  - GET /api/work-items               │
│  - GET /api/notifications            │
│  - GET /api/messages                 │
│  - GET /api/channels                 │
└──────────────┬───────────────────────┘
               │
               │ SQL
               │
┌──────────────▼───────────────────────┐
│         SQLite Database              │
│        (caravela.db)                 │
│                                      │
│  Tables:                             │
│  - integration_users                 │
│  - issues                            │
│  - pull_requests                     │
│  - work_items                        │
│  - notifications                     │
│  - messages                          │
│  - channels                          │
│  - comments                          │
└──────────────────────────────────────┘
```

## Data Flow

1. **Data Collection** (CLI)
   ```bash
   ./caravela run --service github
   ```
   - Fetches data from GitHub API
   - Transforms to generic models
   - Stores in SQLite database

2. **API Server** (REST API)
   ```bash
   ./caravela serve
   ```
   - Reads data from SQLite
   - Exposes via REST endpoints
   - Handles CORS for frontend

3. **Tauri App** (Frontend)
   ```bash
   npm run tauri dev
   ```
   - Fetches data from REST API
   - Displays in React components
   - Updates in real-time (can add polling)

## Example: Fetching Issues in the UI

### Using the API Client

```typescript
import { apiClient } from './api/client';

// Get issues
const response = await apiClient.getIssues(50, 0);
console.log(response.data); // Array of issues
console.log(response.count); // Number of issues returned
```

### Using React Hooks

```typescript
import { useIssues } from './hooks/useAPI';

function MyComponent() {
  const { data, loading, error, refetch } = useIssues({ limit: 10 });

  if (loading) return <div>Loading...</div>;
  if (error) return <div>Error: {error}</div>;

  return (
    <div>
      <button onClick={refetch}>Refresh</button>
      {data?.data.map(issue => (
        <div key={issue.id}>{issue.title}</div>
      ))}
    </div>
  );
}
```

### Using the Dashboard Component

The project includes a ready-to-use Dashboard component:

```typescript
import { Dashboard } from './components/Dashboard';

function App() {
  return <Dashboard />;
}
```

## API Endpoints Reference

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/health` | Health check |
| GET | `/api/stats` | Summary statistics |
| GET | `/api/issues` | List issues (paginated) |
| GET | `/api/issues/{id}` | Get specific issue |
| GET | `/api/pull-requests` | List pull requests |
| GET | `/api/pull-requests/{id}` | Get specific PR |
| GET | `/api/work-items` | List work items |
| GET | `/api/notifications` | List notifications |
| GET | `/api/messages` | List messages |
| GET | `/api/channels` | List channels |

See [API.md](./API.md) for complete API documentation.

## Common Issues

### API Connection Error

If the frontend shows "Error connecting to API":

1. Check if the API server is running:
   ```bash
   curl http://localhost:8765/api/health
   ```

2. Check CORS settings in `src/api/server.go`

3. Verify the API URL in `src/ui/src/config.ts`

### No Data Showing

If the API is working but no data appears:

1. Check if data has been collected:
   ```bash
   ./caravela run --service github
   ```

2. Verify database has data:
   ```bash
   sqlite3 caravela.db "SELECT COUNT(*) FROM issues;"
   ```

### Port Already in Use

If port 8765 is already in use:

```bash
./caravela serve --port 3000
```

Then update `VITE_API_BASE_URL` in the frontend.

## Next Steps

1. **Add Authentication** - Secure the API with JWT tokens
2. **Add WebSockets** - Real-time updates instead of polling
3. **Add Filtering** - More advanced query parameters
4. **Add Caching** - Redis cache for frequently accessed data
5. **Add Rate Limiting** - Protect against abuse

## Resources

- [API Documentation](./API.md)
- [Database Schema](./DATABASE.md)
- [Usage Guide](./USAGE.md)
- [Requirements](./REQUIREMENTS.md)

