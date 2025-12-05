package models

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/harper/staticpub/internal/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRefreshTokenCreate(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test-token.db")
	defer os.Remove(dbPath)

	db, err := database.Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	encryptionKey := []byte("12345678901234567890123456789012")

	user := &User{
		GitHubID:       12345,
		GitHubUsername: "testuser",
		GitHubToken:    "token123",
	}
	err = user.Create(db, encryptionKey)
	require.NoError(t, err)

	site := &Site{
		UserID:     user.ID,
		SiteURL:    "https://example.com",
		RepoURL:    "https://github.com/test/repo",
		RepoBranch: "main",
	}
	err = site.Create(db)
	require.NoError(t, err)

	token := &RefreshToken{
		UserID:    user.ID,
		SiteID:    site.ID,
		Scope:     "create update delete",
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}

	plainToken := "secret_refresh_token_123"
	err = token.Create(db, plainToken)
	require.NoError(t, err)
	assert.NotZero(t, token.ID)
	assert.NotEmpty(t, token.TokenHash)
	assert.NotEqual(t, plainToken, token.TokenHash)
}

func TestGetRefreshTokenByHash(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test-get-token.db")
	defer os.Remove(dbPath)

	db, err := database.Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	encryptionKey := []byte("12345678901234567890123456789012")

	user := &User{
		GitHubID:       12346,
		GitHubUsername: "testuser2",
		GitHubToken:    "token456",
	}
	err = user.Create(db, encryptionKey)
	require.NoError(t, err)

	site := &Site{
		UserID:     user.ID,
		SiteURL:    "https://blog.example.com",
		RepoURL:    "https://github.com/test/blog",
		RepoBranch: "main",
	}
	err = site.Create(db)
	require.NoError(t, err)

	token := &RefreshToken{
		UserID:    user.ID,
		SiteID:    site.ID,
		Scope:     "create",
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}

	plainToken := "secret_token_456"
	err = token.Create(db, plainToken)
	require.NoError(t, err)

	retrieved, err := GetRefreshTokenByHash(db, plainToken)
	require.NoError(t, err)
	assert.Equal(t, token.ID, retrieved.ID)
	assert.Equal(t, token.UserID, retrieved.UserID)
	assert.Equal(t, token.SiteID, retrieved.SiteID)
	assert.Equal(t, token.TokenHash, retrieved.TokenHash)
	assert.Equal(t, token.Scope, retrieved.Scope)
}

func TestGetRefreshTokenByHashNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test-token-notfound.db")
	defer os.Remove(dbPath)

	db, err := database.Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	_, err = GetRefreshTokenByHash(db, "nonexistent_token")
	require.Error(t, err)
}

func TestDeleteRefreshToken(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test-delete-token.db")
	defer os.Remove(dbPath)

	db, err := database.Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	encryptionKey := []byte("12345678901234567890123456789012")

	user := &User{
		GitHubID:       12347,
		GitHubUsername: "testuser3",
		GitHubToken:    "token789",
	}
	err = user.Create(db, encryptionKey)
	require.NoError(t, err)

	site := &Site{
		UserID:     user.ID,
		SiteURL:    "https://site.example.com",
		RepoURL:    "https://github.com/test/site",
		RepoBranch: "main",
	}
	err = site.Create(db)
	require.NoError(t, err)

	token := &RefreshToken{
		UserID:    user.ID,
		SiteID:    site.ID,
		Scope:     "delete",
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}

	plainToken := "token_to_delete_789"
	err = token.Create(db, plainToken)
	require.NoError(t, err)

	err = DeleteRefreshToken(db, fmt.Sprintf("%d", token.ID))
	require.NoError(t, err)

	_, err = GetRefreshTokenByHash(db, plainToken)
	require.Error(t, err)
}

func TestGetRefreshTokensByUserID(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test-get-tokens.db")
	defer os.Remove(dbPath)

	db, err := database.Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	encryptionKey := []byte("12345678901234567890123456789012")

	user := &User{
		GitHubID:       12348,
		GitHubUsername: "testuser4",
		GitHubToken:    "token101",
	}
	err = user.Create(db, encryptionKey)
	require.NoError(t, err)

	site := &Site{
		UserID:     user.ID,
		SiteURL:    "https://multi.example.com",
		RepoURL:    "https://github.com/test/multi",
		RepoBranch: "main",
	}
	err = site.Create(db)
	require.NoError(t, err)

	token1 := &RefreshToken{
		UserID:    user.ID,
		SiteID:    site.ID,
		Scope:     "create",
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}
	err = token1.Create(db, "token1")
	require.NoError(t, err)

	token2 := &RefreshToken{
		UserID:    user.ID,
		SiteID:    site.ID,
		Scope:     "update",
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
	}
	err = token2.Create(db, "token2")
	require.NoError(t, err)

	tokens, err := GetRefreshTokensByUserID(db, user.ID)
	require.NoError(t, err)
	assert.Len(t, tokens, 2)

	// Verify both tokens are present (order may vary due to same timestamp)
	scopes := []string{tokens[0].Scope, tokens[1].Scope}
	assert.Contains(t, scopes, "create")
	assert.Contains(t, scopes, "update")
}

func TestGetRefreshTokensByUserIDEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test-empty-tokens.db")
	defer os.Remove(dbPath)

	db, err := database.Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	tokens, err := GetRefreshTokensByUserID(db, 99999)
	require.NoError(t, err)
	assert.Empty(t, tokens)
}

func TestRefreshTokenHashConsistency(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test-hash-consistency.db")
	defer os.Remove(dbPath)

	db, err := database.Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	encryptionKey := []byte("12345678901234567890123456789012")

	user := &User{
		GitHubID:       12349,
		GitHubUsername: "testuser5",
		GitHubToken:    "token202",
	}
	err = user.Create(db, encryptionKey)
	require.NoError(t, err)

	site := &Site{
		UserID:     user.ID,
		SiteURL:    "https://hash.example.com",
		RepoURL:    "https://github.com/test/hash",
		RepoBranch: "main",
	}
	err = site.Create(db)
	require.NoError(t, err)

	plainToken := "consistent_token_999"

	token1 := &RefreshToken{
		UserID:    user.ID,
		SiteID:    site.ID,
		Scope:     "create",
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}
	err = token1.Create(db, plainToken)
	require.NoError(t, err)

	retrieved, err := GetRefreshTokenByHash(db, plainToken)
	require.NoError(t, err)
	assert.Equal(t, token1.TokenHash, retrieved.TokenHash)
}
