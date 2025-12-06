// ABOUTME: Dashboard handler showing user account and site configuration
// ABOUTME: Displays identity URLs, active tokens, and account management
package handlers

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/harper/staticpub/internal/models"
	"github.com/harper/staticpub/internal/session"
	"github.com/harper/staticpub/internal/templates"
)

type DashboardHandler struct {
	SessionStore  *session.Store
	DB            *sql.DB
	EncryptionKey []byte
	ServiceURL    string
}

func (h *DashboardHandler) Show(w http.ResponseWriter, r *http.Request) {
	// Get user from session
	var userID int64
	err := h.SessionStore.Get(r, "user_id", &userID)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	user, err := models.GetUserByID(h.DB, userID, h.EncryptionKey)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	site, err := models.GetSiteByUserID(h.DB, userID)
	if err != nil {
		http.Redirect(w, r, "/setup", http.StatusFound)
		return
	}

	tokens, err := models.ListRefreshTokensByUserID(h.DB, userID)
	if err != nil {
		tokens = []*models.RefreshToken{}
	}

	templates.Dashboard(user, site, tokens, h.ServiceURL).Render(r.Context(), w)
}

func (h *DashboardHandler) Disconnect(w http.ResponseWriter, r *http.Request) {
	// Clear session
	h.SessionStore.Clear(w, r)
	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *DashboardHandler) RevokeToken(w http.ResponseWriter, r *http.Request) {
	// Get user from session
	var userID int64
	err := h.SessionStore.Get(r, "user_id", &userID)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get token ID from URL
	tokenID := chi.URLParam(r, "id")

	// Verify token belongs to this user before deleting
	// Get the token first to check ownership
	token, err := models.GetRefreshTokenByID(h.DB, tokenID)
	if err != nil {
		http.Error(w, "Token not found", http.StatusNotFound)
		return
	}

	if token.UserID != userID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Delete token
	err = models.DeleteRefreshToken(h.DB, tokenID)
	if err != nil {
		http.Error(w, "Failed to revoke token", http.StatusInternalServerError)
		return
	}

	// Return updated token list (HTMX)
	tokens, _ := models.ListRefreshTokensByUserID(h.DB, userID)

	// Render just the token list
	w.Write([]byte(`<div class="space-y-2" id="token-list">`))
	if len(tokens) == 0 {
		w.Write([]byte(`<p class="text-gray-600">No active tokens</p>`))
	} else {
		for _, token := range tokens {
			fmt.Fprintf(w, `<div class="flex items-center justify-between border-b py-2">`)
			fmt.Fprintf(w, `<div>`)
			fmt.Fprintf(w, `<p class="font-medium">Token %d</p>`, token.ID)
			fmt.Fprintf(w, `<p class="text-sm text-gray-600">Created %s</p>`, token.CreatedAt.Format("2006-01-02"))
			fmt.Fprintf(w, `</div>`)
			fmt.Fprintf(w, `<button hx-delete="/tokens/%d" hx-target="#token-list" hx-swap="outerHTML" class="text-red-600 hover:text-red-700 text-sm">Revoke</button>`, token.ID)
			fmt.Fprintf(w, `</div>`)
		}
	}
	w.Write([]byte(`</div>`))
}
