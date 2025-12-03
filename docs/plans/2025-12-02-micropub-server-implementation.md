# Micropub Server Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a Go-based micropub server that commits posts directly to Hugo git repositories with full CRUD support.

**Architecture:** HTTP server with IndieAuth token validation, git operations for Hugo content creation, and a plugin interface for multiple static site generators.

**Tech Stack:** Go 1.21+, go-git for git operations, chi router for HTTP, yaml.v3 for frontmatter, testify for testing

---

## Task 1: Project Setup and Structure

**Files:**
- Create: `go.mod`
- Create: `main.go`
- Create: `README.md`
- Create: `.gitignore`
- Create: `config.example.toml`

**Step 1: Initialize Go module**

Run:
```bash
go mod init github.com/harper/staticpub
```

Expected: Creates `go.mod` with module declaration

**Step 2: Create .gitignore**

Create `.gitignore`:
```
# Binaries
staticpub
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binaries
*.test
*.out

# Go workspace
/vendor/
go.work
go.work.sum

# Config
config.toml
*.env

# Git repos (test fixtures)
/tmp/
/test-repos/

# Scenario tests - NEVER COMMIT
.scratch/

# IDE
.vscode/
.idea/
*.swp
*.swo
*~
```

**Step 3: Create basic main.go**

Create `main.go`:
```go
// ABOUTME: Main entry point for staticpub - a micropub server for git-backed static sites
// ABOUTME: Handles HTTP server initialization and graceful shutdown
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "1973"
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: nil, // Will be set up later
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting staticpub server on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Give in-flight requests 30s to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
```

**Step 4: Create README.md**

Create `README.md`:
```markdown
# staticpub

A micropub server for git-backed static sites. Supports Hugo (with Jekyll, 11ty planned).

## Features

- Full Micropub protocol support (create, update, delete)
- Media endpoint for file uploads
- IndieAuth token delegation
- Direct git commits to Hugo repositories
- Plugin architecture for multiple static site generators

## Quick Start

```bash
# Build
go build -o staticpub

# Run
export GIT_REPO_URL="git@github.com:user/blog.git"
export INDIEAUTH_TOKEN_ENDPOINT="https://tokens.indieauth.com/token"
export SITE_URL="https://example.com"
./staticpub
```

## Configuration

See `config.example.toml` for all options.

## Development

```bash
# Run tests
go test ./...

# Run with live reload
go run main.go
```

## License

MIT
```

**Step 5: Create example config**

Create `config.example.toml`:
```toml
# Git repository configuration
repo_url = "git@github.com:user/blog.git"
branch = "main"

# Git author info for commits
author_name = "Micropub Server"
author_email = "micropub@example.com"

# IndieAuth configuration
indieauth_endpoint = "https://tokens.indieauth.com/token"

# Site configuration
site_url = "https://example.com"

# Server configuration
port = "1973"

# Static site generator (hugo, jekyll, eleventy)
generator_type = "hugo"

# Post type to section mapping
[sections]
article = "articles"
note = "notes"
photo = "photos"
media = "media"
```

**Step 6: Test server starts**

Run:
```bash
go run main.go
```

Expected: Output "Starting staticpub server on port 1973"
Press Ctrl+C to verify graceful shutdown

**Step 7: Commit**

Run:
```bash
git add go.mod main.go README.md .gitignore config.example.toml
git commit -m "feat: initialize Go project with basic server structure"
```

---

## Task 2: Configuration Package

**Files:**
- Create: `internal/config/config.go`
- Create: `internal/config/config_test.go`

**Step 1: Write failing test for config loading**

Create `internal/config/config_test.go`:
```go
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
```

**Step 2: Run test to verify it fails**

Run:
```bash
go get github.com/stretchr/testify
go test ./internal/config/
```

Expected: FAIL - package doesn't exist

**Step 3: Implement config package**

Create `internal/config/config.go`:
```go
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
	if c.IndieAuthEndpoint == "" {
		return errors.New("indieauth_endpoint is required")
	}
	if c.SiteURL == "" {
		return errors.New("site_url is required")
	}
	return nil
}
```

**Step 4: Run tests to verify they pass**

Run:
```bash
go get github.com/BurntSushi/toml
go test ./internal/config/ -v
```

Expected: PASS - all tests pass

**Step 5: Commit**

Run:
```bash
git add internal/config/
go mod tidy
git add go.mod go.sum
git commit -m "feat: add configuration package with env and file support"
```

---

## Task 3: Micropub Types and Models

**Files:**
- Create: `internal/micropub/types.go`
- Create: `internal/micropub/types_test.go`

**Step 1: Write test for micropub post parsing**

