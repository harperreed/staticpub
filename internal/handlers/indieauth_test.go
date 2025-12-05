package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/harper/staticpub/internal/session"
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
