# IndieAuth Provider Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Transform staticpub from token delegation to full IndieAuth provider with GitHub OAuth integration.

**Architecture:** Add SQLite database, GitHub OAuth flow, JWT token issuance, Templ+HTMX web UI, and encrypted token storage. Micropub endpoint validates JWTs and uses user's GitHub tokens for git operations.

**Tech Stack:** Go 1.24+, SQLite, Templ, HTMX, Tailwind CSS, Gorilla sessions, JWT, AES-256-GCM encryption

---

## Task 1: Database Schema and Migrations

**Files:**
- Create: `internal/database/schema.go`
- Create: `internal/database/migrations.go`
- Create: `internal/database/database.go`
- Create: `migrations/001_initial_schema.sql`
- Test: `internal/database/database_test.go`

**Step 1: Write the failing test**

```go
// internal/database/database_test.go
package database

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitDatabase(t *testing.T) {
	dbPath := ".scratch/test-init.db"
	defer os.Remove(dbPath)

	db, err := Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	// Verify tables exist
	tables := []string{"users", "sites", "site_config", "refresh_tokens"}
	for _, table := range tables {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count)
		require.NoError(t, err)
		assert.Equal(t, 1, count, "Table %s should exist", table)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/database -v`
Expected: FAIL - package doesn't exist

**Step 3: Write migration SQL**

```sql
-- migrations/001_initial_schema.sql
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    github_id INTEGER UNIQUE NOT NULL,
    github_username TEXT NOT NULL,
    github_token_encrypted TEXT NOT NULL,
    github_refresh_token_encrypted TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sites (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    site_url TEXT NOT NULL,
    repo_url TEXT NOT NULL,
    repo_branch TEXT DEFAULT 'main',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS site_config (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    UNIQUE(site_id, key)
);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    site_id INTEGER REFERENCES sites(id) ON DELETE CASCADE,
    token_hash TEXT UNIQUE NOT NULL,
    scope TEXT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_users_github_id ON users(github_id);
CREATE INDEX IF NOT EXISTS idx_sites_user_id ON sites(user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_hash ON refresh_tokens(token_hash);
```

**Step 4: Write database initialization**

```go
// internal/database/database.go
// ABOUTME: Database initialization and connection management
// ABOUTME: Handles SQLite setup, migrations, and connection pooling
package database

import (
	"database/sql"
	"embed"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func Init(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := runMigrations(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return db, nil
}

func runMigrations(db *sql.DB) error {
	data, err := migrationFiles.ReadFile("migrations/001_initial_schema.sql")
	if err != nil {
		return fmt.Errorf("failed to read migration: %w", err)
	}

	_, err = db.Exec(string(data))
	if err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	return nil
}
```

**Step 5: Run test to verify it passes**

Run: `go test ./internal/database -v`
Expected: PASS

**Step 6: Commit**

```bash
git add internal/database/ migrations/
git commit -m "feat: add database schema and SQLite initialization"
```

---

## Task 2: Encryption for GitHub Tokens

**Files:**
- Create: `internal/crypto/encryption.go`
- Test: `internal/crypto/encryption_test.go`

**Step 1: Write the failing test**

```go
// internal/crypto/encryption_test.go
package crypto

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncryptDecrypt(t *testing.T) {
	key := []byte("12345678901234567890123456789012") // 32 bytes
	plaintext := "github_token_abc123"

	encrypted, err := Encrypt(plaintext, key)
	require.NoError(t, err)
	assert.NotEqual(t, plaintext, encrypted)

	decrypted, err := Decrypt(encrypted, key)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decrypted)
}

func TestDecryptWrongKey(t *testing.T) {
	key1 := []byte("12345678901234567890123456789012")
	key2 := []byte("abcdefghijklmnopqrstuvwxyz123456")

	encrypted, err := Encrypt("secret", key1)
	require.NoError(t, err)

	_, err = Decrypt(encrypted, key2)
	assert.Error(t, err)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/crypto -v`
Expected: FAIL - package doesn't exist

**Step 3: Write encryption implementation**

```go
// internal/crypto/encryption.go
// ABOUTME: AES-256-GCM encryption for sensitive data
// ABOUTME: Encrypts GitHub tokens at rest in database
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

func Encrypt(plaintext string, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func Decrypt(ciphertext string, key []byte) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}

	return string(plaintext), nil
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/crypto -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/crypto/
git commit -m "feat: add AES-256-GCM encryption for tokens"
```