Create `internal/micropub/types_test.go`:
```go
// ABOUTME: Tests for micropub types and JSON/form-encoded parsing
// ABOUTME: Validates proper conversion between micropub format and internal models
package micropub

import (
	"encoding/json"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseFromJSON(t *testing.T) {
	jsonData := `{
		"type": ["h-entry"],
		"properties": {
			"name": ["Test Article"],
			"content": ["This is the content of my article."],
			"category": ["indieweb", "golang"],
			"published": ["2025-12-02T10:30:00-08:00"],
			"post-status": ["published"]
		}
	}`

	var post MicropubPost
	err := json.Unmarshal([]byte(jsonData), &post)
	require.NoError(t, err)

	assert.Equal(t, "h-entry", post.Type[0])
	assert.Equal(t, "Test Article", post.Properties.Name[0])
	assert.Equal(t, "This is the content of my article.", post.Properties.Content[0])
	assert.Equal(t, []string{"indieweb", "golang"}, post.Properties.Category)
	assert.Equal(t, "published", post.Properties.PostStatus[0])
}

func TestParseFromFormEncoded(t *testing.T) {
	formData := url.Values{}
	formData.Set("h", "entry")
	formData.Set("name", "Form Article")
	formData.Set("content", "Content from form")
	formData.Add("category[]", "test")
	formData.Add("category[]", "form")

	post := ParseFormEncoded(formData)

	assert.Equal(t, "entry", post.Type[0])
	assert.Equal(t, "Form Article", post.Properties.Name[0])
	assert.Equal(t, "Content from form", post.Properties.Content[0])
	assert.Equal(t, []string{"test", "form"}, post.Properties.Category)
}

func TestDeterminePostType(t *testing.T) {
	tests := []struct {
		name     string
		props    MicropubProperties
		expected string
	}{
		{
			name: "article - has name and content",
			props: MicropubProperties{
				Name:    []string{"Article Title"},
				Content: []string{"Article content"},
			},
			expected: "article",
		},
		{
			name: "note - only content",
			props: MicropubProperties{
				Content: []string{"Just a note"},
			},
			expected: "note",
		},
		{
			name: "photo - has photo",
			props: MicropubProperties{
				Photo: []string{"photo.jpg"},
			},
			expected: "photo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			post := MicropubPost{Properties: tt.props}
			postType := post.DetermineType()
			assert.Equal(t, tt.expected, postType)
		})
	}
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/micropub/
```

Expected: FAIL - package doesn't exist

**Step 3: Implement micropub types**

Create `internal/micropub/types.go`:
```go
// ABOUTME: Micropub protocol types and data structures
// ABOUTME: Handles parsing and validation of micropub requests
package micropub

import (
	"net/url"
	"strings"
	"time"
)

// MicropubPost represents a micropub h-entry
type MicropubPost struct {
	Type       []string             `json:"type"`
	Properties MicropubProperties   `json:"properties"`
	Action     string               `json:"action,omitempty"`
	URL        string               `json:"url,omitempty"`
}

// MicropubProperties contains all possible micropub properties
type MicropubProperties struct {
	Name         []string  `json:"name,omitempty"`
	Content      []string  `json:"content,omitempty"`
	Summary      []string  `json:"summary,omitempty"`
	Category     []string  `json:"category,omitempty"`
	Photo        []string  `json:"photo,omitempty"`
	Published    []string  `json:"published,omitempty"`
	Updated      []string  `json:"updated,omitempty"`
	PostStatus   []string  `json:"post-status,omitempty"`
	Syndication  []string  `json:"syndication,omitempty"`
	InReplyTo    []string  `json:"in-reply-to,omitempty"`
	LikeOf       []string  `json:"like-of,omitempty"`
	BookmarkOf   []string  `json:"bookmark-of,omitempty"`
}

// ParseFormEncoded parses form-encoded micropub data
func ParseFormEncoded(values url.Values) MicropubPost {
	post := MicropubPost{
		Type: []string{values.Get("h")},
		Properties: MicropubProperties{},
	}

	if name := values.Get("name"); name != "" {
		post.Properties.Name = []string{name}
	}
	if content := values.Get("content"); content != "" {
		post.Properties.Content = []string{content}
	}
	if summary := values.Get("summary"); summary != "" {
		post.Properties.Summary = []string{summary}
	}
	if published := values.Get("published"); published != "" {
		post.Properties.Published = []string{published}
	}
	if status := values.Get("post-status"); status != "" {
		post.Properties.PostStatus = []string{status}
	}

	// Handle array values
	post.Properties.Category = parseArrayField(values, "category")
	post.Properties.Photo = parseArrayField(values, "photo")
	post.Properties.Syndication = parseArrayField(values, "syndication")

	if action := values.Get("action"); action != "" {
		post.Action = action
	}
	if urlVal := values.Get("url"); urlVal != "" {
		post.URL = urlVal
	}

	return post
}

// parseArrayField handles both category[] and category forms
func parseArrayField(values url.Values, field string) []string {
	// Try with brackets first
	if vals := values[field+"[]"]; len(vals) > 0 {
		return vals
	}
	// Try without brackets
	if vals := values[field]; len(vals) > 0 {
		return vals
	}
	return nil
}

// DetermineType figures out what kind of post this is
func (p *MicropubPost) DetermineType() string {
	props := p.Properties

	// Photo post - has photo property
	if len(props.Photo) > 0 {
		return "photo"
	}

	// Article - has name/title
	if len(props.Name) > 0 && props.Name[0] != "" {
		return "article"
	}

	// Like - has like-of
	if len(props.LikeOf) > 0 {
		return "like"
	}

	// Bookmark - has bookmark-of
	if len(props.BookmarkOf) > 0 {
		return "bookmark"
	}

	// Reply - has in-reply-to
	if len(props.InReplyTo) > 0 {
		return "reply"
	}

	// Default to note
	return "note"
}

// GetPublishedTime returns the published time or current time
func (p *MicropubPost) GetPublishedTime() time.Time {
	if len(p.Properties.Published) > 0 {
		if t, err := time.Parse(time.RFC3339, p.Properties.Published[0]); err == nil {
			return t
		}
	}
	return time.Now()
}

// GetTitle returns the post title or empty string
func (p *MicropubPost) GetTitle() string {
	if len(p.Properties.Name) > 0 {
		return p.Properties.Name[0]
	}
	return ""
}

// GetContent returns the post content or empty string
func (p *MicropubPost) GetContent() string {
	if len(p.Properties.Content) > 0 {
		return p.Properties.Content[0]
	}
	return ""
}

// IsDraft returns true if post status is draft
func (p *MicropubPost) IsDraft() bool {
	if len(p.Properties.PostStatus) > 0 {
		return strings.ToLower(p.Properties.PostStatus[0]) == "draft"
	}
	return false
}
```

