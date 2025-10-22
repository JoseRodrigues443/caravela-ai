# Caravela AI REST API

This document describes the REST API that provides a communication layer between the Golang backend and the Tauri frontend.

> **📌 Note:** The API server runs on **port 8765** by default (not 8080) to avoid conflicts with Docker and other common services. This port can be customized with the `--port` flag.

## Overview

The REST API exposes data collected from various integrations (GitHub, GitLab, Jira, Slack, etc.) through a set of HTTP endpoints. The API uses native Go 1.22 routing features with method matching and wildcards.

**Default Base URL:** `http://localhost:8765`

## Starting the API Server

```bash
# Build the project
go build -o caravela ./src/cmd/

# Start the API server (default: localhost:8765)
./caravela serve

# Custom host and port
./caravela serve --host 0.0.0.0 --port 3000

# Custom database path
./caravela serve --database /path/to/database.db
```

## API Endpoints

### Health Check

**GET** `/api/health`

Returns the health status of the API server.

**Example:**
```bash
curl http://localhost:8765/api/health
```

**Response:**
```json
{
  "status": "healthy"
}
```

### Statistics

**GET** `/api/stats`

Returns summary statistics about stored data.

**Example:**
```bash
curl http://localhost:8765/api/stats
```

**Response:**
```json
{
  "issues": 42,
  "pull_requests": 15,
  "work_items": 28,
  "notifications": 156,
  "unread_notifications": 23,
  "messages": 2341,
  "channels": 12,
  "users": 87
}
```

### Issues

**GET** `/api/issues`

Get a paginated list of issues from all integrated services.

**Query Parameters:**
- `limit` (optional, default: 50, max: 100) - Number of items to return
- `offset` (optional, default: 0) - Number of items to skip

**Examples:**
```bash
# Get first 50 issues (default)
curl http://localhost:8765/api/issues

# Get first 10 issues
curl http://localhost:8765/api/issues?limit=10

# Get next 10 issues (pagination)
curl http://localhost:8765/api/issues?limit=10&offset=10

# Pretty print with jq
curl http://localhost:8765/api/issues?limit=5 | jq
```

**Response:**
```json
{
  "data": [
    {
      "id": "github-123",
      "title": "Fix authentication bug",
      "description": "Users cannot log in with OAuth",
      "status": "open",
      "priority": "high",
      "author": {
        "id": "user-1",
        "username": "johndoe",
        "email": "john@example.com",
        "displayName": "John Doe",
        "avatarUrl": "https://...",
        "status": "active"
      },
      "createdAt": "2024-01-15T10:30:00Z",
      "updatedAt": "2024-01-16T14:20:00Z",
      "url": "https://github.com/org/repo/issues/123",
      "source": "github",
      "labels": ["bug", "authentication"],
      "comments": []
    }
  ],
  "limit": 50,
  "offset": 0,
  "count": 1
}
```

**GET** `/api/issues/{id}`

Get a specific issue by ID, including comments.

**Examples:**
```bash
# Get specific issue
curl http://localhost:8765/api/issues/github-123

# Pretty print
curl http://localhost:8765/api/issues/github-123 | jq

# Extract just the title
curl -s http://localhost:8765/api/issues/github-123 | jq -r '.title'
```

**Response:**
```json
{
  "id": "github-123",
  "title": "Fix authentication bug",
  "description": "Users cannot log in with OAuth",
  "status": "open",
  "priority": "high",
  "author": { ... },
  "comments": [
    {
      "id": "comment-1",
      "content": "I'm looking into this",
      "author": { ... },
      "createdAt": "2024-01-15T11:00:00Z",
      "url": "https://..."
    }
  ],
  "createdAt": "2024-01-15T10:30:00Z",
  "updatedAt": "2024-01-16T14:20:00Z",
  "url": "https://github.com/org/repo/issues/123",
  "source": "github"
}
```

### Pull Requests

**GET** `/api/pull-requests`

