#!/bin/bash

# Caravela AI Demo Script
# This script demonstrates the dry-run functionality and service registration

set -e  # Exit on error

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to log commands
log_cmd() {
    echo -e "${BLUE}[CMD]${NC} $1"
}

# Function to log info
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

# Function to log section headers
log_section() {
    echo ""
    echo -e "${YELLOW}================================${NC}"
    echo -e "${YELLOW}$1${NC}"
    echo -e "${YELLOW}================================${NC}"
}

# Start demo
echo ""
log_section "Caravela AI Demo - Dry Run Mode"
echo ""

# Step 1: Clean previous build and database
log_section "Step 1: Clean Previous Build"
log_cmd "rm -f bin/caravela-ai"
rm -f bin/caravela-ai

log_cmd "rm -f demo.db"
rm -f demo.db

log_info "✓ Cleaned previous build and database"

# Step 2: Build the CLI
log_section "Step 2: Build Caravela AI CLI"
log_cmd "go build -o bin/caravela-ai ."
go build -o bin/caravela-ai .

log_info "✓ Build successful: bin/caravela-ai"

# Step 3: Set environment variables
log_section "Step 3: Set Environment Variables"
export CARAVELA_DB_PATH="demo.db"
export CARAVELA_MASTER_PASSWORD="demo-password-123"

log_cmd "export CARAVELA_DB_PATH='demo.db'"
log_info "Database path: demo.db"

log_cmd "export CARAVELA_MASTER_PASSWORD='demo-password-123'"
log_info "Master password: (hidden for security)"

# Step 4: Register a GitHub service
log_section "Step 4: Register GitHub Service"
log_cmd "./bin/caravela-ai register \\"
echo "  --name 'Demo GitHub' \\"
echo "  --type github \\"
echo "  --config '{\"token\":\"demo-token\",\"username\":\"demouser\",\"repositories\":[\"demo/repo1\",\"demo/repo2\"]}' \\"
echo "  --active"

./bin/caravela-ai register \
  --name "Demo GitHub" \
  --type github \
  --config '{"token":"demo-token","username":"demouser","repositories":["demo/repo1","demo/repo2"]}' \
  --active

echo ""
log_info "✓ GitHub service registered successfully"

# Step 5: Register a Slack service
log_section "Step 5: Register Slack Service"
log_cmd "./bin/caravela-ai register \\"
echo "  --name 'Demo Slack' \\"
echo "  --type slack \\"
echo "  --config '{\"token\":\"demo-slack-token\",\"botToken\":\"demo-bot-token\",\"userID\":\"U123456\"}' \\"
echo "  --active"

./bin/caravela-ai register \
  --name "Demo Slack" \
  --type slack \
  --config '{"token":"demo-slack-token","botToken":"demo-bot-token","userID":"U123456","user_id":"U123456"}' \
  --active

echo ""
log_info "✓ Slack service registered successfully"

# Step 6: Register a Jira service
log_section "Step 6: Register Jira Service"
log_cmd "./bin/caravela-ai register \\"
echo "  --name 'Demo Jira' \\"
echo "  --type jira \\"
echo "  --config '{\"baseURL\":\"https://demo.atlassian.net\",\"username\":\"demo@example.com\",\"apiToken\":\"demo-api-token\",\"projectKeys\":[\"DEMO\",\"TEST\"]}' \\"
echo "  --active"

./bin/caravela-ai register \
  --name "Demo Jira" \
  --type jira \
  --config '{"baseURL":"https://demo.atlassian.net","username":"demo@example.com","apiToken":"demo-api-token","projectKeys":["DEMO","TEST"]}' \
  --active

echo ""
log_info "✓ Jira service registered successfully"

# Step 7: Run pipeline in dry-run mode
log_section "Step 7: Run Pipeline in Dry-Run Mode"
log_info "This will test all integrations with fake data (no real API calls)"
echo ""
log_cmd "./bin/caravela-ai run --dry-run --timeout 60"

./bin/caravela-ai run --dry-run --timeout 60

echo ""
log_info "✓ Dry-run completed successfully"

# Give the database a moment to close connections
sleep 1

# Step 8: Query and Display Collected Data
log_section "Step 8: Verify Registered Services"
log_info "Querying services from the database..."
echo ""
log_cmd "sqlite3 demo.db \"SELECT id, name, type, active FROM services;\""
echo ""
sqlite3 demo.db "SELECT 'ID: ' || id || ' | Name: ' || name || ' | Type: ' || type || ' | Active: ' || CASE WHEN active = 1 THEN 'Yes' ELSE 'No' END as service FROM services;"
echo ""

log_section "Step 9: Verify Collected Data"
log_info "Querying collected fake data from the database..."
echo ""
log_cmd "sqlite3 demo.db \"SELECT COUNT(*) FROM issues, pull_requests, etc...\""
echo ""
echo "Data Collection Summary:"
echo "------------------------"
sqlite3 demo.db "SELECT 
    (SELECT COUNT(*) FROM issues) as issues,
    (SELECT COUNT(*) FROM pull_requests) as pull_requests,
    (SELECT COUNT(*) FROM integration_users) as users,
    (SELECT COUNT(*) FROM notifications) as notifications,
    (SELECT COUNT(*) FROM messages) as messages,
    (SELECT COUNT(*) FROM channels) as channels,
    (SELECT COUNT(*) FROM work_items) as work_items,
    (SELECT COUNT(*) FROM reactions) as reactions;" | awk -F'|' '{print "  • Issues: " $1 "\n  • Pull Requests: " $2 "\n  • Users: " $3 "\n  • Notifications: " $4 "\n  • Messages: " $5 "\n  • Channels: " $6 "\n  • Work Items: " $7 "\n  • Reactions: " $8}'
echo ""

log_info "Sample Data from Database:"
echo ""
echo "Latest Issues:"
sqlite3 demo.db "SELECT '  - ' || title || ' (' || status || ')' FROM issues LIMIT 3;"
echo ""
echo "Latest Pull Requests:"
sqlite3 demo.db "SELECT '  - ' || title || ' (' || status || ')' FROM pull_requests LIMIT 3;"
echo ""
echo "Latest Messages:"
sqlite3 demo.db "SELECT '  - ' || SUBSTR(content, 1, 50) || '...' FROM messages LIMIT 3;"
echo ""

# Step 11: Show summary
log_section "Demo Summary"
echo ""
echo "The demo has completed successfully! Here's what happened:"
echo ""
echo "1. ✓ Built the Caravela AI CLI"
echo "2. ✓ Registered 3 services (GitHub, Slack, Jira)"
echo "3. ✓ Ran pipelines in dry-run mode with fake data"
echo "4. ✓ Verified services were registered in the database"
echo "5. ✓ Verified fake data was collected and stored"
echo ""
echo "Key features demonstrated:"
echo "  • Service registration via CLI"
echo "  • Dry-run mode with fake data generation"
echo "  • Multiple integration support"
echo "  • Data persistence to SQLite database"
echo ""
echo "Database location: demo.db"
echo ""
log_info "To run with real API calls, use: ./bin/caravela-ai run"
log_info "To register more services, use: ./bin/caravela-ai register --help"
log_info "To view the database, use: sqlite3 demo.db"
echo ""

# Step 12: Show version
log_section "Version Information"
log_cmd "./bin/caravela-ai version"
./bin/caravela-ai version
echo ""

log_section "Demo Complete!"
echo ""