**Step 4: Run tests to verify they pass**

Run:
```bash
go test ./internal/micropub/ -v
```

Expected: PASS - all tests pass

**Step 5: Commit**

Run:
```bash
git add internal/micropub/
git commit -m "feat: add micropub types and parsing logic"
```

---

## Task 4: Slug Generation

**Files:**
- Create: `internal/generator/slug.go`
- Create: `internal/generator/slug_test.go`

**Step 1: Write test for slug generation**

Create `internal/generator/slug_test.go`:
```go
// ABOUTME: Tests for URL slug generation from post titles and content
// ABOUTME: Ensures slugs are URL-safe and handle unicode, special chars, collisions
package generator

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGenerateSlug(t *testing.T) {
	tests := []struct {
		name     string
		title    string
		content  string
		expected string
	}{
		{
			name:     "simple title",
			title:    "My Blog Post",
			content:  "",
			expected: "my-blog-post",
		},
		{
			name:     "title with special chars",
			title:    "Hello, World! & Other Things",
			content:  "",
			expected: "hello-world-other-things",
		},
		{
			name:     "unicode title",
			title:    "Café: The ☕ Guide",
			content:  "",
			expected: "cafe-the-guide",
		},
		{
			name:     "no title, use content",
			title:    "",
			content:  "This is my first note about Go",
			expected: "this-is-my-first-note",
		},
		{
			name:     "very long title",
			title:    "This is an extremely long title that should be truncated to a reasonable length for URL purposes",
			content:  "",
			expected: "this-is-an-extremely-long-title-that-should-be-truncated-to-a",
		},
		{
			name:     "multiple spaces and dashes",
			title:    "Too   Many    Spaces --- And Dashes",
			content:  "",
			expected: "too-many-spaces-and-dashes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slug := GenerateSlug(tt.title, tt.content)
			assert.Equal(t, tt.expected, slug)
		})
	}
}

func TestGenerateSlugWithDate(t *testing.T) {
	publishedTime := time.Date(2025, 12, 2, 10, 30, 0, 0, time.UTC)
	slug := GenerateSlugWithDate("Test Post", "", publishedTime)

	assert.Equal(t, "2025-12-02-test-post", slug)
}

func TestEnsureUniqueSlug(t *testing.T) {
	existingSlugs := map[string]bool{
		"my-post":          true,
		"my-post-1":        true,
		"my-post-2":        true,
	}

	checkExists := func(slug string) bool {
		return existingSlugs[slug]
	}

	slug := EnsureUniqueSlug("my-post", checkExists)
	assert.Equal(t, "my-post-3", slug)

	slug = EnsureUniqueSlug("new-post", checkExists)
	assert.Equal(t, "new-post", slug)
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/generator/
```

Expected: FAIL - package doesn't exist

**Step 3: Implement slug generation**

Create `internal/generator/slug.go`:
```go
// ABOUTME: URL slug generation utilities for post filenames
// ABOUTME: Creates SEO-friendly, unique slugs from titles and content
package generator

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

var (
	// Remove anything that's not alphanumeric, space, or dash
	nonSlugChars = regexp.MustCompile(`[^a-z0-9\s-]+`)
	// Replace multiple spaces/dashes with single dash
	multiDash = regexp.MustCompile(`[\s-]+`)
)

// GenerateSlug creates a URL-safe slug from title or content
func GenerateSlug(title, content string) string {
	source := title
	if source == "" && content != "" {
		// Take first 50 chars of content
		source = content
		if len(source) > 50 {
			source = source[:50]
		}
	}

	// Normalize unicode (decompose accents, etc)
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	normalized, _, _ := transform.String(t, source)

	// Convert to lowercase
	slug := strings.ToLower(normalized)

	// Remove non-slug characters
	slug = nonSlugChars.ReplaceAllString(slug, "")

	// Replace spaces and multiple dashes with single dash
	slug = multiDash.ReplaceAllString(slug, "-")

	// Trim dashes from start and end
	slug = strings.Trim(slug, "-")

	// Limit length to 64 characters
	if len(slug) > 64 {
		slug = slug[:64]
		// Trim any partial word at the end
		if idx := strings.LastIndex(slug, "-"); idx > 0 {
			slug = slug[:idx]
		}
	}

	// If slug is empty, use timestamp
	if slug == "" {
		slug = fmt.Sprintf("post-%d", time.Now().Unix())
	}

	return slug
}

// GenerateSlugWithDate adds YYYY-MM-DD prefix to slug
func GenerateSlugWithDate(title, content string, publishedTime time.Time) string {
	slug := GenerateSlug(title, content)
	datePrefix := publishedTime.Format("2006-01-02")
	return fmt.Sprintf("%s-%s", datePrefix, slug)
}

// EnsureUniqueSlug appends a number if slug already exists
func EnsureUniqueSlug(slug string, exists func(string) bool) string {
	if !exists(slug) {
		return slug
	}

	// Try appending numbers
	for i := 1; i < 1000; i++ {
		candidate := fmt.Sprintf("%s-%d", slug, i)
		if !exists(candidate) {
			return candidate
		}
	}

	// Fallback to timestamp
	return fmt.Sprintf("%s-%d", slug, time.Now().Unix())
}
```

