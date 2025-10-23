#!/bin/bash

# Test script for AI Settings API endpoints
# Make sure the server is running on localhost:8080

BASE_URL="http://localhost:8080/api"

echo "Testing AI Settings API endpoints..."
echo "=================================="

# Test 1: Get current AI settings
echo "1. Getting current AI settings..."
curl -s -X GET "$BASE_URL/ai/settings" | jq '.'
echo ""

# Test 2: Update AI settings - disable AI and add blacklist
echo "2. Updating AI settings (disable AI, add blacklist)..."
curl -s -X PUT "$BASE_URL/ai/settings" \
  -H "Content-Type: application/json" \
  -d '{
    "allow_ai": false,
    "blacklist": ["github", "slack", "jira"]
  }' | jq '.'
echo ""

# Test 3: Get updated AI settings
echo "3. Getting updated AI settings..."
curl -s -X GET "$BASE_URL/ai/settings" | jq '.'
echo ""

# Test 4: Update only the allow_ai field
echo "4. Updating only allow_ai field..."
curl -s -X PUT "$BASE_URL/ai/settings" \
  -H "Content-Type: application/json" \
  -d '{
    "allow_ai": true
  }' | jq '.'
echo ""

# Test 5: Get final AI settings
echo "5. Getting final AI settings..."
curl -s -X GET "$BASE_URL/ai/settings" | jq '.'
echo ""

echo "AI Settings API test completed!"

