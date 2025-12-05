// ABOUTME: JWT authentication middleware for protected endpoints
// ABOUTME: Validates bearer tokens and loads user/site context
package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"strings"

	"github.com/harper/staticpub/internal/auth"
	"github.com/harper/staticpub/internal/models"
)

type contextKey string

const (
	UserContextKey contextKey = "user"
	SiteContextKey contextKey = "site"
)

func RequireAuth(jwtSecret []byte, db *sql.DB, encryptionKey []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract bearer token
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Missing authorization header", http.StatusUnauthorized)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
				return
			}

			token := parts[1]

			// Validate JWT
			claims, err := auth.ValidateAccessToken(token, jwtSecret)
			if err != nil {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			// Load user
			user, err := models.GetUserByID(db, claims.UserID, encryptionKey)
			if err != nil {
				http.Error(w, "User not found", http.StatusUnauthorized)
				return
			}

			// Load site
			site, err := models.GetSiteByID(db, claims.SiteID)
			if err != nil {
				http.Error(w, "Site not found", http.StatusUnauthorized)
				return
			}

			// Add to context
			ctx := context.WithValue(r.Context(), UserContextKey, user)
			ctx = context.WithValue(ctx, SiteContextKey, site)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