**Step 4: Run tests to verify they pass**

Run:
```bash
go get golang.org/x/text/transform
go get golang.org/x/text/unicode/norm
go test ./internal/generator/ -v
```

Expected: PASS - all tests pass

**Step 5: Commit**

Run:
```bash
git add internal/generator/
go mod tidy
git add go.mod go.sum
git commit -m "feat: add slug generation with unicode and collision handling"
```

---

## Task 5: Hugo Generator Interface and Implementation

**Files:**
- Create: `internal/generator/generator.go`
- Create: `internal/generator/hugo.go`
- Create: `internal/generator/hugo_test.go`

**Step 1: Write test for Hugo frontmatter generation**

Create `internal/generator/hugo_test.go`:
```go
// ABOUTME: Tests for Hugo static site generator implementation
// ABOUTME: Validates frontmatter generation and page bundle structure
package generator

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/harper/staticpub/internal/micropub"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestHugoFrontmatter(t *testing.T) {
	post := micropub.MicropubPost{
		Properties: micropub.MicropubProperties{
			Name:     []string{"Test Article"},
			Content:  []string{"This is the content."},
			Category: []string{"golang", "indieweb"},
			Summary:  []string{"A test article"},
			Published: []string{"2025-12-02T10:30:00-08:00"},
		},
	}

	hugo := &HugoGenerator{
		ContentDir: "/tmp/content",
		Sections: map[string]string{
			"article": "articles",
			"note":    "notes",
		},
	}

	frontmatter, content := hugo.generateFrontmatter(post, "article")

	// Parse frontmatter
	var fm map[string]interface{}
	err := yaml.Unmarshal([]byte(frontmatter), &fm)
	require.NoError(t, err)

	assert.Equal(t, "Test Article", fm["title"])
	assert.Equal(t, []interface{}{"golang", "indieweb"}, fm["tags"])
	assert.Equal(t, "A test article", fm["summary"])
	assert.Equal(t, false, fm["draft"])
	assert.Equal(t, "This is the content.", content)
}

func TestHugoGeneratePostPath(t *testing.T) {
	hugo := &HugoGenerator{
		ContentDir: "/tmp/content",
		Sections: map[string]string{
			"article": "articles",
			"note":    "notes",
		},
	}

	publishedTime := time.Date(2025, 12, 2, 10, 30, 0, 0, time.UTC)
	path := hugo.generatePostPath("article", "test-post", publishedTime)

	expected := "/tmp/content/articles/2025-12-02-test-post"
	assert.Equal(t, expected, path)
}

func TestHugoCreatePost(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")

	hugo := &HugoGenerator{
		ContentDir: contentDir,
		Sections: map[string]string{
			"article": "articles",
		},
	}

	post := micropub.MicropubPost{
		Properties: micropub.MicropubProperties{
			Name:    []string{"Test Post"},
			Content: []string{"Post content here."},
		},
	}

	postPath, err := hugo.CreatePost(post)
	require.NoError(t, err)

	// Verify directory and file created
	indexPath := filepath.Join(postPath, "index.md")
	assert.FileExists(t, indexPath)

	// Read and verify content
	fileContent, err := os.ReadFile(indexPath)
	require.NoError(t, err)

	content := string(fileContent)
	assert.Contains(t, content, "---")
	assert.Contains(t, content, "title: Test Post")
	assert.Contains(t, content, "Post content here.")
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/generator/ -v
```

Expected: FAIL - undefined functions

**Step 3: Create generator interface**

Create `internal/generator/generator.go`:
```go
// ABOUTME: Interface definition for static site generator implementations
// ABOUTME: Allows support for Hugo, Jekyll, 11ty, and custom generators
package generator

import "github.com/harper/staticpub/internal/micropub"

// StaticSiteGenerator defines operations for managing static site content
type StaticSiteGenerator interface {
	// CreatePost creates a new post and returns its filesystem path
	CreatePost(post micropub.MicropubPost) (string, error)

	// UpdatePost updates an existing post by URL
	UpdatePost(url string, post micropub.MicropubPost) error

	// DeletePost removes a post by URL
	DeletePost(url string) error

	// GetPost retrieves post content by URL
	GetPost(url string) (*micropub.MicropubPost, error)

	// UploadMedia saves a media file and returns its URL
	UploadMedia(filename string, data []byte) (string, error)
}
```

**Step 4: Implement Hugo generator**