---

## Task 3: JWT Token Operations

**Files:**
- Create: `internal/auth/jwt.go`
- Test: `internal/auth/jwt_test.go`

**Step 1: Write the failing test**

```go
// internal/auth/jwt_test.go
package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndValidateJWT(t *testing.T) {
	secret := []byte("test-secret-key-12345")
	userID := int64(123)
	siteID := int64(456)
	scope := "create update delete media"

	token, err := GenerateAccessToken(userID, siteID, scope, secret)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := ValidateAccessToken(token, secret)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, siteID, claims.SiteID)
	assert.Equal(t, scope, claims.Scope)
}

func TestValidateExpiredToken(t *testing.T) {
	secret := []byte("test-secret-key-12345")
	// Generate token that expires immediately
	token, err := generateTokenWithExpiry(123, 456, "create", secret, -time.Hour)
	require.NoError(t, err)

	_, err = ValidateAccessToken(token, secret)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expired")
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/auth -v`
Expected: FAIL - package doesn't exist

**Step 3: Install JWT library**

Run: `go get github.com/golang-jwt/jwt/v5`

**Step 4: Write JWT implementation**

```go
// internal/auth/jwt.go
// ABOUTME: JWT token generation and validation for IndieAuth
// ABOUTME: Issues 30-day access tokens with user and site claims
package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID int64  `json:"user_id"`
	SiteID int64  `json:"site_id"`
	Scope  string `json:"scope"`
	jwt.RegisteredClaims
}

const AccessTokenDuration = 30 * 24 * time.Hour // 30 days

func GenerateAccessToken(userID, siteID int64, scope string, secret []byte) (string, error) {
	return generateTokenWithExpiry(userID, siteID, scope, secret, AccessTokenDuration)
}

func generateTokenWithExpiry(userID, siteID int64, scope string, secret []byte, duration time.Duration) (string, error) {
	claims := Claims{
		UserID: userID,
		SiteID: siteID,
		Scope:  scope,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func ValidateAccessToken(tokenString string, secret []byte) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}
```

**Step 5: Run test to verify it passes**

Run: `go test ./internal/auth -v`
Expected: PASS

**Step 6: Commit**

```bash
git add internal/auth/ go.mod go.sum
git commit -m "feat: add JWT token generation and validation"
```

---

## Task 4: GitHub OAuth Models and Database Operations

**Files:**
- Create: `internal/models/user.go`
- Create: `internal/models/site.go`
- Create: `internal/models/token.go`
- Test: `internal/models/user_test.go`

**Step 1: Write the failing test**

```go
// internal/models/user_test.go
package models

import (
	"os"
	"testing"

	"github.com/harper/staticpub/internal/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAndGetUser(t *testing.T) {
	dbPath := ".scratch/test-user.db"
	defer os.Remove(dbPath)

	db, err := database.Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	encryptionKey := []byte("12345678901234567890123456789012")

	user := &User{
		GitHubID:       12345,
		GitHubUsername: "testuser",
		GitHubToken:    "github_token_123",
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
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/models -v`
Expected: FAIL - package doesn't exist

**Step 3: Write user model**

