#!/bin/bash
# Test all Caravela AI REST API endpoints

BASE_URL="${API_BASE_URL:-http://localhost:8765}"
PASSED=0
FAILED=0

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "=============================="
echo "Caravela AI REST API Test Suite"
echo "=============================="
echo "Base URL: $BASE_URL"
echo ""

# Check if jq is installed
if ! command -v jq &> /dev/null; then
    echo -e "${YELLOW}Warning: jq is not installed. Install it for better output: brew install jq${NC}"
    echo ""
fi

# Test function
test_endpoint() {
    local name=$1
    local endpoint=$2
    local expected_status=${3:-200}
    
    echo -n "Testing $name... "
    
    response=$(curl -s -w "\n%{http_code}" "$BASE_URL$endpoint")
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" -eq "$expected_status" ]; then
        echo -e "${GREEN}✓ PASS${NC} (HTTP $http_code)"
        ((PASSED++))
        
        # Show response if jq is available
        if command -v jq &> /dev/null && [ "$http_code" -eq 200 ]; then
            echo "$body" | jq -C '.' 2>/dev/null | head -20
            echo ""
        fi
    else
        echo -e "${RED}✗ FAIL${NC} (Expected HTTP $expected_status, got HTTP $http_code)"
        echo "Response: $body"
        echo ""
        ((FAILED++))
    fi
}

# Run tests
echo "Starting tests..."
echo ""

# Test 1: Health Check
test_endpoint "Health Check" "/api/health"

# Test 2: Statistics
test_endpoint "Statistics" "/api/stats"

# Test 3: Issues (list)
test_endpoint "Issues List" "/api/issues?limit=5"

# Test 4: Issues (pagination)
test_endpoint "Issues Pagination" "/api/issues?limit=2&offset=2"

# Test 5: Pull Requests
test_endpoint "Pull Requests" "/api/pull-requests?limit=5"

# Test 6: Work Items
test_endpoint "Work Items" "/api/work-items?limit=5"

# Test 7: Notifications (all)
test_endpoint "Notifications" "/api/notifications?limit=5"

# Test 8: Notifications (unread only)
test_endpoint "Unread Notifications" "/api/notifications?unread=true&limit=5"

# Test 9: Messages
test_endpoint "Messages" "/api/messages?limit=5"

# Test 10: Messages (filtered by channel)
test_endpoint "Messages by Channel" "/api/messages?channel=general&limit=5"

# Test 11: Channels
test_endpoint "Channels" "/api/channels"

# Test 12: Invalid endpoint (should return 404)
test_endpoint "Invalid Endpoint (404)" "/api/nonexistent" 404

# Summary
echo ""
echo "=============================="
echo "Test Summary"
echo "=============================="
echo -e "Passed: ${GREEN}$PASSED${NC}"
echo -e "Failed: ${RED}$FAILED${NC}"
echo "Total:  $((PASSED + FAILED))"
echo ""

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}✓ All tests passed!${NC}"
    exit 0
else
    echo -e "${RED}✗ Some tests failed${NC}"
    exit 1
fi