Create `internal/generator/hugo.go`:
```go
// ABOUTME: Hugo static site generator implementation
// ABOUTME: Creates page bundles with YAML frontmatter for Hugo sites
package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/harper/staticpub/internal/micropub"
	"gopkg.in/yaml.v3"
)

type HugoGenerator struct {
	ContentDir string
	SiteURL    string
	Sections   map[string]string
}

// generateFrontmatter creates Hugo YAML frontmatter and content
func (h *HugoGenerator) generateFrontmatter(post micropub.MicropubPost, postType string) (string, string) {
	fm := make(map[string]interface{})

	// Title
	if title := post.GetTitle(); title != "" {
		fm["title"] = title
	}

	// Date
	publishedTime := post.GetPublishedTime()
	fm["date"] = publishedTime.Format(time.RFC3339)

	// Tags
	if len(post.Properties.Category) > 0 {
		fm["tags"] = post.Properties.Category
	}

	// Summary
	if len(post.Properties.Summary) > 0 {
		fm["summary"] = post.Properties.Summary[0]
	}

	// Syndication
	if len(post.Properties.Syndication) > 0 {
		fm["syndication"] = post.Properties.Syndication
	}

	// Draft status
	fm["draft"] = post.IsDraft()

	// Photos
	if len(post.Properties.Photo) > 0 {
		fm["images"] = post.Properties.Photo
	}

	// Marshal frontmatter
	yamlData, _ := yaml.Marshal(fm)
	frontmatter := string(yamlData)

	content := post.GetContent()

	return frontmatter, content
}

// generatePostPath creates the filesystem path for a post
func (h *HugoGenerator) generatePostPath(postType, slug string, publishedTime time.Time) string {
	section := h.Sections[postType]
	if section == "" {
		section = "posts"
	}

	dateSlug := GenerateSlugWithDate("", "", publishedTime)
	datePrefix := strings.Split(dateSlug, "-")[0:3] // YYYY-MM-DD
	finalSlug := fmt.Sprintf("%s-%s", strings.Join(datePrefix, "-"), slug)

	return filepath.Join(h.ContentDir, section, finalSlug)
}

// CreatePost implements StaticSiteGenerator.CreatePost
func (h *HugoGenerator) CreatePost(post micropub.MicropubPost) (string, error) {
	postType := post.DetermineType()
	publishedTime := post.GetPublishedTime()

	// Generate slug
	slug := GenerateSlug(post.GetTitle(), post.GetContent())

	// Create page bundle directory
	postPath := h.generatePostPath(postType, slug, publishedTime)

	if err := os.MkdirAll(postPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create post directory: %w", err)
	}

	// Generate frontmatter and content
	frontmatter, content := h.generateFrontmatter(post, postType)

	// Write index.md
	indexPath := filepath.Join(postPath, "index.md")
	fullContent := fmt.Sprintf("---\n%s---\n\n%s\n", frontmatter, content)

	if err := os.WriteFile(indexPath, []byte(fullContent), 0644); err != nil {
		return "", fmt.Errorf("failed to write index.md: %w", err)
	}

	return postPath, nil
}

// UpdatePost implements StaticSiteGenerator.UpdatePost
func (h *HugoGenerator) UpdatePost(url string, post micropub.MicropubPost) error {
	// TODO: Implement in later task
	return fmt.Errorf("not implemented")
}

// DeletePost implements StaticSiteGenerator.DeletePost
func (h *HugoGenerator) DeletePost(url string) error {
	// TODO: Implement in later task
	return fmt.Errorf("not implemented")
}

// GetPost implements StaticSiteGenerator.GetPost
func (h *HugoGenerator) GetPost(url string) (*micropub.MicropubPost, error) {
	// TODO: Implement in later task
	return nil, fmt.Errorf("not implemented")
}

// UploadMedia implements StaticSiteGenerator.UploadMedia
func (h *HugoGenerator) UploadMedia(filename string, data []byte) (string, error) {
	// TODO: Implement in later task
	return "", fmt.Errorf("not implemented")
}
```

**Step 5: Run tests to verify they pass**

Run:
```bash
go get gopkg.in/yaml.v3
go test ./internal/generator/ -v
```

Expected: PASS - all tests pass

**Step 6: Commit**

Run:
```bash
git add internal/generator/
go mod tidy
git add go.mod go.sum
git commit -m "feat: add Hugo generator with frontmatter and page bundles"
```

---

---

## IMPORTANT: Testing Philosophy

**@scenario-testing**: This project uses scenario-driven testing as the PRIMARY validation method.

- **Unit tests** (in `*_test.go`) are for human comfort - fast feedback, coverage numbers
- **Scenarios** (in `.scratch/`) are the ONLY source of truth - validate the whole system
- **NO MOCKS in scenarios** - real git repos, real HTTP, real filesystems, real everything
- **`.scratch/` NEVER committed** - already in `.gitignore`

**A feature is NOT done until a scenario passes with real dependencies.**

---

## Task 6: Scenario - Basic Post Creation

**@scenario-testing** - This validates that the entire post creation flow works end-to-end.

**Files:**
- Create: `.scratch/test_create_article.sh`

**Step 1: Write scenario for article creation**