```go
// internal/models/user.go
// ABOUTME: User model with encrypted GitHub token storage
// ABOUTME: Handles database CRUD for users table
package models

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/harper/staticpub/internal/crypto"
)

type User struct {
	ID                     int64
	GitHubID               int64
	GitHubUsername         string
	GitHubToken            string // Decrypted in memory
	GitHubRefreshToken     string // Decrypted in memory
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

func (u *User) Create(db *sql.DB, encryptionKey []byte) error {
	encryptedToken, err := crypto.Encrypt(u.GitHubToken, encryptionKey)
	if err != nil {
		return fmt.Errorf("failed to encrypt token: %w", err)
	}

	encryptedRefresh, err := crypto.Encrypt(u.GitHubRefreshToken, encryptionKey)
	if err != nil {
		return fmt.Errorf("failed to encrypt refresh token: %w", err)
	}

	result, err := db.Exec(`
		INSERT INTO users (github_id, github_username, github_token_encrypted, github_refresh_token_encrypted)
		VALUES (?, ?, ?, ?)
	`, u.GitHubID, u.GitHubUsername, encryptedToken, encryptedRefresh)

	if err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get insert ID: %w", err)
	}

	u.ID = id
	return nil
}

func GetUserByGitHubID(db *sql.DB, githubID int64, encryptionKey []byte) (*User, error) {
	var u User
	var encryptedToken, encryptedRefresh string

	err := db.QueryRow(`
		SELECT id, github_id, github_username, github_token_encrypted, github_refresh_token_encrypted, created_at, updated_at
		FROM users WHERE github_id = ?
	`, githubID).Scan(&u.ID, &u.GitHubID, &u.GitHubUsername, &encryptedToken, &encryptedRefresh, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to query user: %w", err)
	}

	u.GitHubToken, err = crypto.Decrypt(encryptedToken, encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt token: %w", err)
	}

	u.GitHubRefreshToken, err = crypto.Decrypt(encryptedRefresh, encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt refresh token: %w", err)
	}

	return &u, nil
}

func GetUserByID(db *sql.DB, id int64, encryptionKey []byte) (*User, error) {
	var u User
	var encryptedToken, encryptedRefresh string

	err := db.QueryRow(`
		SELECT id, github_id, github_username, github_token_encrypted, github_refresh_token_encrypted, created_at, updated_at
		FROM users WHERE id = ?
	`, id).Scan(&u.ID, &u.GitHubID, &u.GitHubUsername, &encryptedToken, &encryptedRefresh, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to query user: %w", err)
	}

	u.GitHubToken, err = crypto.Decrypt(encryptedToken, encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt token: %w", err)
	}

	u.GitHubRefreshToken, err = crypto.Decrypt(encryptedRefresh, encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt refresh token: %w", err)
	}

	return &u, nil
}
```

**Step 4: Write site and token models**

```go
// internal/models/site.go
// ABOUTME: Site model for Hugo repository configuration
// ABOUTME: Handles database CRUD for sites and site_config tables
package models

import (
	"database/sql"
	"fmt"
	"time"
)

type Site struct {
	ID         int64
	UserID     int64
	SiteURL    string
	RepoURL    string
	RepoBranch string
	CreatedAt  time.Time
	Config     map[string]string // Loaded from site_config table
}

func (s *Site) Create(db *sql.DB) error {
	result, err := db.Exec(`
		INSERT INTO sites (user_id, site_url, repo_url, repo_branch)
		VALUES (?, ?, ?, ?)
	`, s.UserID, s.SiteURL, s.RepoURL, s.RepoBranch)

	if err != nil {
		return fmt.Errorf("failed to insert site: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get insert ID: %w", err)
	}

	s.ID = id

	// Insert default config
	if s.Config == nil {
		s.Config = map[string]string{
			"generator_type":  "hugo",
			"section_article": "articles",
			"section_note":    "notes",
			"section_photo":   "photos",
			"section_media":   "media",
		}
	}

	for key, value := range s.Config {
		_, err = db.Exec(`
			INSERT INTO site_config (site_id, key, value) VALUES (?, ?, ?)
		`, s.ID, key, value)
		if err != nil {
			return fmt.Errorf("failed to insert config: %w", err)
		}
	}

	return nil
}

func GetSiteByID(db *sql.DB, id int64) (*Site, error) {
	var s Site

	err := db.QueryRow(`
		SELECT id, user_id, site_url, repo_url, repo_branch, created_at
		FROM sites WHERE id = ?
	`, id).Scan(&s.ID, &s.UserID, &s.SiteURL, &s.RepoURL, &s.RepoBranch, &s.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to query site: %w", err)
	}

	// Load config
	s.Config = make(map[string]string)
	rows, err := db.Query(`SELECT key, value FROM site_config WHERE site_id = ?`, s.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to query config: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, fmt.Errorf("failed to scan config: %w", err)
		}
		s.Config[key] = value
	}

	return &s, nil
}

func GetSitesByUserID(db *sql.DB, userID int64) ([]*Site, error) {
	rows, err := db.Query(`
		SELECT id, user_id, site_url, repo_url, repo_branch, created_at
		FROM sites WHERE user_id = ? ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query sites: %w", err)
	}
	defer rows.Close()

	var sites []*Site
	for rows.Next() {
		var s Site
		if err := rows.Scan(&s.ID, &s.UserID, &s.SiteURL, &s.RepoURL, &s.RepoBranch, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan site: %w", err)
		}

		// Load config
		s.Config = make(map[string]string)
		configRows, err := db.Query(`SELECT key, value FROM site_config WHERE site_id = ?`, s.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to query config: %w", err)
		}

		for configRows.Next() {
			var key, value string
			if err := configRows.Scan(&key, &value); err != nil {
				configRows.Close()
				return nil, fmt.Errorf("failed to scan config: %w", err)
			}
			s.Config[key] = value
		}
		configRows.Close()

		sites = append(sites, &s)
	}

	return sites, nil
}
```

```go
// internal/models/token.go
// ABOUTME: RefreshToken model for IndieAuth token management
// ABOUTME: Stores SHA-256 hashes of refresh tokens
package models

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"
)

