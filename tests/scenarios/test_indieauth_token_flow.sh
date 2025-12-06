#!/bin/bash
# Scenario Test: IndieAuth Authorization and Token Flow
# Tests complete IndieAuth flow: authorization code → access token → refresh token

set -e

echo "=== Scenario Test: IndieAuth Authorization and Token Flow ==="

# Setup
WORKDIR=".scratch/test-indieauth-token"
rm -rf "$WORKDIR"
mkdir -p "$WORKDIR"

DB_PATH="$WORKDIR/test.db"
PORT="19733"

echo "✓ Test setup complete"

# Build server
echo "Building server..."
go build -o "$WORKDIR/staticpub" .
echo "✓ Server built"

# Start server
echo "Starting staticpub server..."
GITHUB_CLIENT_ID="test_client" \
GITHUB_CLIENT_SECRET="test_secret" \
JWT_SECRET="test-jwt-secret-32-bytes-long!" \
ENCRYPTION_KEY="12345678901234567890123456789012" \
SESSION_SECRET="test-session-secret-also-long" \
SERVICE_URL="http://localhost:$PORT" \
PORT="$PORT" \
DATABASE_PATH="$DB_PATH" \
"$WORKDIR/staticpub" > "$WORKDIR/server.log" 2>&1 &
SERVER_PID=$!
sleep 2
echo "✓ staticpub server started (PID: $SERVER_PID)"

# Cleanup function
cleanup() {
	echo "Cleaning up..."
	kill $SERVER_PID 2>/dev/null || true
	rm -rf "$WORKDIR"
	echo "✓ Cleanup complete"
}
trap cleanup EXIT

# Create test user and site programmatically
echo ""
echo "Test 1: Create test user and site in database"
cat > "$WORKDIR/setup_test_data.go" <<'SETUPEOF'
package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
	"github.com/harper/staticpub/internal/models"
)

func main() {
	db, err := sql.Open("sqlite3", os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open DB: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	encryptionKey := []byte("12345678901234567890123456789012")

	// Create user
	user := &models.User{
		GitHubID:           12345,
		GitHubUsername:     "testuser",
		GitHubToken:        "test_access_token",
		GitHubRefreshToken: "test_refresh_token",
	}
	err = user.Create(db, encryptionKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create user: %v\n", err)
		os.Exit(1)
	}

	// Create site
	site := &models.Site{
		UserID:     user.ID,
		SiteURL:    "https://testblog.com",
		RepoURL:    "https://github.com/testuser/blog",
		RepoBranch: "main",
		Config: map[string]string{
			"generator_type": "hugo",
			"section_article": "posts",
		},
	}
	err = site.Create(db)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create site: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Created user (ID: %d) and site (ID: %d)\n", user.ID, site.ID)
}
SETUPEOF

go run "$WORKDIR/setup_test_data.go" "$DB_PATH"

# Test 2: Generate and validate JWT access token
echo ""
echo "Test 2: Generate and validate JWT access token"
cat > "$WORKDIR/test_jwt.go" <<'JWTEOF'
package main

import (
	"fmt"
	"os"

	"github.com/harper/staticpub/internal/auth"
)

func main() {
	jwtSecret := []byte("test-jwt-secret-32-bytes-long!")

	// Generate access token for user ID 1, site ID 1
	token, err := auth.GenerateAccessToken(1, 1, "create update delete media", jwtSecret)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to generate token: %v\n", err)
		os.Exit(1)
	}

	// Validate the token
	claims, err := auth.ValidateAccessToken(token, jwtSecret)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to validate token: %v\n", err)
		os.Exit(1)
	}

	if claims.UserID != 1 || claims.SiteID != 1 {
		fmt.Fprintf(os.Stderr, "Claims mismatch: got user=%d site=%d\n", claims.UserID, claims.SiteID)
		os.Exit(1)
	}

	fmt.Println("✓ JWT token generated and validated successfully")
	fmt.Printf("Access token: %s\n", token)

	// Write token to file for next tests
	os.WriteFile(os.Args[1], []byte(token), 0644)
}
JWTEOF

go run "$WORKDIR/test_jwt.go" "$WORKDIR/token.txt"
ACCESS_TOKEN=$(cat "$WORKDIR/token.txt")

# Test 3: Token endpoint - exchange authorization code for access token
echo ""
echo "Test 3: Token endpoint - exchange authorization code"

# First generate an authorization code (which is also a JWT)
AUTH_CODE=$(go run "$WORKDIR/test_jwt.go" "$WORKDIR/auth_code.txt" && cat "$WORKDIR/auth_code.txt")

# Exchange the code for tokens
RESPONSE=$(curl -s -X POST "http://localhost:$PORT/auth/token" \
	-H "Content-Type: application/x-www-form-urlencoded" \
	-d "grant_type=authorization_code&code=$AUTH_CODE&client_id=https://testclient.example&redirect_uri=https://testclient.example/callback")

echo "Token response: $RESPONSE"

# Check if response contains access_token
if echo "$RESPONSE" | grep -q '"access_token"'; then
	echo "✓ Token endpoint returned access token"
else
	echo "✗ FAIL: Token endpoint didn't return access token"
	echo "Response: $RESPONSE"
	exit 1
fi

# Extract access and refresh tokens
NEW_ACCESS_TOKEN=$(echo "$RESPONSE" | grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)
REFRESH_TOKEN=$(echo "$RESPONSE" | grep -o '"refresh_token":"[^"]*"' | cut -d'"' -f4)

echo "✓ Received access_token and refresh_token"

# Test 4: Refresh token flow
echo ""
echo "Test 4: Token refresh flow"

# Wait a moment to ensure we can refresh
sleep 1

REFRESH_RESPONSE=$(curl -s -X POST "http://localhost:$PORT/auth/token" \
	-H "Content-Type: application/x-www-form-urlencoded" \
	-d "grant_type=refresh_token&refresh_token=$REFRESH_TOKEN")

echo "Refresh response: $REFRESH_RESPONSE"

if echo "$REFRESH_RESPONSE" | grep -q '"access_token"'; then
	echo "✓ Token refresh successful"
else
	echo "✗ FAIL: Token refresh failed"
	echo "Response: $REFRESH_RESPONSE"
	exit 1
fi

# Test 5: Validate tokens have correct claims
echo ""
echo "Test 5: Validate access token claims"
cat > "$WORKDIR/validate_claims.go" <<'VALIDATEEOF'
package main

import (
	"fmt"
	"os"

	"github.com/harper/staticpub/internal/auth"
)

func main() {
	token := os.Args[1]
	jwtSecret := []byte("test-jwt-secret-32-bytes-long!")

	claims, err := auth.ValidateAccessToken(token, jwtSecret)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to validate: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Token valid - UserID: %d, SiteID: %d, Scope: %s\n", claims.UserID, claims.SiteID, claims.Scope)

	if claims.UserID != 1 {
		fmt.Fprintf(os.Stderr, "Expected UserID=1, got %d\n", claims.UserID)
		os.Exit(1)
	}

	if claims.SiteID != 1 {
		fmt.Fprintf(os.Stderr, "Expected SiteID=1, got %d\n", claims.SiteID)
		os.Exit(1)
	}
}
VALIDATEEOF

go run "$WORKDIR/validate_claims.go" "$NEW_ACCESS_TOKEN"

echo ""
echo "=== All IndieAuth and Token Flow Tests Passed ==="
