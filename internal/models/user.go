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

	var encryptedRefresh sql.NullString
	if u.GitHubRefreshToken != "" {
		encrypted, err := crypto.Encrypt(u.GitHubRefreshToken, encryptionKey)
		if err != nil {
			return fmt.Errorf("failed to encrypt refresh token: %w", err)
		}
		encryptedRefresh = sql.NullString{String: encrypted, Valid: true}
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
	var encryptedToken string
	var encryptedRefresh sql.NullString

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

	if encryptedRefresh.Valid {
		u.GitHubRefreshToken, err = crypto.Decrypt(encryptedRefresh.String, encryptionKey)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt refresh token: %w", err)
		}
	}

	return &u, nil
}

func GetUserByID(db *sql.DB, id int64, encryptionKey []byte) (*User, error) {
	var u User
	var encryptedToken string
	var encryptedRefresh sql.NullString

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

	if encryptedRefresh.Valid {
		u.GitHubRefreshToken, err = crypto.Decrypt(encryptedRefresh.String, encryptionKey)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt refresh token: %w", err)
		}
	}

	return &u, nil
}

func (u *User) Update(db *sql.DB, encryptionKey []byte) error {
	encryptedToken, err := crypto.Encrypt(u.GitHubToken, encryptionKey)
	if err != nil {
		return fmt.Errorf("failed to encrypt token: %w", err)
	}

	var encryptedRefresh sql.NullString
	if u.GitHubRefreshToken != "" {
		encrypted, err := crypto.Encrypt(u.GitHubRefreshToken, encryptionKey)
		if err != nil {
			return fmt.Errorf("failed to encrypt refresh token: %w", err)
		}
		encryptedRefresh = sql.NullString{String: encrypted, Valid: true}
	}

	_, err = db.Exec(`
		UPDATE users
		SET github_token_encrypted = ?,
		    github_refresh_token_encrypted = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, encryptedToken, encryptedRefresh, u.ID)

	return err
}

func GetUserByUsername(db *sql.DB, username string) (*User, error) {
	user := &User{}
	err := db.QueryRow(`
		SELECT id, github_id, github_username, created_at, updated_at
		FROM users
		WHERE github_username = ?
	`, username).Scan(&user.ID, &user.GitHubID, &user.GitHubUsername, &user.CreatedAt, &user.UpdatedAt)

	return user, err
}