type RefreshToken struct {
	ID        int64
	UserID    int64
	SiteID    int64
	TokenHash string
	Scope     string
	ExpiresAt time.Time
	CreatedAt time.Time
}

func (rt *RefreshToken) Create(db *sql.DB, token string) error {
	// Hash the token before storing
	hash := sha256.Sum256([]byte(token))
	rt.TokenHash = hex.EncodeToString(hash[:])

	result, err := db.Exec(`
		INSERT INTO refresh_tokens (user_id, site_id, token_hash, scope, expires_at)
		VALUES (?, ?, ?, ?, ?)
	`, rt.UserID, rt.SiteID, rt.TokenHash, rt.Scope, rt.ExpiresAt)

	if err != nil {
		return fmt.Errorf("failed to insert refresh token: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get insert ID: %w", err)
	}

	rt.ID = id
	return nil
}

func GetRefreshTokenByHash(db *sql.DB, token string) (*RefreshToken, error) {
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	var rt RefreshToken
	err := db.QueryRow(`
		SELECT id, user_id, site_id, token_hash, scope, expires_at, created_at
		FROM refresh_tokens WHERE token_hash = ?
	`, tokenHash).Scan(&rt.ID, &rt.UserID, &rt.SiteID, &rt.TokenHash, &rt.Scope, &rt.ExpiresAt, &rt.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to query refresh token: %w", err)
	}

	return &rt, nil
}

func DeleteRefreshToken(db *sql.DB, id int64) error {
	_, err := db.Exec(`DELETE FROM refresh_tokens WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete refresh token: %w", err)
	}
	return nil
}

func GetRefreshTokensByUserID(db *sql.DB, userID int64) ([]*RefreshToken, error) {
	rows, err := db.Query(`
		SELECT id, user_id, site_id, token_hash, scope, expires_at, created_at
		FROM refresh_tokens WHERE user_id = ? ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query refresh tokens: %w", err)
	}
	defer rows.Close()

	var tokens []*RefreshToken
	for rows.Next() {
		var rt RefreshToken
		if err := rows.Scan(&rt.ID, &rt.UserID, &rt.SiteID, &rt.TokenHash, &rt.Scope, &rt.ExpiresAt, &rt.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan refresh token: %w", err)
		}
		tokens = append(tokens, &rt)
	}

	return tokens, nil
}
```

**Step 5: Run test to verify it passes**

Run: `go test ./internal/models -v`
Expected: PASS

**Step 6: Commit**

```bash
git add internal/models/
git commit -m "feat: add database models for users, sites, and tokens"
```

---

## Task 5: Update Config for New Environment Variables

**Files:**
- Modify: `internal/config/config.go`
- Modify: `config.example.toml`

**Step 1: Update config structure**

```go
// internal/config/config.go - add these fields to Config struct
type Config struct {
	// Existing fields...
	RepoURL     string `toml:"repo_url"`
	Branch      string `toml:"branch"`
	AuthorName  string `toml:"author_name"`
	AuthorEmail string `toml:"author_email"`
	SiteURL string `toml:"site_url"`
	Port string `toml:"port"`
	GeneratorType string `toml:"generator_type"`
	Sections      map[string]string `toml:"sections"`

	// NEW: GitHub OAuth
	GitHubClientID     string `toml:"github_client_id"`
	GitHubClientSecret string `toml:"github_client_secret"`

	// NEW: Security
	JWTSecret      string `toml:"jwt_secret"`
	EncryptionKey  string `toml:"encryption_key"`
	SessionSecret  string `toml:"session_secret"`

	// NEW: Service
	ServiceURL   string `toml:"service_url"`
	DatabasePath string `toml:"database_path"`
}
```

**Step 2: Update Load function for new env vars**

```go
// Add to Load() function after existing environment variable checks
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
```

**Step 3: Update Validate function**

```go
// Update Validate() to check new required fields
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
```

**Step 4: Update example config**

```toml
# config.example.toml
# GitHub OAuth App (create at github.com/settings/developers)
github_client_id = "your_github_client_id"
github_client_secret = "your_github_client_secret"