Get a paginated list of pull requests from all integrated services.

**Query Parameters:**
- `limit` (optional, default: 50, max: 100)
- `offset` (optional, default: 0)

**Examples:**
```bash
# Get all pull requests
curl http://localhost:8765/api/pull-requests

# Get first 5 PRs
curl http://localhost:8765/api/pull-requests?limit=5

# Get open PRs (filter by status using jq)
curl -s http://localhost:8765/api/pull-requests | jq '.data[] | select(.status=="open")'
```

**Response:** Similar to issues endpoint

**GET** `/api/pull-requests/{id}`

Get a specific pull request by ID, including comments.

**Examples:**
```bash
# Get specific PR
curl http://localhost:8765/api/pull-requests/github-pr-456

# Get PR with comments
curl -s http://localhost:8765/api/pull-requests/github-pr-456 | jq '.comments'
```

### Work Items

**GET** `/api/work-items`

Get a paginated list of work items (tasks, stories, epics) from integrated services.

**Query Parameters:**
- `limit` (optional, default: 50, max: 100)
- `offset` (optional, default: 0)

**Examples:**
```bash
# Get all work items
curl http://localhost:8765/api/work-items

# Get high priority items (filter with jq)
curl -s http://localhost:8765/api/work-items | jq '.data[] | select(.priority=="high")'

# Count items by type
curl -s http://localhost:8765/api/work-items | jq '.data | group_by(.type) | map({type: .[0].type, count: length})'
```

**Response:** Similar to issues endpoint

### Notifications

**GET** `/api/notifications`

Get a paginated list of notifications.

**Query Parameters:**
- `limit` (optional, default: 50, max: 100)
- `offset` (optional, default: 0)
- `unread` (optional, boolean) - Filter for unread notifications only

**Examples:**
```bash
# Get all notifications
curl http://localhost:8765/api/notifications

# Get only unread notifications
curl http://localhost:8765/api/notifications?unread=true

# Get first 5 unread notifications
curl http://localhost:8765/api/notifications?unread=true&limit=5

# Count unread notifications
curl -s http://localhost:8765/api/notifications?unread=true | jq '.count'
```

**Response:**
```json
{
  "data": [
    {
      "id": "notif-1",
      "type": "mention",
      "title": "You were mentioned",
      "content": "@johndoe can you review this?",
      "createdAt": "2024-01-15T10:30:00Z",
      "url": "https://...",
      "isRead": false,
      "source": "slack"
    }
  ],
  "limit": 50,
  "offset": 0,
  "count": 1
}
```

### Messages

**GET** `/api/messages`

Get a paginated list of messages from chat integrations.

**Query Parameters:**
- `limit` (optional, default: 50, max: 100)
- `offset` (optional, default: 0)
- `channel` (optional) - Filter by channel ID

**Examples:**
```bash
# Get all messages
curl http://localhost:8765/api/messages

# Get messages from specific channel
curl http://localhost:8765/api/messages?channel=general

# Get latest 10 messages from a channel
curl http://localhost:8765/api/messages?channel=general&limit=10

# Search for messages containing text (using jq)
curl -s http://localhost:8765/api/messages | jq '.data[] | select(.content | contains("meeting"))'
```

**Response:**
```json
{
  "data": [
    {
      "id": "msg-1",
      "content": "Hello team!",
      "author": { ... },
      "channel": "general",
      "createdAt": "2024-01-15T10:30:00Z",
      "attachments": [],
      "reactions": [
        {
          "emoji": "👍",
          "count": 3
        }
      ]
    }
  ],
  "limit": 50,
  "offset": 0,
  "count": 1
}
```

### Channels

**GET** `/api/channels`

Get a paginated list of channels from chat integrations.

**Query Parameters:**
- `limit` (optional, default: 50, max: 100)
- `offset` (optional, default: 0)

