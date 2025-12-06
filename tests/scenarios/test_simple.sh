#!/bin/bash
set -e

echo "=== Simple Scenario Test ==="

# Build
go build -o staticpub

# Setup minimal environment
export GIT_REPO_URL="/tmp/test-repo"
export INDIEAUTH_TOKEN_ENDPOINT="http://localhost:9999/token"
export SITE_URL="https://test.example.com"
export PORT="9876"

# Start server
./staticpub &
SERVER_PID=$!
sleep 2

echo "Server started (PID: $SERVER_PID)"

# Test endpoint
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST http://localhost:9876/micropub \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "h=entry" \
  -d "name=Test Article")

echo "HTTP Response Code: $HTTP_CODE"

# Cleanup
kill $SERVER_PID
rm staticpub

if [ "$HTTP_CODE" = "404" ]; then
    echo "✓ Scenario behaves as expected: 404 (no routes implemented yet)"
    echo "✗ EXPECTED FAILURE: Need to implement tasks 2-8"
    exit 1
elif [ "$HTTP_CODE" = "201" ]; then
    echo "✓ Scenario PASSED: Routes are working!"
    exit 0
else
    echo "✗ Unexpected HTTP code: $HTTP_CODE"
    exit 1
fi
