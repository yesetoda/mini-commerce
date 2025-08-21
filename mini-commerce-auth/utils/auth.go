package utils

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt"
)

// ExtractClaimsFromToken extracts claims from a JWT token string using the provided secret.
func ExtractClaimsFromToken(tokenStr, secret string) (map[string]interface{}, error) {
	tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

// GenerateToken generates a JWT token with specified expiration in minutes.
func GenerateToken(uid, email, role, secret string, minute int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"uid": uid,
		"eml": email,
		"rol": role,
		"exp": time.Now().Add(time.Duration(minute) * time.Minute).Unix(),
		"iat": time.Now().Unix(),
	})
	tokenStr, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}
	return tokenStr, nil
}

// GenerateAccessToken generates a short-lived access token (15 minutes).
func GenerateAccessToken(uid, email, role, secret string) (string, error) {
	return GenerateToken(uid, email, role, secret, 24*60)
}

// GenerateRefreshToken generates a long-lived refresh token (7 days).
func GenerateRefreshToken(uid, email, role, secret string) (string, error) {
	return GenerateToken(uid, email, role, secret, 7*24*60)
}
