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

	return cfg, cfg.Validate()
}

// Validate checks that required fields are set
func (c *Config) Validate() error {
	if c.RepoURL == "" {
		return errors.New("repo_url is required")
	}
	if c.AuthorName == "" {
		return errors.New("author_name is required for git commits")
	}
	if c.AuthorEmail == "" {
		return errors.New("author_email is required for git commits")
	}
	if c.IndieAuthEndpoint == "" {
		return errors.New("indieauth_endpoint is required")
	}
	if c.SiteURL == "" {
		return errors.New("site_url is required")
	}
	return nil
}
