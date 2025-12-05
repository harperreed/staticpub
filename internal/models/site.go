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
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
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
		_, err = tx.Exec(`
			INSERT INTO site_config (site_id, key, value) VALUES (?, ?, ?)
		`, s.ID, key, value)
		if err != nil {
			return fmt.Errorf("failed to insert config: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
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

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating config rows: %w", err)
	}

	return &s, nil
}

func GetSiteByUserID(db *sql.DB, userID int64) (*Site, error) {
	site := &Site{}
	err := db.QueryRow(`
		SELECT id, user_id, site_url, repo_url, repo_branch, created_at
		FROM sites
		WHERE user_id = ?
		LIMIT 1
	`, userID).Scan(&site.ID, &site.UserID, &site.SiteURL, &site.RepoURL, &site.RepoBranch, &site.CreatedAt)

	if err != nil {
		return nil, err
	}

	// Load config
	site.Config = make(map[string]string)
	rows, err := db.Query(`SELECT key, value FROM site_config WHERE site_id = ?`, site.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		site.Config[key] = value
	}

	return site, rows.Err()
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

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating site rows: %w", err)
	}

	return sites, nil
}
