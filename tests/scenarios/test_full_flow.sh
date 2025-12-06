#!/bin/bash
# End-to-end test for IndieAuth provider flow

set -e

echo "=== IndieAuth Provider End-to-End Test ==="

# Cleanup function
cleanup() {
    echo "5. Cleanup..."
    if [ ! -z "$SERVER_PID" ]; then
        kill $SERVER_PID 2>/dev/null || true
    fi
    rm -f .scratch/staticpub
    rm -f test_staticpub.db
}

# Set trap to cleanup on exit
trap cleanup EXIT

# 0. Set up test environment variables
echo "0. Setting up test configuration..."
export GITHUB_CLIENT_ID="test_client_id"
export GITHUB_CLIENT_SECRET="test_client_secret"
export JWT_SECRET="test-jwt-secret-key-for-testing"
export ENCRYPTION_KEY="12345678901234567890123456789012"
export SESSION_SECRET="test-session-secret-key"
export SERVICE_URL="http://localhost:19730"
export PORT="19730"
export DATABASE_PATH="./test_staticpub.db"

# 1. Build server
echo "1. Building server..."
go build -o .scratch/staticpub main.go

# 2. Start server in background
echo "2. Starting server..."
.scratch/staticpub &
SERVER_PID=$!
sleep 3

# Check if server is running
if ! kill -0 $SERVER_PID 2>/dev/null; then
    echo "FAIL: Server failed to start"
    exit 1
fi

# 3. Test landing page
echo "3. Testing landing page..."
if ! curl -s http://localhost:19730/ | grep -q "Connect with GitHub"; then
    echo "FAIL: Landing page missing GitHub button"
    exit 1
fi
echo "   ✓ Landing page OK"

# 4. Create test user directly in database
echo "4. Creating test user..."
sqlite3 test_staticpub.db "INSERT INTO users (github_id, github_username, github_token_encrypted, created_at, updated_at) VALUES (123, 'testuser', 'fake-encrypted-token', datetime('now'), datetime('now'));"

# 5. Test discovery endpoint
echo "5. Testing discovery endpoint..."
DISCOVERY_HTML=$(curl -s http://localhost:19730/@testuser)
if ! echo "$DISCOVERY_HTML" | grep -q 'rel="authorization_endpoint"'; then
    echo "FAIL: Discovery endpoint missing authorization_endpoint meta tag"
    exit 1
fi
if ! echo "$DISCOVERY_HTML" | grep -q 'rel="token_endpoint"'; then
    echo "FAIL: Discovery endpoint missing token_endpoint meta tag"
    exit 1
fi
if ! echo "$DISCOVERY_HTML" | grep -q 'rel="micropub"'; then
    echo "FAIL: Discovery endpoint missing micropub meta tag"
    exit 1
fi
echo "   ✓ Discovery endpoint OK"

# 6. Test IndieAuth authorization endpoint exists
echo "6. Testing IndieAuth endpoints..."
AUTH_STATUS=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:19730/auth/authorize)
if [[ "$AUTH_STATUS" != "302" && "$AUTH_STATUS" != "400" ]]; then
    echo "FAIL: Authorization endpoint returned unexpected status: $AUTH_STATUS"
    exit 1
fi
echo "   ✓ Authorization endpoint responding"

# 7. Test token endpoint exists
TOKEN_STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X POST http://localhost:19730/auth/token)
if [[ "$TOKEN_STATUS" != "400" && "$TOKEN_STATUS" != "405" ]]; then
    echo "FAIL: Token endpoint returned unexpected status: $TOKEN_STATUS"
    exit 1
fi
echo "   ✓ Token endpoint responding"

# 8. Test health endpoint
echo "7. Testing health endpoint..."
if ! curl -s http://localhost:19730/health | grep -q "OK"; then
    echo "FAIL: Health endpoint not responding"
    exit 1
fi
echo "   ✓ Health endpoint OK"

# 9. Test micropub endpoint requires auth
echo "8. Testing micropub auth requirement..."
MICROPUB_STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X POST http://localhost:19730/micropub)
if [ "$MICROPUB_STATUS" != "401" ]; then
    echo "FAIL: Micropub should require auth, got status: $MICROPUB_STATUS"
    exit 1
fi
echo "   ✓ Micropub requires authentication"

echo ""
echo "✓ All tests passed!"