**Examples:**
```bash
# Get all channels
curl http://localhost:8765/api/channels

# Get channel names only
curl -s http://localhost:8765/api/channels | jq '.data[].name'

# Get public channels only
curl -s http://localhost:8765/api/channels | jq '.data[] | select(.isPrivate==false)'

# Count channels by source
curl -s http://localhost:8765/api/channels | jq '.data | group_by(.source) | map({source: .[0].source, count: length})'
```

**Response:**
```json
{
  "data": [
    {
      "id": "channel-1",
      "name": "general",
      "description": "General discussion",
      "isPrivate": false,
      "source": "slack",
      "createdAt": "2024-01-01T00:00:00Z"
    }
  ],
  "limit": 50,
  "offset": 0,
  "count": 1
}
```

## CORS Support

The API includes CORS middleware to allow requests from the Tauri frontend. The following headers are set:

- `Access-Control-Allow-Origin`: Reflects the Origin header (or * if not set)
- `Access-Control-Allow-Methods`: GET, POST, PUT, DELETE, OPTIONS
- `Access-Control-Allow-Headers`: Content-Type, Authorization
- `Access-Control-Max-Age`: 3600

## Error Handling

All errors return a JSON response with an `error` field:

```json
{
  "error": "Issue not found: invalid-id"
}
```

Common HTTP status codes:
- `200 OK` - Success
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

## Frontend Integration

### TypeScript Client

The project includes a TypeScript API client at `src/ui/src/api/client.ts`:

```typescript
import { apiClient } from './api/client';

// Get stats
const stats = await apiClient.getStats();

// Get issues
const issues = await apiClient.getIssues(50, 0);

// Get specific issue
const issue = await apiClient.getIssueById('github-123');
```

### React Hooks

React hooks are available at `src/ui/src/hooks/useAPI.ts`:

```typescript
import { useIssues, useStats } from './hooks/useAPI';

function MyComponent() {
  const { data: stats, loading, error } = useStats();
  const { data: issues, loading: issuesLoading } = useIssues({ limit: 10 });

  if (loading) return <div>Loading...</div>;
  if (error) return <div>Error: {error}</div>;

  return (
    <div>
      <h2>Total Issues: {stats.issues}</h2>
      <ul>
        {issues?.data.map(issue => (
          <li key={issue.id}>{issue.title}</li>
        ))}
      </ul>
    </div>
  );
}
```

### Configuration

Set the API base URL in your environment:

```bash
# .env file
VITE_API_BASE_URL=http://localhost:8765
```

Or configure it in `src/ui/src/config.ts`.

## Architecture

```
┌─────────────────┐
│  Tauri Frontend │
│   (React + TS)  │
└────────┬────────┘
         │
         │ HTTP/REST
         │
┌────────▼────────┐
│   Go REST API   │
│  (net/http)     │
└────────┬────────┘
         │
         │ SQL
         │
┌────────▼────────┐
│  SQLite DB      │
│  (caravela.db)  │
└─────────────────┘
```

## Testing with curl

### Quick Test Suite

Here's a quick test suite to verify all endpoints are working:

```bash
#!/bin/bash
# Test all API endpoints

BASE_URL="http://localhost:8765"

echo "Testing Caravela AI REST API"
echo "=============================="
echo ""

# Test 1: Health Check
echo "1. Testing health endpoint..."
curl -s $BASE_URL/api/health | jq
echo ""

# Test 2: Statistics
echo "2. Testing stats endpoint..."
curl -s $BASE_URL/api/stats | jq
echo ""

# Test 3: Issues
echo "3. Testing issues endpoint..."
curl -s $BASE_URL/api/issues?limit=2 | jq '.count'
echo ""

# Test 4: Pull Requests
echo "4. Testing pull requests endpoint..."
curl -s $BASE_URL/api/pull-requests?limit=2 | jq '.count'
echo ""

# Test 5: Work Items
echo "5. Testing work items endpoint..."
curl -s $BASE_URL/api/work-items?limit=2 | jq '.count'
echo ""

# Test 6: Notifications
echo "6. Testing notifications endpoint..."
curl -s $BASE_URL/api/notifications?limit=2 | jq '.count'
echo ""

# Test 7: Unread Notifications
echo "7. Testing unread notifications..."
curl -s $BASE_URL/api/notifications?unread=true | jq '.count'
echo ""

# Test 8: Messages
echo "8. Testing messages endpoint..."
curl -s $BASE_URL/api/messages?limit=2 | jq '.count'
echo ""

# Test 9: Channels
echo "9. Testing channels endpoint..."
curl -s $BASE_URL/api/channels | jq '.count'
echo ""

echo "✅ All tests completed!"
```

