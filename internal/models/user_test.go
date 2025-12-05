package models

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/harper/staticpub/internal/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAndGetUser(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test-user.db")
	defer os.Remove(dbPath)

	db, err := database.Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	encryptionKey := []byte("12345678901234567890123456789012")

	user := &User{
		GitHubID:           12345,
		GitHubUsername:     "testuser",
		GitHubToken:        "github_token_123",
		GitHubRefreshToken: "github_refresh_456",
	}

	err = user.Create(db, encryptionKey)
	require.NoError(t, err)
	assert.NotZero(t, user.ID)

	retrieved, err := GetUserByGitHubID(db, 12345, encryptionKey)
	require.NoError(t, err)
	assert.Equal(t, user.GitHubUsername, retrieved.GitHubUsername)
	assert.Equal(t, "github_token_123", retrieved.GitHubToken)
	assert.Equal(t, "github_refresh_456", retrieved.GitHubRefreshToken)
}

func TestGetUserByID(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test-user-byid.db")
	defer os.Remove(dbPath)

	db, err := database.Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	encryptionKey := []byte("12345678901234567890123456789012")

	user := &User{
		GitHubID:           67890,
		GitHubUsername:     "anotheruser",
		GitHubToken:        "github_token_789",
		GitHubRefreshToken: "github_refresh_012",
	}

	err = user.Create(db, encryptionKey)
	require.NoError(t, err)
	assert.NotZero(t, user.ID)

	retrieved, err := GetUserByID(db, user.ID, encryptionKey)
	require.NoError(t, err)
	assert.Equal(t, user.ID, retrieved.ID)
	assert.Equal(t, user.GitHubID, retrieved.GitHubID)
	assert.Equal(t, user.GitHubUsername, retrieved.GitHubUsername)
	assert.Equal(t, "github_token_789", retrieved.GitHubToken)
	assert.Equal(t, "github_refresh_012", retrieved.GitHubRefreshToken)
}

func TestUserWithoutRefreshToken(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test-user-no-refresh.db")
	defer os.Remove(dbPath)

	db, err := database.Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	encryptionKey := []byte("12345678901234567890123456789012")

	user := &User{
		GitHubID:       11111,
		GitHubUsername: "norefreshuser",
		GitHubToken:    "github_token_only",
		// GitHubRefreshToken is intentionally empty
	}

	err = user.Create(db, encryptionKey)
	require.NoError(t, err)
	assert.NotZero(t, user.ID)

	retrieved, err := GetUserByID(db, user.ID, encryptionKey)
	require.NoError(t, err)
	assert.Equal(t, user.GitHubUsername, retrieved.GitHubUsername)
	assert.Equal(t, "github_token_only", retrieved.GitHubToken)
	assert.Empty(t, retrieved.GitHubRefreshToken)
}

func TestUserWithoutRefreshTokenGetByGitHubID(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test-user-no-refresh-githubid.db")
	defer os.Remove(dbPath)

	db, err := database.Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	encryptionKey := []byte("12345678901234567890123456789012")

	user := &User{
		GitHubID:       22222,
		GitHubUsername: "norefreshuser2",
		GitHubToken:    "github_token_only2",
		// GitHubRefreshToken is intentionally empty
	}

	err = user.Create(db, encryptionKey)
	require.NoError(t, err)
	assert.NotZero(t, user.ID)

	retrieved, err := GetUserByGitHubID(db, 22222, encryptionKey)
	require.NoError(t, err)
	assert.Equal(t, user.GitHubUsername, retrieved.GitHubUsername)
	assert.Equal(t, "github_token_only2", retrieved.GitHubToken)
	assert.Empty(t, retrieved.GitHubRefreshToken)
}
