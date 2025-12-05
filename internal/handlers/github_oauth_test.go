package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/harper/staticpub/internal/session"
)

func TestGitHubAuthInitiate(t *testing.T) {
	h := &GitHubOAuthHandler{
		ClientID:     "test_client",
		SessionStore: session.NewStore([]byte("test-secret-key-32-bytes-long!")),
	}

	req := httptest.NewRequest("GET", "/auth/github", nil)
	w := httptest.NewRecorder()

	h.Initiate(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected redirect, got %d", w.Code)
	}

	location := w.Header().Get("Location")
	if !strings.Contains(location, "github.com/login/oauth/authorize") {
		t.Errorf("Expected GitHub OAuth URL, got: %s", location)
	}
	if !strings.Contains(location, "client_id=test_client") {
		t.Error("Missing client_id parameter")
	}
}
