// ABOUTME: GitHub OAuth integration handler for authorization flow.
// ABOUTME: Manages authorization URLs, code exchange, user info fetching, and token refresh.
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// TokenResponse represents the response from GitHub's token endpoint.
type TokenResponse struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
}

// UserInfo represents GitHub user information.
type UserInfo struct {
	GitHubID int64
	Username string
}

// GenerateAuthURL generates a GitHub OAuth authorization URL.
func GenerateAuthURL(clientID, redirectURI, state string) string {
	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("state", state)
	params.Set("scope", "repo")

	return fmt.Sprintf("https://github.com/login/oauth/authorize?%s", params.Encode())
}

// ExchangeCode exchanges an authorization code for an access token.
func ExchangeCode(ctx context.Context, clientID, clientSecret, code string, baseURL ...string) (*TokenResponse, error) {
	tokenURL := "https://github.com/login/oauth/access_token"
	if len(baseURL) > 0 && baseURL[0] != "" {
		tokenURL = baseURL[0] + "/login/oauth/access_token"
	}

	data := url.Values{}
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("code", code)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "staticpub")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token exchange failed with status %d: %s", resp.StatusCode, string(body))
	}

	contentType := resp.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/json") {
		var jsonResp struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			ExpiresIn    int    `json:"expires_in"`
			Error        string `json:"error"`
			ErrorDesc    string `json:"error_description"`
		}

		if err := json.Unmarshal(body, &jsonResp); err != nil {
			return nil, fmt.Errorf("failed to parse JSON response: %w", err)
		}

		if jsonResp.Error != "" {
			return nil, fmt.Errorf("GitHub error: %s - %s", jsonResp.Error, jsonResp.ErrorDesc)
		}

		return &TokenResponse{
			AccessToken:  jsonResp.AccessToken,
			RefreshToken: jsonResp.RefreshToken,
			ExpiresIn:    jsonResp.ExpiresIn,
		}, nil
	}

	values, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, fmt.Errorf("failed to parse form-encoded response: %w", err)
	}

	if errMsg := values.Get("error"); errMsg != "" {
		return nil, fmt.Errorf("GitHub error: %s - %s", errMsg, values.Get("error_description"))
	}

	expiresIn := 0
	if expiresInStr := values.Get("expires_in"); expiresInStr != "" {
		if parsed, err := strconv.Atoi(expiresInStr); err == nil {
			expiresIn = parsed
		}
	}

	return &TokenResponse{
		AccessToken:  values.Get("access_token"),
		RefreshToken: values.Get("refresh_token"),
		ExpiresIn:    expiresIn,
	}, nil
}

// GetUserInfo fetches GitHub user information using an access token.
func GetUserInfo(ctx context.Context, accessToken string, baseURL ...string) (*UserInfo, error) {
	userURL := "https://api.github.com/user"
	if len(baseURL) > 0 && baseURL[0] != "" {
		userURL = baseURL[0] + "/user"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, userURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))
	req.Header.Set("User-Agent", "staticpub")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user info request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var userResp struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
	}

	if err := json.Unmarshal(body, &userResp); err != nil {
		return nil, fmt.Errorf("failed to parse user response: %w", err)
	}

	return &UserInfo{
		GitHubID: userResp.ID,
		Username: userResp.Login,
	}, nil
}

// RefreshToken refreshes an expired access token.
func RefreshToken(ctx context.Context, clientID, clientSecret, refreshToken string, baseURL ...string) (*TokenResponse, error) {
	tokenURL := "https://github.com/login/oauth/access_token"
	if len(baseURL) > 0 && baseURL[0] != "" {
		tokenURL = baseURL[0] + "/login/oauth/access_token"
	}

	data := url.Values{}
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("refresh_token", refreshToken)
	data.Set("grant_type", "refresh_token")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "staticpub")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token refresh failed with status %d: %s", resp.StatusCode, string(body))
	}

	contentType := resp.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/json") {
		var jsonResp struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			ExpiresIn    int    `json:"expires_in"`
			Error        string `json:"error"`
			ErrorDesc    string `json:"error_description"`
		}

		if err := json.Unmarshal(body, &jsonResp); err != nil {
			return nil, fmt.Errorf("failed to parse JSON response: %w", err)
		}

		if jsonResp.Error != "" {
			return nil, fmt.Errorf("GitHub error: %s - %s", jsonResp.Error, jsonResp.ErrorDesc)
		}

		return &TokenResponse{
			AccessToken:  jsonResp.AccessToken,
			RefreshToken: jsonResp.RefreshToken,
			ExpiresIn:    jsonResp.ExpiresIn,
		}, nil
	}

	values, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, fmt.Errorf("failed to parse form-encoded response: %w", err)
	}

	if errMsg := values.Get("error"); errMsg != "" {
		return nil, fmt.Errorf("GitHub error: %s - %s", errMsg, values.Get("error_description"))
	}

	expiresIn := 0
	if expiresInStr := values.Get("expires_in"); expiresInStr != "" {
		if parsed, err := strconv.Atoi(expiresInStr); err == nil {
			expiresIn = parsed
		}
	}

	return &TokenResponse{
		AccessToken:  values.Get("access_token"),
		RefreshToken: values.Get("refresh_token"),
		ExpiresIn:    expiresIn,
	}, nil
}
