# curl Examples - Quick Reference

Quick reference for testing the Caravela AI REST API with curl.

## Quick Start

```bash
# Check if API is running
curl http://localhost:8765/api/health

# Get statistics
curl http://localhost:8765/api/stats

# Run automated test suite
make test-api
```

## Basic Endpoints

### Health Check
```bash
curl http://localhost:8765/api/health
```

### Statistics
```bash
curl http://localhost:8765/api/stats
```

### Pretty Print with jq
```bash
curl -s http://localhost:8765/api/stats | jq
```

## Issues

### Get all issues
```bash
# Default (50 items)
curl http://localhost:8765/api/issues

# First 10 issues
curl http://localhost:8765/api/issues?limit=10

# Next 10 issues (pagination)
curl http://localhost:8765/api/issues?limit=10&offset=10
```

### Get specific issue
```bash
curl http://localhost:8765/api/issues/github-123
```

### Filter issues
```bash
# Get open issues only
curl -s http://localhost:8765/api/issues | jq '.data[] | select(.status=="open")'

# Get high priority issues
curl -s http://localhost:8765/api/issues | jq '.data[] | select(.priority=="high")'

# Get issues from GitHub
curl -s http://localhost:8765/api/issues | jq '.data[] | select(.source=="github")'
```

## Pull Requests

### Get all PRs
```bash
curl http://localhost:8765/api/pull-requests

# First 5 PRs
curl http://localhost:8765/api/pull-requests?limit=5
```

### Get specific PR
```bash
curl http://localhost:8765/api/pull-requests/github-pr-456
```

### Filter PRs
```bash
# Get open PRs
curl -s http://localhost:8765/api/pull-requests | jq '.data[] | select(.status=="open")'

# Get merged PRs
curl -s http://localhost:8765/api/pull-requests | jq '.data[] | select(.status=="merged")'
```

## Work Items

### Get all work items
```bash
curl http://localhost:8765/api/work-items
```

### Filter by priority
```bash
curl -s http://localhost:8765/api/work-items | jq '.data[] | select(.priority=="high")'
```

### Count by type
```bash
curl -s http://localhost:8765/api/work-items | \
  jq '.data | group_by(.type) | map({type: .[0].type, count: length})'
```

## Notifications

### Get all notifications
```bash
curl http://localhost:8765/api/notifications
```

### Get unread notifications only
```bash
curl http://localhost:8765/api/notifications?unread=true
```

### Get first 5 unread
```bash
curl http://localhost:8765/api/notifications?unread=true&limit=5
```

### Count unread
```bash
curl -s http://localhost:8765/api/notifications?unread=true | jq '.count'
```

## Messages

### Get all messages
```bash
curl http://localhost:8765/api/messages
```

### Get messages from specific channel
```bash
curl http://localhost:8765/api/messages?channel=general
```

### Get latest 10 messages
```bash
curl http://localhost:8765/api/messages?channel=general&limit=10
```

### Search messages
```bash
# Find messages containing "meeting"
curl -s http://localhost:8765/api/messages | \
  jq '.data[] | select(.content | contains("meeting"))'
```

## Channels

### Get all channels
```bash
curl http://localhost:8765/api/channels
```

### Get channel names
```bash
curl -s http://localhost:8765/api/channels | jq '.data[].name'
```

### Get public channels only
```bash
curl -s http://localhost:8765/api/channels | \
  jq '.data[] | select(.isPrivate==false)'
```

## Advanced Usage

### Pagination Loop
```bash
# Get all pages of issues
for i in {0..40..10}; do
  echo "Page $((i/10 + 1)):"
  curl -s "http://localhost:8765/api/issues?limit=10&offset=$i" | jq '.data[].title'
done
```

### Count by Status
```bash
curl -s http://localhost:8765/api/issues | \
  jq '.data | group_by(.status) | map({status: .[0].status, count: length})'
```

### Count by Source
```bash
curl -s http://localhost:8765/api/issues | \
  jq '.data | group_by(.source) | map({source: .[0].source, count: length})'
```

### Save to File
```bash
# Save as JSON
curl -s http://localhost:8765/api/stats > stats.json

# Save with headers
curl -i http://localhost:8765/api/stats > stats-with-headers.txt

# Download all data
curl -s http://localhost:8765/api/issues > issues.json
curl -s http://localhost:8765/api/pull-requests > prs.json
```

### Performance Testing
```bash
# Measure response time
time curl -s http://localhost:8765/api/stats > /dev/null

# Detailed timing
curl -w "Time: %{time_total}s\n" -o /dev/null -s http://localhost:8765/api/stats
```

### Error Handling
```bash
# Test 404
curl -i http://localhost:8765/api/issues/nonexistent-id

# Verbose output
curl -v http://localhost:8765/api/health

# Test CORS
curl -H "Origin: http://localhost:1420" \
     -H "Access-Control-Request-Method: GET" \
     -X OPTIONS \
     -i http://localhost:8765/api/health
```

## Testing Script

Run the automated test suite:

```bash
# Run all tests
make test-api

# Or run directly
./scripts/test-api.sh

# With custom base URL
API_BASE_URL=http://localhost:3000 ./scripts/test-api.sh
```

## Tips

1. **Use `-s` flag** to suppress progress output: `curl -s http://...`

2. **Use `jq` for JSON formatting**: `curl -s http://... | jq`

3. **Use `-i` to see headers**: `curl -i http://...`

4. **Use `-v` for verbose debugging**: `curl -v http://...`

5. **Save commonly used commands as shell aliases**:
   ```bash
   alias api-health='curl -s http://localhost:8765/api/health | jq'
   alias api-stats='curl -s http://localhost:8765/api/stats | jq'
   alias api-issues='curl -s http://localhost:8765/api/issues | jq'
   ```

6. **Create a .curlrc file** for default options:
   ```bash
   # ~/.curlrc
   silent
   show-error
   ```

## Common Patterns

### Check if API is running
```bash
curl -f http://localhost:8765/api/health && echo "API is up!" || echo "API is down!"
```

### Get count of items
```bash
curl -s http://localhost:8765/api/issues | jq '.count'
```

### Extract specific fields
```bash
# Get all issue titles
curl -s http://localhost:8765/api/issues | jq '.data[].title'

# Get all issue IDs
curl -s http://localhost:8765/api/issues | jq '.data[].id'

# Get titles and statuses
curl -s http://localhost:8765/api/issues | jq '.data[] | {title, status}'
```

### Filter and format
```bash
# Get open issues with specific fields
curl -s http://localhost:8765/api/issues | \
  jq '.data[] | select(.status=="open") | {title, priority, author: .author.username}'
```

## Troubleshooting

### Connection refused
```bash
# Check if server is running
lsof -i :8765

# Or start it
make serve
```

### Empty results
```bash
# Check if database has data
make db-query

# Or populate with demo data
make demo
```

### jq not found
```bash
# Install jq
brew install jq  # macOS
sudo apt-get install jq  # Linux
```

## See Also

- [API Documentation](API.md) - Complete API reference
- [Makefile Usage](../MAKEFILE_USAGE.md) - Make commands
- [Quick Start](QUICKSTART.md) - Setup guide

