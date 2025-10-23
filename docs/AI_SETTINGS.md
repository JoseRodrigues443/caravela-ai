# AI Settings Implementation

This document describes the AI settings functionality that has been implemented in the Caravela AI backend.

## Overview

The AI settings system allows administrators to configure AI behavior across the platform, including:
- Enabling/disabling AI features globally
- Blacklisting specific integrations from AI processing

## Database Schema

### AI Settings Table

```sql
CREATE TABLE IF NOT EXISTS ai_settings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    allow_ai BOOLEAN DEFAULT TRUE,
    blacklist TEXT, -- JSON array of integration types
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
)
```

### Model Structure

```go
type AISettings struct {
    ID        int64     `json:"id"`
    AllowAI   bool      `json:"allow_ai"`   // Whether AI features are enabled
    Blacklist []string  `json:"blacklist"` // List of integration types that are blacklisted from AI
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

## API Endpoints

### GET /api/ai/settings

Retrieves the current AI settings.

**Response:**
```json
{
  "id": 1,
  "allow_ai": true,
  "blacklist": ["github", "slack"],
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### PUT /api/ai/settings

Updates the AI settings. All fields are optional.

**Request Body:**
```json
{
  "allow_ai": false,
  "blacklist": ["github", "slack", "jira"]
}
```

**Response:**
```json
{
  "id": 1,
  "allow_ai": false,
  "blacklist": ["github", "slack", "jira"],
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T12:00:00Z"
}
```

## Implementation Details

### Database Operations

The AI settings are stored in a single row in the `ai_settings` table. The system uses:

1. **GetAISettings()**: Retrieves current settings, returns default values if none exist
2. **UpdateAISettings()**: Updates existing settings using INSERT OR REPLACE
3. **CreateAISettings()**: Creates new settings (used internally)

### Default Values

When no AI settings exist in the database, the system returns:
- `allow_ai`: `true`
- `blacklist`: `[]` (empty array)

### Blacklist Format

The blacklist is stored as a JSON array of integration type names. Valid integration types include:
- `github`
- `gitlab`
- `slack`
- `jira`
- `zapier`

## Usage Examples

### Enable AI for all integrations
```bash
curl -X PUT http://localhost:8080/api/ai/settings \
  -H "Content-Type: application/json" \
  -d '{"allow_ai": true, "blacklist": []}'
```

### Disable AI for specific integrations
```bash
curl -X PUT http://localhost:8080/api/ai/settings \
  -H "Content-Type: application/json" \
  -d '{"allow_ai": true, "blacklist": ["github", "slack"]}'
```

### Disable AI completely
```bash
curl -X PUT http://localhost:8080/api/ai/settings \
  -H "Content-Type: application/json" \
  -d '{"allow_ai": false}'
```

## Testing

A test script is available at `scripts/test-ai-settings.sh` that demonstrates all the API endpoints.

## Integration with AI Features

The AI settings should be checked before any AI processing occurs:

1. Check `allow_ai` flag - if false, skip all AI processing
2. Check `blacklist` - if the current integration type is in the blacklist, skip AI processing for that integration

Example implementation:
```go
func shouldProcessWithAI(integrationType string) bool {
    settings, err := store.GetAISettings()
    if err != nil {
        return false // Default to no AI on error
    }
    
    if !settings.AllowAI {
        return false
    }
    
    for _, blacklisted := range settings.Blacklist {
        if blacklisted == integrationType {
            return false
        }
    }
    
    return true
}
```

## Swagger Documentation

The API endpoints are documented in Swagger and available at `/swagger/index.html` when the server is running.