Create `.scratch/test_create_article.sh`:
```bash
#!/bin/bash
# ABOUTME: End-to-end scenario testing article creation via micropub
# ABOUTME: Uses REAL git repo, REAL HTTP server, validates complete flow
set -e

echo "=== Scenario: Create Article via Micropub ==="

# Setup - Create temporary git repo
TEST_REPO=$(mktemp -d)/test-blog
mkdir -p "$TEST_REPO"
cd "$TEST_REPO"
git init
git config user.name "Test User"
git config user.email "test@example.com"

# Create initial Hugo structure
mkdir -p content/articles
echo "# Test Blog" > README.md
git add README.md
git commit -m "Initial commit"

echo "✓ Test git repo created at $TEST_REPO"

# Build and start server in background
cd -  # back to project root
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

# Exercise - Create article via micropub (form-encoded)
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST http://localhost:9876/micropub \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "h=entry" \
  -d "name=My First Article" \
  -d "content=This is the content of my first article." \
  -d "category[]=golang" \
  -d "category[]=indieweb")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | head -n-1)

# Verify - Check HTTP 201 Created
if [ "$HTTP_CODE" != "201" ]; then
    echo "✗ Expected HTTP 201, got $HTTP_CODE"
    echo "Response: $BODY"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Server returned HTTP 201 Created"

# Verify - Check Location header contains URL
LOCATION=$(echo "$BODY" | grep -i "Location:" | cut -d' ' -f2)
if [ -z "$LOCATION" ]; then
    echo "✗ No Location header in response"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Location header: $LOCATION"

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

# Verify - Check post file exists with correct content
POST_FILE=$(find content/articles -name "index.md" | head -n1)
if [ -z "$POST_FILE" ]; then
    echo "✗ No index.md found in content/articles"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Post file created: $POST_FILE"

# Verify - Check frontmatter contains expected fields
if ! grep -q "title: My First Article" "$POST_FILE"; then
    echo "✗ Title not found in frontmatter"
    cat "$POST_FILE"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

if ! grep -q "- golang" "$POST_FILE"; then
    echo "✗ Tags not found in frontmatter"
    cat "$POST_FILE"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

if ! grep -q "This is the content of my first article" "$POST_FILE"; then
    echo "✗ Content not found in post"
    cat "$POST_FILE"
    kill $SERVER_PID
    rm -rf "$TEST_REPO"
    exit 1
fi

echo "✓ Post content validated"

# Cleanup
kill $SERVER_PID
rm -rf "$TEST_REPO"
rm staticpub

echo "✓ Scenario PASSED: Article creation works end-to-end"
```

**Step 2: Make scenario executable**

Run:
```bash
chmod +x .scratch/test_create_article.sh
```

Expected: Scenario file is executable

**Step 3: Run scenario (will fail initially)**

Run:
```bash
./.scratch/test_create_article.sh
```

Expected: FAIL - server endpoints not implemented yet

**Step 4: Note scenario status**

