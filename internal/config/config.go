// ABOUTME: Configuration management for staticpub server
// ABOUTME: Supports loading from environment variables and TOML files
package config

import (
	"errors"
	"os"

	"github.com/BurntSushi/toml"
)

type Config struct {
	// Git configuration
	RepoURL     string `toml:"repo_url"`
	Branch      string `toml:"branch"`
	AuthorName  string `toml:"author_name"`
	AuthorEmail string `toml:"author_email"`

	// IndieAuth configuration
	IndieAuthEndpoint string `toml:"indieauth_endpoint"`

	// Site configuration
	SiteURL string `toml:"site_url"`

	// Server configuration
	Port string `toml:"port"`

	// Generator configuration
	GeneratorType string            `toml:"generator_type"`
	Sections      map[string]string `toml:"sections"`

	// GitHub OAuth
	GitHubClientID     string `toml:"github_client_id"`
	GitHubClientSecret string `toml:"github_client_secret"`

	// Security
	JWTSecret     string `toml:"jwt_secret"`
	EncryptionKey string `toml:"encryption_key"`
	SessionSecret string `toml:"session_secret"`

	// Service
	ServiceURL   string `toml:"service_url"`
	DatabasePath string `toml:"database_path"`
}

// Load configuration from file or environment variables
// If configFile is empty, only environment variables are used
// Environment variables override file values
func Load(configFile string) (*Config, error) {
	cfg := &Config{
		Branch:        "main",
		Port:          "1973",
		GeneratorType: "hugo",
		Sections: map[string]string{
			"article": "articles",
			"note":    "notes",
			"photo":   "photos",
			"media":   "media",
		},
	}

	// Load from file if provided
	if configFile != "" {
		if _, err := toml.DecodeFile(configFile, cfg); err != nil {
			return nil, err
		}
	}

	// Override with environment variables
	if v := os.Getenv("GIT_REPO_URL"); v != "" {
		cfg.RepoURL = v
	}
	if v := os.Getenv("GIT_BRANCH"); v != "" {
		cfg.Branch = v
	}
	if v := os.Getenv("GIT_AUTHOR_NAME"); v != "" {
		cfg.AuthorName = v
	}
	if v := os.Getenv("GIT_AUTHOR_EMAIL"); v != "" {
		cfg.AuthorEmail = v
	}
	if v := os.Getenv("INDIEAUTH_TOKEN_ENDPOINT"); v != "" {
		cfg.IndieAuthEndpoint = v
	}
	if v := os.Getenv("SITE_URL"); v != "" {
		cfg.SiteURL = v
	}
	if v := os.Getenv("PORT"); v != "" {
		cfg.Port = v
	}
	if v := os.Getenv("GENERATOR_TYPE"); v != "" {
		cfg.GeneratorType = v
	}
	if v := os.Getenv("GITHUB_CLIENT_ID"); v != "" {
		cfg.GitHubClientID = v
	}
	if v := os.Getenv("GITHUB_CLIENT_SECRET"); v != "" {
		cfg.GitHubClientSecret = v
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JWTSecret = v
	}
	if v := os.Getenv("ENCRYPTION_KEY"); v != "" {
		cfg.EncryptionKey = v
	}
	if v := os.Getenv("SESSION_SECRET"); v != "" {
		cfg.SessionSecret = v
	}
	if v := os.Getenv("SERVICE_URL"); v != "" {
		cfg.ServiceURL = v
	}
	if v := os.Getenv("DATABASE_PATH"); v != "" {
		cfg.DatabasePath = v
	}

	return cfg, cfg.Validate()
}

// Validate checks that required fields are set
func (c *Config) Validate() error {
	if c.GitHubClientID == "" {
		return errors.New("github_client_id is required")
	}
	if c.GitHubClientSecret == "" {
		return errors.New("github_client_secret is required")
	}
	if c.JWTSecret == "" {
		return errors.New("jwt_secret is required")
	}
	if c.EncryptionKey == "" {
		return errors.New("encryption_key is required (32 bytes)")
	}
	if len(c.EncryptionKey) != 32 {
		return errors.New("encryption_key must be exactly 32 bytes")
	}
	if c.SessionSecret == "" {
		return errors.New("session_secret is required")
	}
	if c.ServiceURL == "" {
		return errors.New("service_url is required")
	}
	// RepoURL, AuthorName, AuthorEmail no longer required (per-user now)
	return nil
}
