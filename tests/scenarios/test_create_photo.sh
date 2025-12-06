#!/bin/bash
# ABOUTME: End-to-end scenario testing photo post creation via micropub
# ABOUTME: Uses REAL git repo, REAL HTTP server, validates complete flow for photo posts
set -e

echo "=== Scenario: Create Photo Post via Micropub ==="

# Save project root
PROJECT_ROOT=$(pwd)

# Setup - Create temporary git repo
TEST_REPO=$(mktemp -d)/test-blog
mkdir -p "$TEST_REPO"
cd "$TEST_REPO"
git init
git config user.name "Test User"
git config user.email "test@example.com"

# Create initial Hugo structure
mkdir -p content/photos
echo "# Test Blog" > README.md
git add README.md
git commit -m "Initial commit"

echo "✓ Test git repo created at $TEST_REPO"

# Build and start server in background
cd "$PROJECT_ROOT"
go build -o staticpub
export GIT_REPO_URL="$TEST_REPO"
export GIT_BRANCH="main"
export GIT_AUTHOR_NAME="Micropub Server"
export GIT_AUTHOR_EMAIL="micropub@test.com"
export INDIEAUTH_TOKEN_ENDPOINT="http://localhost:9999/token"  # Mock for now
export SITE_URL="https://test.example.com"
export PORT="9876"

./staticpub &
SERVER_PID=$!
sleep 2

echo "✓ Server started on port 9876 (PID: $SERVER_PID)"

# Exercise - Create photo post via micropub (form-encoded)
# Photo posts have a photo property
RESPONSE=$(curl -s -i -X POST http://localhost:9876/micropub \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "h=entry" \
  -d "content=Beautiful sunset from my backyard today." \
  -d "photo[]=https://example.com/photos/sunset.jpg" \
  -d "category[]=photography" \
  -d "category[]=sunset")

HTTP_CODE=$(echo "$RESPONSE" | head -n1 | cut -d' ' -f2)
LOCATION=$(echo "$RESPONSE" | grep -i "^Location:" | cut -d' ' -f2 | tr -d '\r')

# Verify - Check HTTP 201 Created
if [ "$HTTP_CODE" != "201" ]; then
    echo "✗ Expected HTTP 201, got $HTTP_CODE"
    echo "Response: $RESPONSE"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Server returned HTTP 201 Created"

# Verify - Check Location header contains URL
if [ -z "$LOCATION" ]; then
    echo "✗ No Location header in response"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Location header: $LOCATION"

# Verify - Location should contain "photos" section
if ! echo "$LOCATION" | grep -q "/photos/"; then
    echo "✗ Location should contain /photos/ but got: $LOCATION"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Location contains /photos/ section"

# Verify - Check git commit was created
cd "$TEST_REPO"
COMMIT_COUNT=$(git log --oneline | wc -l | tr -d ' ')
if [ "$COMMIT_COUNT" != "2" ]; then
    echo "✗ Expected 2 commits, found $COMMIT_COUNT"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Git commit created"

# Verify - Check post file exists in photos section
POST_FILE=$(find content/photos -name "index.md" 2>/dev/null | head -n1)
if [ -z "$POST_FILE" ]; then
    echo "✗ No index.md found in content/photos"
    echo "Contents of content/:"
    ls -R content/
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Post file created in photos: $POST_FILE"

# Verify - Should have images field in frontmatter with photo URL
if ! grep -q "images:" "$POST_FILE"; then
    echo "✗ Photo post should have images field in frontmatter"
    cat "$POST_FILE"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Images field found in frontmatter"

# Verify - Photo URL should be in frontmatter
if ! grep -q "sunset.jpg" "$POST_FILE"; then
    echo "✗ Photo URL not found in frontmatter"
    cat "$POST_FILE"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Photo URL validated in frontmatter"

# Verify - Tags should be present
if ! grep -q "photography" "$POST_FILE"; then
    echo "✗ Tags not found in frontmatter"
    cat "$POST_FILE"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Tags validated"

# Verify - Content should be present
if ! grep -q "Beautiful sunset from my backyard" "$POST_FILE"; then
    echo "✗ Content not found in post"
    cat "$POST_FILE"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Post content validated"

# Cleanup
kill $SERVER_PID 2>/dev/null || true
rm -rf "$TEST_REPO"
cd "$PROJECT_ROOT"
rm -f staticpub

echo "✓ Scenario PASSED: Photo post creation works end-to-end"