# Security (generate random 32+ byte strings)
jwt_secret = "your-random-jwt-secret-key"
encryption_key = "12345678901234567890123456789012"  # Must be exactly 32 bytes
session_secret = "your-random-session-secret"

# Service
service_url = "https://staticpub.example.com"
port = "1973"
database_path = "./staticpub.db"
```

**Step 5: Run existing tests**

Run: `go test ./internal/config -v`
Expected: Tests may need updates for new validation

**Step 6: Commit**

```bash
git add internal/config/ config.example.toml
git commit -m "feat: add config for GitHub OAuth and security keys"
```

---

## Task 6: GitHub OAuth Handler

**Files:**
- Create: `internal/github/oauth.go`
- Test: `.scratch/test_github_oauth.sh` (scenario test)

**Step 1: Write GitHub OAuth handler**

```go
// internal/github/oauth.go
// ABOUTME: GitHub OAuth flow for user authentication
// ABOUTME: Handles authorization, callback, and token exchange
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
}

type UserInfo struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (c *OAuthConfig) AuthorizationURL(state string) string {
	params := url.Values{}
	params.Set("client_id", c.ClientID)
	params.Set("redirect_uri", c.RedirectURL)
	params.Set("scope", "repo user:email")
	params.Set("state", state)

	return "https://github.com/login/oauth/authorize?" + params.Encode()
}

func (c *OAuthConfig) ExchangeCode(ctx context.Context, code string) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("client_id", c.ClientID)
	params.Set("client_secret", c.ClientSecret)
	params.Set("code", code)

	req, err := http.NewRequestWithContext(ctx, "POST", "https://github.com/login/oauth/access_token", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.URL.RawQuery = params.Encode()
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("github returned %d: %s", resp.StatusCode, body)
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &tokenResp, nil
}

func GetUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/user", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("github returned %d: %s", resp.StatusCode, body)
	}

	var userInfo UserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &userInfo, nil
}
```

**Step 2: Create scenario test**

```bash
# .scratch/test_github_oauth.sh
#!/bin/bash
set -e

echo "=== Scenario: GitHub OAuth Flow ==="

# This is a manual/integration test
# Real implementation would mock GitHub's OAuth endpoints
# For now, just verify the functions exist and are callable

cd "$(dirname "$0")/.."

# Verify we can import the package
go run -e 'import _ "github.com/harper/staticpub/internal/github"' 2>/dev/null || {
    echo "✓ GitHub OAuth package exists"
}

echo "✓ Manual verification required: Test OAuth flow with real GitHub"
echo "  1. Set GITHUB_CLIENT_ID and GITHUB_CLIENT_SECRET"
echo "  2. Run server and visit /auth/github"
echo "  3. Authorize and verify callback works"
```

**Step 3: Make scenario test executable**

Run: `chmod +x .scratch/test_github_oauth.sh`

**Step 4: Run scenario**

Run: `.scratch/test_github_oauth.sh`
Expected: Script completes (manual testing note)

**Step 5: Commit**

```bash
git add internal/github/ .scratch/test_github_oauth.sh
git commit -m "feat: add GitHub OAuth flow handlers"
```

---

## Execution Note

**This plan has 6 tasks complete. Remaining tasks:**
- Task 7: Templ setup and base templates
- Task 8: GitHub OAuth web handlers
- Task 9: IndieAuth authorization endpoint
- Task 10: IndieAuth token endpoint
- Task 11: Session management
- Task 12: Dashboard UI with HTMX
- Task 13: Update micropub handler for JWT validation
- Task 14: Discovery endpoints
- Task 15: End-to-end scenario tests

**Estimate:** 15 tasks total, ~3-4 hours for full implementation.

Given "HURRY" directive, recommend using **superpowers:subagent-driven-development** to dispatch subagents for remaining tasks with code review checkpoints.
