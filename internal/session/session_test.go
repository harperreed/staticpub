package session

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSessionSetGet(t *testing.T) {
	store := NewStore([]byte("test-secret-key-32-bytes-long!"))

	// Create request/response
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	// Set value
	err := store.Set(w, req, "user_id", int64(123))
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Get value (use cookies from response)
	req2 := httptest.NewRequest("GET", "/", nil)
	for _, cookie := range w.Result().Cookies() {
		req2.AddCookie(cookie)
	}

	var userID int64
	err = store.Get(req2, "user_id", &userID)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if userID != 123 {
		t.Errorf("Expected 123, got %d", userID)
	}
}

func TestSessionClear(t *testing.T) {
	store := NewStore([]byte("test-secret-key-32-bytes-long!"))

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	// Set value
	store.Set(w, req, "user_id", int64(123))

	// Clear session
	req2 := httptest.NewRequest("GET", "/", nil)
	for _, cookie := range w.Result().Cookies() {
		req2.AddCookie(cookie)
	}
	w2 := httptest.NewRecorder()
	err := store.Clear(w2, req2)
	if err != nil {
		t.Fatalf("Clear failed: %v", err)
	}

	// Try to get value
	req3 := httptest.NewRequest("GET", "/", nil)
	for _, cookie := range w2.Result().Cookies() {
		req3.AddCookie(cookie)
	}

	var userID int64
	err = store.Get(req3, "user_id", &userID)
	if err != http.ErrNoCookie {
		t.Errorf("Expected ErrNoCookie after clear, got: %v", err)
	}
}
