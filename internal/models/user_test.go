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
}
