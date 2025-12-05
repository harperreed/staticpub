// ABOUTME: Discovery endpoint serving IndieAuth meta tags
// ABOUTME: Provides /@username URLs with authorization/token endpoint links
package handlers

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/harper/staticpub/internal/models"
	"github.com/harper/staticpub/internal/templates"
)

type DiscoveryHandler struct {
	DB         *sql.DB
	ServiceURL string
}

func (h *DiscoveryHandler) Show(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")

	// Look up user by username
	user, err := models.GetUserByUsername(h.DB, username)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	templates.Discovery(user.GitHubUsername, h.ServiceURL).Render(r.Context(), w)
}
