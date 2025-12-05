// ABOUTME: IndieAuth authorization and token endpoints
// ABOUTME: Implements OAuth 2.0 flow for IndieAuth clients
package handlers

import (
	"database/sql"
	"fmt"
	"net/http"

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
	site, _ := models.GetSiteByUserID(h.DB, userID)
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
