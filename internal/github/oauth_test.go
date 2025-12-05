// ABOUTME: Test suite for GitHub OAuth integration handler.
// ABOUTME: Tests authorization URL generation, code exchange, user info fetching, and token refresh.
package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestGenerateAuthURL(t *testing.T) {
	clientID := "test_client_id"
	redirectURI := "https://example.com/callback"
	state := "random_state_value"

	authURL := GenerateAuthURL(clientID, redirectURI, state)

	parsedURL, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("Failed to parse auth URL: %v", err)
	}

	if parsedURL.Scheme != "https" {
		t.Errorf("Expected https scheme, got %s", parsedURL.Scheme)
	}

	if parsedURL.Host != "github.com" {
		t.Errorf("Expected github.com host, got %s", parsedURL.Host)
	}

	if parsedURL.Path != "/login/oauth/authorize" {
		t.Errorf("Expected path /login/oauth/authorize, got %s", parsedURL.Path)
	}

	query := parsedURL.Query()
	if query.Get("client_id") != clientID {
		t.Errorf("Expected client_id %s, got %s", clientID, query.Get("client_id"))
	}

	if query.Get("redirect_uri") != redirectURI {
		t.Errorf("Expected redirect_uri %s, got %s", redirectURI, query.Get("redirect_uri"))
	}

	if query.Get("state") != state {
		t.Errorf("Expected state %s, got %s", state, query.Get("state"))
	}

	if query.Get("scope") != "repo" {
		t.Errorf("Expected scope 'repo', got %s", query.Get("scope"))
	}
}

func TestExchangeCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/login/oauth/access_token" {
			t.Errorf("Expected path /login/oauth/access_token, got %s", r.URL.Path)
		}

		if r.Method != http.MethodPost {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		if err := r.ParseForm(); err != nil {
			t.Fatalf("Failed to parse form: %v", err)
		}

		if r.Form.Get("client_id") != "test_client" {
			t.Errorf("Expected client_id test_client, got %s", r.Form.Get("client_id"))
		}

		if r.Form.Get("client_secret") != "test_secret" {
			t.Errorf("Expected client_secret test_secret, got %s", r.Form.Get("client_secret"))
		}

		if r.Form.Get("code") != "test_code" {
			t.Errorf("Expected code test_code, got %s", r.Form.Get("code"))
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token":  "test_access_token",
			"refresh_token": "test_refresh_token",
			"expires_in":    3600,
		})
	}))
	defer server.Close()

	ctx := context.Background()
	token, err := ExchangeCode(ctx, "test_client", "test_secret", "test_code", server.URL)
	if err != nil {
		t.Fatalf("ExchangeCode failed: %v", err)
	}

	if token.AccessToken != "test_access_token" {
		t.Errorf("Expected access token test_access_token, got %s", token.AccessToken)
	}

	if token.RefreshToken != "test_refresh_token" {
		t.Errorf("Expected refresh token test_refresh_token, got %s", token.RefreshToken)
	}

	if token.ExpiresIn != 3600 {
		t.Errorf("Expected expires_in 3600, got %d", token.ExpiresIn)
	}
}

func TestExchangeCodeFormEncoded(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
		w.Write([]byte("access_token=form_access_token&refresh_token=form_refresh_token&expires_in=7200"))
	}))
	defer server.Close()

	ctx := context.Background()
	token, err := ExchangeCode(ctx, "test_client", "test_secret", "test_code", server.URL)
	if err != nil {
		t.Fatalf("ExchangeCode failed: %v", err)
	}

	if token.AccessToken != "form_access_token" {
		t.Errorf("Expected access token form_access_token, got %s", token.AccessToken)
	}

	if token.RefreshToken != "form_refresh_token" {
		t.Errorf("Expected refresh token form_refresh_token, got %s", token.RefreshToken)
	}

	if token.ExpiresIn != 7200 {
		t.Errorf("Expected expires_in 7200, got %d", token.ExpiresIn)
	}
}

