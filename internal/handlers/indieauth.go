// ABOUTME: IndieAuth authorization and token endpoints
// ABOUTME: Implements OAuth 2.0 flow for IndieAuth clients
package handlers

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"github.com/harper/staticpub/internal/auth"
	"github.com/harper/staticpub/internal/models"
	"github.com/harper/staticpub/internal/session"
	"github.com/harper/staticpub/internal/templates"
)

type IndieAuthHandler struct {
	SessionStore *session.Store
	DB           *sql.DB
	JWTSecret    []byte
}

func (h *IndieAuthHandler) Authorize(w http.ResponseWriter, r *http.Request) {
	// Check if user is logged in
	var userID int64
	err := h.SessionStore.Get(r, "user_id", &userID)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	if r.Method == "GET" {
		h.showConsent(w, r, userID)
		return
	}

	if r.Method == "POST" {
		h.processConsent(w, r, userID)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func (h *IndieAuthHandler) showConsent(w http.ResponseWriter, r *http.Request, userID int64) {
	clientID := r.URL.Query().Get("client_id")
	scope := r.URL.Query().Get("scope")
	redirectURI := r.URL.Query().Get("redirect_uri")
	state := r.URL.Query().Get("state")

	if clientID == "" {
		http.Error(w, "Missing client_id", http.StatusBadRequest)
		return
	}

	// Get user's site
	site, err := models.GetSiteByUserID(h.DB, userID)
	if err != nil {
		http.Error(w, "No site configured", http.StatusBadRequest)
		return
	}

	templates.Consent(clientID, site.SiteURL, scope, redirectURI, state).Render(r.Context(), w)
}

func (h *IndieAuthHandler) processConsent(w http.ResponseWriter, r *http.Request, userID int64) {
	action := r.FormValue("action")

	if action == "deny" {
		redirectURI := r.FormValue("redirect_uri")
		state := r.FormValue("state")
		http.Redirect(w, r, fmt.Sprintf("%s?error=access_denied&state=%s", redirectURI, state), http.StatusFound)
		return
	}

	// Generate authorization code (short-lived JWT)
	site, err := models.GetSiteByUserID(h.DB, userID)
	if err != nil {
		http.Error(w, "No site configured", http.StatusBadRequest)
		return
	}

	scope := r.FormValue("scope")
	if scope == "" {
		scope = "create update delete media"
	}

	code, err := auth.GenerateAccessToken(userID, site.ID, scope, h.JWTSecret)
	if err != nil {
		http.Error(w, "Failed to generate code", http.StatusInternalServerError)
		return
	}

	// Redirect back to client
	redirectURI := r.FormValue("redirect_uri")
	state := r.FormValue("state")
	http.Redirect(w, r, fmt.Sprintf("%s?code=%s&state=%s", redirectURI, code, state), http.StatusFound)
}

func (h *IndieAuthHandler) Token(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	grantType := r.FormValue("grant_type")

	switch grantType {
	case "authorization_code":
		h.exchangeCode(w, r)
	case "refresh_token":
		h.refreshToken(w, r)
	default:
		http.Error(w, "Unsupported grant_type", http.StatusBadRequest)
	}
}

func (h *IndieAuthHandler) exchangeCode(w http.ResponseWriter, r *http.Request) {
	code := r.FormValue("code")

	// Validate authorization code (it's a JWT)
	claims, err := auth.ValidateAccessToken(code, h.JWTSecret)
	if err != nil {
		http.Error(w, "Invalid code", http.StatusBadRequest)
		return
	}

	// Generate new access token (30 days)
	accessToken, err := auth.GenerateAccessToken(claims.UserID, claims.SiteID, claims.Scope, h.JWTSecret)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Generate refresh token
	refreshTokenString := generateRandomString(64)
	refreshToken := &models.RefreshToken{
		UserID:    claims.UserID,
		SiteID:    claims.SiteID,
		Scope:     claims.Scope,
		ExpiresAt: time.Now().Add(90 * 24 * time.Hour), // 90 days
	}

	err = refreshToken.Create(h.DB, refreshTokenString)
	if err != nil {
		http.Error(w, "Failed to create refresh token", http.StatusInternalServerError)
		return
	}

	// Return tokens
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"access_token":"%s","refresh_token":"%s","token_type":"Bearer","expires_in":2592000}`, accessToken, refreshTokenString)
}

func (h *IndieAuthHandler) refreshToken(w http.ResponseWriter, r *http.Request) {
	refreshTokenString := r.FormValue("refresh_token")

	// Hash the refresh token to look it up
	hash := sha256.Sum256([]byte(refreshTokenString))
	tokenHash := hex.EncodeToString(hash[:])

	// Look up refresh token by hash
	refreshToken, err := models.GetRefreshTokenByHash(h.DB, tokenHash)
	if err != nil {
		http.Error(w, "Invalid refresh token", http.StatusBadRequest)
		return
	}

	// Check expiration
	if time.Now().After(refreshToken.ExpiresAt) {
		http.Error(w, "Refresh token expired", http.StatusBadRequest)
		return
	}

	// Generate new access token
	accessToken, err := auth.GenerateAccessToken(refreshToken.UserID, refreshToken.SiteID, refreshToken.Scope, h.JWTSecret)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Return new access token
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"access_token":"%s","token_type":"Bearer","expires_in":2592000}`, accessToken)
}
