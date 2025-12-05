// ABOUTME: JWT token generation and validation for IndieAuth
// ABOUTME: Issues 30-day access tokens with user and site claims
package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID int64  `json:"user_id"`
	SiteID int64  `json:"site_id"`
	Scope  string `json:"scope"`
	jwt.RegisteredClaims
}

const AccessTokenDuration = 30 * 24 * time.Hour // 30 days

func GenerateAccessToken(userID, siteID int64, scope string, secret []byte) (string, error) {
	return generateTokenWithExpiry(userID, siteID, scope, secret, AccessTokenDuration)
}

func generateTokenWithExpiry(userID, siteID int64, scope string, secret []byte, duration time.Duration) (string, error) {
	claims := Claims{
		UserID: userID,
		SiteID: siteID,
		Scope:  scope,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func ValidateAccessToken(tokenString string, secret []byte) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}