func TestGetUserInfo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/user" {
			t.Errorf("Expected path /user, got %s", r.URL.Path)
		}

		if r.Method != http.MethodGet {
			t.Errorf("Expected GET method, got %s", r.Method)
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader != "Bearer test_token" {
			t.Errorf("Expected Authorization 'Bearer test_token', got %s", authHeader)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":    int64(12345),
			"login": "testuser",
		})
	}))
	defer server.Close()

	ctx := context.Background()
	userInfo, err := GetUserInfo(ctx, "test_token", server.URL)
	if err != nil {
		t.Fatalf("GetUserInfo failed: %v", err)
	}

	if userInfo.GitHubID != 12345 {
		t.Errorf("Expected GitHubID 12345, got %d", userInfo.GitHubID)
	}

	if userInfo.Username != "testuser" {
		t.Errorf("Expected Username testuser, got %s", userInfo.Username)
	}
}

func TestRefreshToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/login/oauth/access_token" {
			t.Errorf("Expected path /login/oauth/access_token, got %s", r.URL.Path)
		}

		if r.Method != http.MethodPost {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		if err := r.ParseForm(); err != nil {
			t.Fatalf("Failed to parse form: %v", err)
		}

		if r.Form.Get("client_id") != "test_client" {
			t.Errorf("Expected client_id test_client, got %s", r.Form.Get("client_id"))
		}

		if r.Form.Get("client_secret") != "test_secret" {
			t.Errorf("Expected client_secret test_secret, got %s", r.Form.Get("client_secret"))
		}

		if r.Form.Get("refresh_token") != "test_refresh" {
			t.Errorf("Expected refresh_token test_refresh, got %s", r.Form.Get("refresh_token"))
		}

		if r.Form.Get("grant_type") != "refresh_token" {
			t.Errorf("Expected grant_type refresh_token, got %s", r.Form.Get("grant_type"))
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token":  "new_access_token",
			"refresh_token": "new_refresh_token",
			"expires_in":    3600,
		})
	}))
	defer server.Close()

	ctx := context.Background()
	token, err := RefreshToken(ctx, "test_client", "test_secret", "test_refresh", server.URL)
	if err != nil {
		t.Fatalf("RefreshToken failed: %v", err)
	}

	if token.AccessToken != "new_access_token" {
		t.Errorf("Expected access token new_access_token, got %s", token.AccessToken)
	}

	if token.RefreshToken != "new_refresh_token" {
		t.Errorf("Expected refresh token new_refresh_token, got %s", token.RefreshToken)
	}

	if token.ExpiresIn != 3600 {
		t.Errorf("Expected expires_in 3600, got %d", token.ExpiresIn)
	}
}

func TestExchangeCodeError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":             "bad_verification_code",
			"error_description": "The code passed is incorrect or expired.",
		})
	}))
	defer server.Close()

	ctx := context.Background()
	_, err := ExchangeCode(ctx, "test_client", "test_secret", "bad_code", server.URL)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
}

func TestGetUserInfoError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Bad credentials",
		})
	}))
	defer server.Close()

	ctx := context.Background()
	_, err := GetUserInfo(ctx, "invalid_token", server.URL)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
}

func TestRefreshTokenFormEncoded(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
		w.Write([]byte("access_token=form_new_token&refresh_token=form_new_refresh&expires_in=7200"))
	}))
	defer server.Close()

	ctx := context.Background()
	token, err := RefreshToken(ctx, "test_client", "test_secret", "test_refresh", server.URL)
	if err != nil {
		t.Fatalf("RefreshToken failed: %v", err)
	}

	if token.AccessToken != "form_new_token" {
		t.Errorf("Expected access token form_new_token, got %s", token.AccessToken)
	}

	if token.RefreshToken != "form_new_refresh" {
		t.Errorf("Expected refresh token form_new_refresh, got %s", token.RefreshToken)
	}

	if token.ExpiresIn != 7200 {
		t.Errorf("Expected expires_in 7200, got %d", token.ExpiresIn)
	}
}

func TestRefreshTokenError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":             "invalid_grant",
			"error_description": "The refresh_token is invalid or expired.",
		})
	}))
	defer server.Close()

	ctx := context.Background()
	_, err := RefreshToken(ctx, "test_client", "test_secret", "bad_refresh", server.URL)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
}
