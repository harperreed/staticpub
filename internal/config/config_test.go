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
	defer func() {
		os.Unsetenv("GIT_REPO_URL")
		os.Unsetenv("GIT_BRANCH")
		os.Unsetenv("GIT_AUTHOR_NAME")
		os.Unsetenv("GIT_AUTHOR_EMAIL")
		os.Unsetenv("INDIEAUTH_TOKEN_ENDPOINT")
		os.Unsetenv("SITE_URL")
		os.Unsetenv("PORT")
		os.Unsetenv("GENERATOR_TYPE")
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
				RepoURL:           "git@github.com:test/repo.git",
				Branch:            "main",
				AuthorName:        "Test Author",
				AuthorEmail:       "test@example.com",
				IndieAuthEndpoint: "https://tokens.indieauth.com/token",
				SiteURL:           "https://example.com",
				GeneratorType:     "hugo",
			},
			expectError: false,
		},
		{
			name: "missing repo URL",
			cfg: Config{
				Branch:            "main",
				IndieAuthEndpoint: "https://tokens.indieauth.com/token",
				SiteURL:           "https://example.com",
			},
			expectError: true,
		},
		{
			name: "missing IndieAuth endpoint",
			cfg: Config{
				RepoURL:       "git@github.com:test/repo.git",
				Branch:        "main",
				SiteURL:       "https://example.com",
				GeneratorType: "hugo",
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
