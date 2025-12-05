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
	ID                 int64
	GitHubID           int64
	GitHubUsername     string
	GitHubToken        string // Decrypted in memory
	GitHubRefreshToken string // Decrypted in memory
	CreatedAt          time.Time
	UpdatedAt          time.Time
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