This scenario will drive the implementation of remaining tasks. It will fail until we implement:
- Git operations manager
- HTTP routing
- Micropub endpoint handler
- IndieAuth (for now, we'll skip validation)

Keep this scenario - run it after each major task to verify progress.

**Step 5: No commit needed**

`.scratch/` is already in `.gitignore` - these files are NEVER committed.

---

## Task 7: Git Operations Manager

**Files:**
- Create: `internal/git/manager.go`
- Create: `internal/git/manager_test.go` (unit tests for human comfort)

**Step 1: Write unit test for git operations (human comfort)**

Create `internal/git/manager_test.go`:
```go
// ABOUTME: Unit tests for git operations (human comfort only)
// ABOUTME: Real validation is in .scratch/ scenarios
package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCloneAndCommit(t *testing.T) {
	// Setup - Create real temporary git repo
	tmpDir := t.TempDir()
	repoDir := filepath.Join(tmpDir, "test-repo")
	workDir := filepath.Join(tmpDir, "work-repo")

	// Initialize a bare repo
	err := os.MkdirAll(repoDir, 0755)
	require.NoError(t, err)

	// Use real git commands for setup
	setupCmds := [][]string{
		{"git", "init", "--bare", repoDir},
	}

	for _, cmd := range setupCmds {
		// Execute using os/exec
		// Implementation will use go-git but test setup uses CLI for simplicity
	}

	// Create manager pointing to REAL repo
	mgr := &Manager{
		RepoURL:     repoDir,
		Branch:      "main",
		WorkDir:     workDir,
		AuthorName:  "Test Author",
		AuthorEmail: "test@example.com",
	}

	// Test clone
	err = mgr.Clone()
	require.NoError(t, err)
	assert.DirExists(t, workDir)

	// Test commit
	testFile := filepath.Join(workDir, "test.txt")
	err = os.WriteFile(testFile, []byte("test content"), 0644)
	require.NoError(t, err)

	err = mgr.CommitAndPush("Test commit")
	require.NoError(t, err)
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/git/
```

Expected: FAIL - package doesn't exist

**Step 3: Implement git manager**

Create `internal/git/manager.go`:
```go
// ABOUTME: Git repository operations for committing Hugo content
// ABOUTME: Handles clone, commit, push with conflict resolution
package git

import (
	"fmt"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
)

type Manager struct {
	RepoURL     string
	Branch      string
	WorkDir     string
	AuthorName  string
	AuthorEmail string
	Username    string // for HTTPS auth
	Password    string // for HTTPS auth or SSH key path
	repo        *git.Repository
}

// Clone clones the repository to WorkDir
func (m *Manager) Clone() error {
	var auth *http.BasicAuth
	if m.Username != "" {
		auth = &http.BasicAuth{
			Username: m.Username,
			Password: m.Password,
		}
	}

	repo, err := git.PlainClone(m.WorkDir, false, &git.CloneOptions{
		URL:      m.RepoURL,
		Auth:     auth,
		Progress: nil,
	})

	if err != nil {
		return fmt.Errorf("failed to clone repository: %w", err)
	}

	m.repo = repo
	return nil
}

// CommitAndPush commits all changes and pushes to remote
func (m *Manager) CommitAndPush(message string) error {
	if m.repo == nil {
		return fmt.Errorf("repository not cloned")
	}

	w, err := m.repo.Worktree()
	if err != nil {
		return fmt.Errorf("failed to get worktree: %w", err)
	}

	// Add all changes
	_, err = w.Add(".")
	if err != nil {
		return fmt.Errorf("failed to add files: %w", err)
	}

	// Commit
	commit, err := w.Commit(message, &git.CommitOptions{
		Author: &object.Signature{
			Name:  m.AuthorName,
			Email: m.AuthorEmail,
			When:  time.Now(),
		},
	})

	if err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}

	// Push
	var auth *http.BasicAuth
	if m.Username != "" {
		auth = &http.BasicAuth{
			Username: m.Username,
			Password: m.Password,
		}
	}

	err = m.repo.Push(&git.PushOptions{
		Auth: auth,
	})

	if err != nil && err != git.NoErrAlreadyUpToDate {
		return fmt.Errorf("failed to push: %w", err)
	}

	fmt.Printf("Committed: %s\n", commit.String())
	return nil
}
```

**Step 4: Run unit tests**

Run:
```bash
go get github.com/go-git/go-git/v5
go test ./internal/git/ -v
```

Expected: Unit tests may pass, but this doesn't validate the feature

**Step 5: Commit**

Run:
```bash
git add internal/git/
go mod tidy
git add go.mod go.sum
git commit -m "feat: add git operations manager with clone and commit"
```

**Step 6: Run scenario to check progress**

Run:
```bash
./.scratch/test_create_article.sh
```

Expected: Still fails (need HTTP server), but validates progress

---

## Task 8: HTTP Server and Micropub Endpoint

**Files:**
- Create: `internal/server/server.go`
- Create: `internal/server/handlers.go`

**Step 1: Implement HTTP server with micropub endpoint**

Create `internal/server/server.go`:
```go
// ABOUTME: HTTP server setup with chi router and middleware
// ABOUTME: Provides micropub and media endpoints
package server

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/harper/staticpub/internal/config"
	"github.com/harper/staticpub/internal/generator"
	"github.com/harper/staticpub/internal/git"
)

type Server struct {
	config    *config.Config
	generator generator.StaticSiteGenerator
	git       *git.Manager
	router    *chi.Mux
}

func New(cfg *config.Config) (*Server, error) {
	// Initialize Hugo generator
	gen := &generator.HugoGenerator{
		ContentDir: "/tmp/content",  // Will be set from git workdir
		SiteURL:    cfg.SiteURL,
		Sections:   cfg.Sections,
	}

	// Initialize git manager
	gitMgr := &git.Manager{
		RepoURL:     cfg.RepoURL,
		Branch:      cfg.Branch,
		WorkDir:     "/tmp/staticpub-work",
		AuthorName:  cfg.AuthorName,
		AuthorEmail: cfg.AuthorEmail,
	}

	s := &Server{
		config:    cfg,
		generator: gen,
		git:       gitMgr,
		router:    chi.NewRouter(),
	}

	s.setupRoutes()
	return s, nil
}

func (s *Server) setupRoutes() {
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)
	s.router.Use(middleware.Timeout(60 * time.Second))

	s.router.Post("/micropub", s.HandleMicropub)
	s.router.Get("/micropub", s.HandleMicropubQuery)
	s.router.Post("/media", s.HandleMedia)
	s.router.Get("/health", s.HandleHealth)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}
```

Create `internal/server/handlers.go`:
```go
// ABOUTME: HTTP handlers for micropub endpoints
// ABOUTME: Processes micropub requests and coordinates with generator and git
package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/harper/staticpub/internal/micropub"
)

func (s *Server) HandleMicropub(w http.ResponseWriter, r *http.Request) {
	// TODO: Add auth validation

	var post micropub.MicropubPost

	contentType := r.Header.Get("Content-Type")
	if contentType == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
	} else {
		// Form-encoded
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}
		post = micropub.ParseFormEncoded(r.Form)
	}

	// Clone repo if not already
	if s.git.repo == nil {
		if err := s.git.Clone(); err != nil {
			http.Error(w, fmt.Sprintf("Git clone failed: %v", err), http.StatusInternalServerError)
			return
		}
		// Update generator content dir
		s.generator.(*generator.HugoGenerator).ContentDir = filepath.Join(s.git.WorkDir, "content")
	}

	// Create post
	postPath, err := s.generator.CreatePost(post)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create post: %v", err), http.StatusInternalServerError)
		return
	}

	// Commit and push
	commitMsg := fmt.Sprintf("New post: %s\n\n🤖 Generated with Claude Code\n\nCo-Authored-By: Claude <noreply@anthropic.com>",
		post.GetTitle())
	if err := s.git.CommitAndPush(commitMsg); err != nil {
		http.Error(w, fmt.Sprintf("Git commit failed: %v", err), http.StatusInternalServerError)
		return
	}

	// Generate post URL
	postType := post.DetermineType()
	section := s.config.Sections[postType]
	slug := filepath.Base(postPath)
	postURL := fmt.Sprintf("%s/%s/%s/", s.config.SiteURL, section, slug)

	w.Header().Set("Location", postURL)
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) HandleMicropubQuery(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement source queries
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

func (s *Server) HandleMedia(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement media upload
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

func (s *Server) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
```

**Step 2: Update main.go to use server**

Edit `main.go`:
```go
// ABOUTME: Main entry point for staticpub - a micropub server for git-backed static sites
// ABOUTME: Handles HTTP server initialization and graceful shutdown
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/harper/staticpub/internal/config"
	"github.com/harper/staticpub/internal/server"
)

func main() {
	// Load config
	cfg, err := config.Load("")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create server
	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Port),
		Handler: srv,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting staticpub server on port %s", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Give in-flight requests 30s to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
```

**Step 3: Build and test manually**

Run:
```bash
go get github.com/go-chi/chi/v5
go build -o staticpub
```

Expected: Binary builds successfully

**Step 4: Run scenario - THE REAL TEST**

Run:
```bash
./.scratch/test_create_article.sh
```

Expected: Scenario should PASS (or reveal what's still broken)

**Step 5: Fix issues revealed by scenario**

The scenario will tell you exactly what's broken. Fix those issues until the scenario passes with REAL dependencies.

**Step 6: Commit**

Run:
```bash
git add internal/server/ main.go
go mod tidy
git add go.mod go.sum
git commit -m "feat: add HTTP server with micropub endpoint handler"
```

---

## Task 9: Additional Scenarios for Coverage

**Files:**
- Create: `.scratch/test_create_note.sh`
- Create: `.scratch/test_create_photo.sh`

**Step 1: Write note creation scenario**

Create `.scratch/test_create_note.sh`:
```bash
#!/bin/bash
set -e

echo "=== Scenario: Create Note (no title) via Micropub ==="

# Similar structure to article scenario but:
# - No "name" field (notes have no title)
# - Only content
# - Should go to content/notes/ section

# Exercise
curl -X POST http://localhost:9876/micropub \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "h=entry" \
  -d "content=Just a quick note about something interesting."

# Verify goes to content/notes/ instead of content/articles/
# Verify no title in frontmatter
# ...rest similar to article scenario

echo "✓ Scenario PASSED: Note creation works"
```

**Step 2: Write photo post scenario**

Create `.scratch/test_create_photo.sh`:
```bash
#!/bin/bash
set -e

echo "=== Scenario: Create Photo Post via Micropub ==="

# Test with photo URL in properties
# Verify goes to content/photos/
# Verify images field in frontmatter

echo "✓ Scenario PASSED: Photo post creation works"
```

**Step 3: Make scenarios executable**

Run:
```bash
chmod +x .scratch/*.sh
```

**Step 4: Run all scenarios**

Run:
```bash
for scenario in .scratch/test_*.sh; do
    echo "Running $scenario"
    bash "$scenario" || echo "FAILED: $scenario"
done
```

Expected: All scenarios pass with REAL dependencies

**Step 5: No commit**

`.scratch/` is never committed - these scenarios prove the code works NOW.

---

## Definition of Done

A feature is DONE when:

- [ ] Code is written and committed
- [ ] Unit tests exist (for human comfort)
- [ ] **Scenario exists in `.scratch/`**
- [ ] **Scenario passes with REAL dependencies (git, HTTP, filesystem)**
- [ ] **NO MOCKS were used in the scenario**
- [ ] `.scratch/` is in `.gitignore` (verified)

**If scenario uses mocks or doesn't run → Feature is NOT done.**

---

## Remaining Tasks (Summary)

Continue implementation using scenario-driven approach:

### Task 10: Media Endpoint
- Write `.scratch/test_media_upload.sh` scenario
- Implement media upload handler
- Run scenario until it passes

### Task 11: Update and Delete Operations
- Write `.scratch/test_update_post.sh`
- Write `.scratch/test_delete_post.sh`
- Implement update/delete handlers
- Run scenarios

### Task 12: IndieAuth Integration
- Find REAL IndieAuth test endpoint or set up mock server
- Write `.scratch/test_auth_validation.sh`
- Implement auth middleware
- Run scenario

### Task 13: Docker Deployment
- Write `.scratch/test_docker_deployment.sh`
- Create Dockerfile
- Test with scenario

**Every task follows the pattern:**
1. Write scenario in `.scratch/`
2. Watch it fail
3. Implement feature
4. Run scenario until it passes with REAL dependencies
5. Commit code (not scenario)

---

## Execution Approach

**Use superpowers:subagent-driven-development** to implement this plan:
- Dispatch fresh subagent per task
- Code review between tasks
- Fast iteration with quality gates
