package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndValidateJWT(t *testing.T) {
	secret := []byte("test-secret-key-12345")
	userID := int64(123)
	siteID := int64(456)
	scope := "create update delete media"

	token, err := GenerateAccessToken(userID, siteID, scope, secret)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := ValidateAccessToken(token, secret)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, siteID, claims.SiteID)
	assert.Equal(t, scope, claims.Scope)
}

func TestValidateExpiredToken(t *testing.T) {
	secret := []byte("test-secret-key-12345")
	// Generate token that expires immediately
	token, err := generateTokenWithExpiry(123, 456, "create", secret, -time.Hour)
	require.NoError(t, err)

	_, err = ValidateAccessToken(token, secret)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expired")
}