### Advanced curl Examples

#### Pagination
```bash
# Get first page
curl -s http://localhost:8765/api/issues?limit=10&offset=0 | jq

# Get second page
curl -s http://localhost:8765/api/issues?limit=10&offset=10 | jq

# Get all pages (loop)
for i in {0..40..10}; do
  echo "Page $((i/10 + 1)):"
  curl -s "http://localhost:8765/api/issues?limit=10&offset=$i" | jq '.data[].title'
done
```

#### Filtering with jq
```bash
# Get open issues only
curl -s http://localhost:8765/api/issues | \
  jq '.data[] | select(.status=="open")'

# Get high priority items
curl -s http://localhost:8765/api/work-items | \
  jq '.data[] | select(.priority=="high")'

# Get issues from specific source
curl -s http://localhost:8765/api/issues | \
  jq '.data[] | select(.source=="github")'

# Get issues by author
curl -s http://localhost:8765/api/issues | \
  jq '.data[] | select(.author.username=="johndoe")'
```

#### Aggregations with jq
```bash
# Count issues by status
curl -s http://localhost:8765/api/issues | \
  jq '.data | group_by(.status) | map({status: .[0].status, count: length})'

# Count items by source
curl -s http://localhost:8765/api/issues | \
  jq '.data | group_by(.source) | map({source: .[0].source, count: length})'

# Get issues created in last 24 hours
curl -s http://localhost:8765/api/issues | \
  jq --arg date "$(date -u -v-1d +%Y-%m-%d)" \
  '.data[] | select(.createdAt > $date)'
```

#### Performance Testing
```bash
# Measure response time
time curl -s http://localhost:8765/api/stats > /dev/null

# Detailed timing
curl -w "@curl-format.txt" -o /dev/null -s http://localhost:8765/api/stats

# Create curl-format.txt:
cat > curl-format.txt << EOF
    time_namelookup:  %{time_namelookup}\n
       time_connect:  %{time_connect}\n
    time_appconnect:  %{time_appconnect}\n
   time_pretransfer:  %{time_pretransfer}\n
      time_redirect:  %{time_redirect}\n
 time_starttransfer:  %{time_starttransfer}\n
                    ----------\n
         time_total:  %{time_total}\n
EOF
```

#### Save responses
```bash
# Save to file
curl -s http://localhost:8765/api/stats > stats.json

# Save with headers
curl -i http://localhost:8765/api/stats > stats-with-headers.txt

# Download all data
curl -s http://localhost:8765/api/issues > issues.json
curl -s http://localhost:8765/api/pull-requests > prs.json
curl -s http://localhost:8765/api/work-items > work-items.json
```

#### Error Handling
```bash
# Test 404
curl -i http://localhost:8765/api/issues/nonexistent-id

# Test with verbose output
curl -v http://localhost:8765/api/health

# Test CORS
curl -H "Origin: http://localhost:1420" \
     -H "Access-Control-Request-Method: GET" \
     -X OPTIONS \
     -i http://localhost:8765/api/health
```

## Next Steps

1. **Authentication**: Add JWT authentication for securing API endpoints
2. **WebSockets**: Add real-time updates using WebSockets
3. **Filtering**: Add more advanced filtering and sorting options
4. **Search**: Implement full-text search across all entities
5. **Aggregations**: Add more complex aggregations and analytics endpoints

