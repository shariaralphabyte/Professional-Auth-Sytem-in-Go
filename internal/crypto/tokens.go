package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// GenerateSecureToken generates a cryptographically secure random token
func GenerateSecureToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random token: %w", err)
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// HashToken creates a SHA-256 hash of the token for storage
func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// GenerateAndHashToken generates a token and returns both the plain and hashed versions
func GenerateAndHashToken(length int) (plainToken, hashedToken string, err error) {
	plainToken, err = GenerateSecureToken(length)
	if err != nil {
		return "", "", err
	}
	hashedToken = HashToken(plainToken)
	return plainToken, hashedToken, nil
}
