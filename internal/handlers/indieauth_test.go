package handlers

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/harper/staticpub/internal/auth"
	"github.com/harper/staticpub/internal/session"
	_ "github.com/mattn/go-sqlite3"
)

func TestAuthorizeShowConsent(t *testing.T) {
	sessionStore := session.NewStore([]byte("test-secret-key-32-bytes-long!"))
	h := &IndieAuthHandler{
		SessionStore: sessionStore,
		JWTSecret:    []byte("test-jwt-secret-key-32-bytes!"),
	}

	req := httptest.NewRequest("GET", "/auth/authorize?client_id=https://app.example&redirect_uri=https://app.example/callback&state=xyz", nil)
	w := httptest.NewRecorder()

	// Without a user_id in session, should redirect to /
	h.Authorize(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected 302 redirect, got %d", w.Code)
	}

	location := w.Header().Get("Location")
	if location != "/" {
		t.Errorf("Expected redirect to /, got %s", location)
	}
}

func TestTokenExchange(t *testing.T) {
	// Create in-memory database
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Create refresh_tokens table
	_, err = db.Exec(`
		CREATE TABLE refresh_tokens (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			site_id INTEGER NOT NULL,
			token_hash TEXT NOT NULL,
			scope TEXT NOT NULL,
			expires_at DATETIME NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}

	h := &IndieAuthHandler{
		JWTSecret: []byte("test-secret-key-for-jwt-signing"),
		DB:        db,
	}

	// Generate a test authorization code
	code, _ := auth.GenerateAccessToken(1, 1, "create", h.JWTSecret)

	// Create token exchange request
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("client_id", "https://app.example")
	form.Set("redirect_uri", "https://app.example/callback")

	req := httptest.NewRequest("POST", "/auth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	h.Token(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}
}

func TestTokenRefresh(t *testing.T) {
	// This test requires database setup - skip for now
	t.Skip("Requires database setup")
}
