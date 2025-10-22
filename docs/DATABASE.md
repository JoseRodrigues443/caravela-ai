# Database Viewer Guide

This guide shows you how to view and explore the Caravela AI SQLite database.

## Quick Start

After running the demo, you can view the database using several methods:

### Method 1: sqlite-web (Web Browser - Recommended)

**What is it?** A web-based SQLite browser that opens in your browser, similar to Prisma Studio.

**Installation:**

```bash
# Using pipx (recommended for isolated installs)
brew install pipx
pipx install sqlite-web

# Using pip with --user flag
pip install --user sqlite-web

# Using uvx (no installation required)
uvx sqlite-web demo.db
```

**Usage:**

```bash
# With Makefile
make db-view

# Or directly
sqlite-web demo.db
```

This will open http://localhost:8765 in your browser showing:
- All tables with row counts
- Query editor with syntax highlighting
- Table browsing and editing
- Export capabilities

### Method 2: DB Browser for SQLite (GUI Application)

**What is it?** A visual, desktop application for creating, designing, and editing SQLite databases.

**Installation:**

```bash
brew install --cask db-browser-for-sqlite
```

**Usage:**

```bash
# Open the application, then open demo.db
open -a "DB Browser for SQLite" demo.db
```

Features:
- Visual table designer
- SQL query builder
- Import/Export data
- Database schema viewer

### Method 3: SQLite CLI (Command Line)

**What is it?** Built-in SQLite command-line tool.

**Usage:**

```bash
# Enter SQLite shell
sqlite3 demo.db

# Useful commands once inside:
.tables              # List all tables
.schema services     # Show table schema
SELECT * FROM services;  # Query data
.mode column         # Format output as columns
.headers on          # Show column headers
.exit                # Exit
```

### Method 4: litecli (Enhanced CLI)

**What is it?** A command-line client for SQLite with auto-completion and syntax highlighting.

**Installation:**

```bash
pipx install litecli
```

**Usage:**

```bash
litecli demo.db
```

## Database Schema

The demo creates the following tables:

### Services Table
```sql
CREATE TABLE services (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    type TEXT NOT NULL,              -- github, slack, jira, etc.
    name TEXT NOT NULL,
    description TEXT,
    endpoint TEXT NOT NULL,
    active BOOLEAN DEFAULT TRUE,
    config BLOB,                     -- JSON configuration
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

### Credentials Table
```sql
CREATE TABLE credentials (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    service_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    secret_data BLOB NOT NULL,       -- Encrypted credentials
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    FOREIGN KEY (service_id) REFERENCES services(id)
);
```

### Integration Data Tables
- `integration_users` - Users from various integrations
- `issues` - Issues from GitHub, Jira, etc.
- `pull_requests` - Pull/merge requests
- `work_items` - Work items (tasks, stories, etc.)
- `notifications` - Notifications from all sources
- `messages` - Messages from Slack, etc.
- `channels` - Channels/rooms
- `comments` - Comments on issues/PRs
- `attachments` - File attachments
- `reactions` - Reactions to messages

## Example Queries

### View All Registered Services

```sql
SELECT 
    id,
    name,
    type,
    active,
    endpoint,
    datetime(created_at) as created
FROM services
ORDER BY created_at DESC;
```

### Count Data by Source

```sql
SELECT 
    source,
    COUNT(*) as count
FROM issues
GROUP BY source;
```

### Recent Notifications

```sql
SELECT 
    type,
    title,
    content,
    source,
    datetime(created_at) as created
FROM notifications
ORDER BY created_at DESC
LIMIT 10;
```

### Services with Credentials

```sql
SELECT 
    s.name as service_name,
    s.type,
    COUNT(c.id) as credential_count
FROM services s
LEFT JOIN credentials c ON s.id = c.service_id
GROUP BY s.id;
```

## Tips

1. **After Demo**: Run `make db-view` to see the registered services
2. **Watch Mode**: `sqlite-web` auto-refreshes when data changes
3. **Query History**: Most tools save your query history
4. **Export**: Use sqlite-web or DB Browser to export data as CSV/JSON

## Troubleshooting

### Port Already in Use

If port 8080 is busy:

```bash
sqlite-web --port 8081 demo.db
```

### Permission Denied

Make sure the database file is readable:

```bash
chmod 644 demo.db
```

### Database Locked

Close other connections to the database before opening in a tool.

## Comparison

| Tool | Type | Best For | Install |
|------|------|----------|---------|
| sqlite-web | Web | Quick viewing, queries | pipx/uvx |
| DB Browser | GUI | Visual editing, complex queries | brew cask |
| SQLite CLI | CLI | Scripts, automation | Built-in |
| litecli | CLI | Interactive queries | pipx |

## Resources

- [sqlite-web GitHub](https://github.com/coleifer/sqlite-web)
- [DB Browser for SQLite](https://sqlitebrowser.org/)
- [SQLite Documentation](https://sqlite.org/docs.html)
- [litecli](https://litecli.com/)

