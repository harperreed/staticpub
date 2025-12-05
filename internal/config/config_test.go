// ABOUTME: Tests for configuration loading and validation
// ABOUTME: Covers environment variables and TOML file parsing
package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadFromEnv(t *testing.T) {
	os.Setenv("GIT_REPO_URL", "git@github.com:test/repo.git")
	os.Setenv("GIT_BRANCH", "main")
	os.Setenv("GIT_AUTHOR_NAME", "Test Author")
	os.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	os.Setenv("INDIEAUTH_TOKEN_ENDPOINT", "https://tokens.indieauth.com/token")
	os.Setenv("SITE_URL", "https://test.example.com")
	os.Setenv("PORT", "8080")
	os.Setenv("GENERATOR_TYPE", "hugo")
	os.Setenv("GITHUB_CLIENT_ID", "test_client_id")
	os.Setenv("GITHUB_CLIENT_SECRET", "test_client_secret")
	os.Setenv("JWT_SECRET", "test_jwt_secret")
	os.Setenv("ENCRYPTION_KEY", "12345678901234567890123456789012")
	os.Setenv("SESSION_SECRET", "test_session_secret")
	os.Setenv("SERVICE_URL", "https://test-service.example.com")
	os.Setenv("DATABASE_PATH", "/tmp/test.db")
	defer func() {
		os.Unsetenv("GIT_REPO_URL")
		os.Unsetenv("GIT_BRANCH")
		os.Unsetenv("GIT_AUTHOR_NAME")
		os.Unsetenv("GIT_AUTHOR_EMAIL")
		os.Unsetenv("INDIEAUTH_TOKEN_ENDPOINT")
		os.Unsetenv("SITE_URL")
		os.Unsetenv("PORT")
		os.Unsetenv("GENERATOR_TYPE")
		os.Unsetenv("GITHUB_CLIENT_ID")
		os.Unsetenv("GITHUB_CLIENT_SECRET")
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("ENCRYPTION_KEY")
		os.Unsetenv("SESSION_SECRET")
		os.Unsetenv("SERVICE_URL")
		os.Unsetenv("DATABASE_PATH")
	}()

	cfg, err := Load("")
	require.NoError(t, err)

	assert.Equal(t, "git@github.com:test/repo.git", cfg.RepoURL)
	assert.Equal(t, "main", cfg.Branch)
	assert.Equal(t, "Test Author", cfg.AuthorName)
	assert.Equal(t, "test@example.com", cfg.AuthorEmail)
	assert.Equal(t, "https://tokens.indieauth.com/token", cfg.IndieAuthEndpoint)
	assert.Equal(t, "https://test.example.com", cfg.SiteURL)
	assert.Equal(t, "8080", cfg.Port)
	assert.Equal(t, "hugo", cfg.GeneratorType)
	assert.Equal(t, "test_client_id", cfg.GitHubClientID)
	assert.Equal(t, "test_client_secret", cfg.GitHubClientSecret)
	assert.Equal(t, "test_jwt_secret", cfg.JWTSecret)
	assert.Equal(t, "12345678901234567890123456789012", cfg.EncryptionKey)
	assert.Equal(t, "test_session_secret", cfg.SessionSecret)
	assert.Equal(t, "https://test-service.example.com", cfg.ServiceURL)
	assert.Equal(t, "/tmp/test.db", cfg.DatabasePath)
}

