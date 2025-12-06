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

func DeleteRefreshToken(db *sql.DB, tokenID string) error {
	_, err := db.Exec(`DELETE FROM refresh_tokens WHERE id = ?`, tokenID)
	if err != nil {
		return fmt.Errorf("failed to delete refresh token: %w", err)
	}
	return nil
}

func ListRefreshTokensByUserID(db *sql.DB, userID int64) ([]*RefreshToken, error) {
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

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating refresh token rows: %w", err)
	}

	return tokens, nil
}

// GetRefreshTokensByUserID is deprecated, use ListRefreshTokensByUserID
func GetRefreshTokensByUserID(db *sql.DB, userID int64) ([]*RefreshToken, error) {
	return ListRefreshTokensByUserID(db, userID)
}

// GetRefreshTokenByID retrieves a single refresh token by ID
func GetRefreshTokenByID(db *sql.DB, tokenID string) (*RefreshToken, error) {
	var rt RefreshToken
	err := db.QueryRow(`
		SELECT id, user_id, site_id, token_hash, scope, expires_at, created_at
		FROM refresh_tokens
		WHERE id = ?
	`, tokenID).Scan(&rt.ID, &rt.UserID, &rt.SiteID, &rt.TokenHash, &rt.Scope, &rt.ExpiresAt, &rt.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get refresh token: %w", err)
	}

	return &rt, nil
}
