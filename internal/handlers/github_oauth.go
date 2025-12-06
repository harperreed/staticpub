// ABOUTME: GitHub OAuth flow handlers for user authentication
// ABOUTME: Handles initiate, callback, and site setup
package handlers

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"math/big"
	"net/http"

	"github.com/harper/staticpub/internal/github"
	"github.com/harper/staticpub/internal/models"
	"github.com/harper/staticpub/internal/session"
	"github.com/harper/staticpub/internal/templates"
)

type GitHubOAuthHandler struct {
	ClientID      string
	ClientSecret  string
	ServiceURL    string
	SessionStore  *session.Store
	DB            *sql.DB
	EncryptionKey []byte
}

func (h *GitHubOAuthHandler) Initiate(w http.ResponseWriter, r *http.Request) {
	// Generate random state
	state := generateRandomString(32)

	// Store state in session
	h.SessionStore.Set(w, r, "oauth_state", state)

	// Generate OAuth URL
	redirectURI := h.ServiceURL + "/auth/github/callback"
	authURL := github.GenerateAuthURL(h.ClientID, redirectURI, state)

	http.Redirect(w, r, authURL, http.StatusFound)
}

func (h *GitHubOAuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	// Verify state
	var storedState string
	err := h.SessionStore.Get(r, "oauth_state", &storedState)
	if err != nil {
		http.Error(w, "Invalid session", http.StatusBadRequest)
		return
	}

	receivedState := r.URL.Query().Get("state")
	if storedState != receivedState {
		http.Error(w, "Invalid state", http.StatusBadRequest)
		return
	}

	// Exchange code for token
	code := r.URL.Query().Get("code")
	ctx := context.Background()
	tokens, err := github.ExchangeCode(ctx, h.ClientID, h.ClientSecret, code)
	if err != nil {
		http.Error(w, "Failed to exchange code", http.StatusInternalServerError)
		return
	}

	// Get user info
	userInfo, err := github.GetUserInfo(ctx, tokens.AccessToken)
	if err != nil {
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}

	// Create or update user
	user := &models.User{
		GitHubID:           userInfo.GitHubID,
		GitHubUsername:     userInfo.Username,
		GitHubToken:        tokens.AccessToken,
		GitHubRefreshToken: tokens.RefreshToken,
	}

	existingUser, err := models.GetUserByGitHubID(h.DB, userInfo.GitHubID, h.EncryptionKey)
	if err == nil {
		// User exists, update tokens
		user.ID = existingUser.ID
		err = user.Update(h.DB, h.EncryptionKey)
	} else {
		// New user, create
		err = user.Create(h.DB, h.EncryptionKey)
	}

	if err != nil {
		http.Error(w, "Failed to save user", http.StatusInternalServerError)
		return
	}

	// Store user ID in session
	h.SessionStore.Set(w, r, "user_id", user.ID)

	// Redirect to setup
	http.Redirect(w, r, "/setup", http.StatusFound)
}

func (h *GitHubOAuthHandler) ShowSetup(w http.ResponseWriter, r *http.Request) {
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

	// Render setup template
	templates.Setup(user.GitHubUsername).Render(r.Context(), w)
}

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			panic(fmt.Sprintf("crypto/rand failed: %v", err))
		}
		b[i] = charset[num.Int64()]
	}
	return string(b)
}