func TestLoadFromFile(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "config.toml")

	configContent := `
repo_url = "git@github.com:file/repo.git"
branch = "develop"
author_name = "File Author"
author_email = "file@example.com"
indieauth_endpoint = "https://auth.example.com/token"
site_url = "https://file.example.com"
port = "9000"
generator_type = "jekyll"
github_client_id = "file_client_id"
github_client_secret = "file_client_secret"
jwt_secret = "file_jwt_secret"
encryption_key = "abcdefghijklmnopqrstuvwxyz123456"
session_secret = "file_session_secret"
service_url = "https://file-service.example.com"
database_path = "/tmp/file.db"

[sections]
article = "posts"
note = "notes"
`
	err := os.WriteFile(configFile, []byte(configContent), 0644)
	require.NoError(t, err)

	cfg, err := Load(configFile)
	require.NoError(t, err)

	assert.Equal(t, "git@github.com:file/repo.git", cfg.RepoURL)
	assert.Equal(t, "develop", cfg.Branch)
	assert.Equal(t, "File Author", cfg.AuthorName)
	assert.Equal(t, "file@example.com", cfg.AuthorEmail)
	assert.Equal(t, "https://auth.example.com/token", cfg.IndieAuthEndpoint)
	assert.Equal(t, "https://file.example.com", cfg.SiteURL)
	assert.Equal(t, "9000", cfg.Port)
	assert.Equal(t, "jekyll", cfg.GeneratorType)
	assert.Equal(t, "file_client_id", cfg.GitHubClientID)
	assert.Equal(t, "file_client_secret", cfg.GitHubClientSecret)
	assert.Equal(t, "file_jwt_secret", cfg.JWTSecret)
	assert.Equal(t, "abcdefghijklmnopqrstuvwxyz123456", cfg.EncryptionKey)
	assert.Equal(t, "file_session_secret", cfg.SessionSecret)
	assert.Equal(t, "https://file-service.example.com", cfg.ServiceURL)
	assert.Equal(t, "/tmp/file.db", cfg.DatabasePath)
	assert.Equal(t, "posts", cfg.Sections["article"])
	assert.Equal(t, "notes", cfg.Sections["note"])
}

func TestValidation(t *testing.T) {
	tests := []struct {
		name        string
		cfg         Config
		expectError bool
	}{
		{
			name: "valid config",
			cfg: Config{
				GitHubClientID:     "test_client_id",
				GitHubClientSecret: "test_client_secret",
				JWTSecret:          "test_jwt_secret",
				EncryptionKey:      "12345678901234567890123456789012",
				SessionSecret:      "test_session_secret",
				ServiceURL:         "https://example.com",
				GeneratorType:      "hugo",
			},
			expectError: false,
		},
		{
			name: "missing github client ID",
			cfg: Config{
				GitHubClientSecret: "test_client_secret",
				JWTSecret:          "test_jwt_secret",
				EncryptionKey:      "12345678901234567890123456789012",
				SessionSecret:      "test_session_secret",
				ServiceURL:         "https://example.com",
			},
			expectError: true,
		},
		{
			name: "missing github client secret",
			cfg: Config{
				GitHubClientID: "test_client_id",
				JWTSecret:      "test_jwt_secret",
				EncryptionKey:  "12345678901234567890123456789012",
				SessionSecret:  "test_session_secret",
				ServiceURL:     "https://example.com",
			},
			expectError: true,
		},
		{
			name: "missing JWT secret",
			cfg: Config{
				GitHubClientID:     "test_client_id",
				GitHubClientSecret: "test_client_secret",
				EncryptionKey:      "12345678901234567890123456789012",
				SessionSecret:      "test_session_secret",
				ServiceURL:         "https://example.com",
			},
			expectError: true,
		},
		{
			name: "missing encryption key",
			cfg: Config{
				GitHubClientID:     "test_client_id",
				GitHubClientSecret: "test_client_secret",
				JWTSecret:          "test_jwt_secret",
				SessionSecret:      "test_session_secret",
				ServiceURL:         "https://example.com",
			},
			expectError: true,
		},
		{
			name: "encryption key wrong length",
			cfg: Config{
				GitHubClientID:     "test_client_id",
				GitHubClientSecret: "test_client_secret",
				JWTSecret:          "test_jwt_secret",
				EncryptionKey:      "tooshort",
				SessionSecret:      "test_session_secret",
				ServiceURL:         "https://example.com",
			},
			expectError: true,
		},
		{
			name: "missing session secret",
			cfg: Config{
				GitHubClientID:     "test_client_id",
				GitHubClientSecret: "test_client_secret",
				JWTSecret:          "test_jwt_secret",
				EncryptionKey:      "12345678901234567890123456789012",
				ServiceURL:         "https://example.com",
			},
			expectError: true,
		},
		{
			name: "missing service URL",
			cfg: Config{
				GitHubClientID:     "test_client_id",
				GitHubClientSecret: "test_client_secret",
				JWTSecret:          "test_jwt_secret",
				EncryptionKey:      "12345678901234567890123456789012",
				SessionSecret:      "test_session_secret",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
