package crypto

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"

	"strings"

	"golang.org/x/crypto/argon2"

	"github.com/professional-auth-system/internal/config"
)

type PasswordHasher struct {
	config *config.PasswordConfig
}

func NewPasswordHasher(cfg *config.PasswordConfig) *PasswordHasher {
	return &PasswordHasher{config: cfg}
}

// HashPassword generates an Argon2id hash of the password
func (ph *PasswordHasher) HashPassword(password string) (string, error) {
	// Generate random salt
	salt := make([]byte, ph.config.Argon2SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	// Generate hash
	hash := argon2.IDKey(
		[]byte(password),
		salt,
		ph.config.Argon2Iterations,
		ph.config.Argon2Memory,
		ph.config.Argon2Parallelism,
		ph.config.Argon2KeyLength,
	)

	// Encode hash and salt
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)
	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)

	// Format: $argon2id$v=19$m=65536,t=3,p=2$salt$hash
	return fmt.Sprintf(
		"$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		ph.config.Argon2Memory,
		ph.config.Argon2Iterations,
		ph.config.Argon2Parallelism,
		encodedSalt,
		encodedHash,
	), nil
}

// VerifyPassword checks if the password matches the hash
func (ph *PasswordHasher) VerifyPassword(password, encodedHash string) (bool, error) {
	// Parse the encoded hash
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false, fmt.Errorf("invalid hash format")
	}

	if parts[1] != "argon2id" {
		return false, fmt.Errorf("unsupported algorithm: %s", parts[1])
	}

	if parts[2] != "v=19" {
		return false, fmt.Errorf("unsupported version: %s", parts[2])
	}

	var memory, iterations uint32
	var parallelism uint8
	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism)
	if err != nil {
		return false, fmt.Errorf("invalid parameters format: %w", err)
	}

	encodedSalt := parts[4]
	storedHash := parts[5]

	// Decode salt
	salt, err := base64.RawStdEncoding.DecodeString(encodedSalt)
	if err != nil {
		return false, fmt.Errorf("failed to decode salt: %w", err)
	}

	// Decode stored hash
	decodedHash, err := base64.RawStdEncoding.DecodeString(storedHash)
	if err != nil {
		return false, fmt.Errorf("failed to decode hash: %w", err)
	}

	// Generate hash with same parameters
	computedHash := argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		parallelism,
		uint32(len(decodedHash)),
	)

	// Constant-time comparison
	return subtle.ConstantTimeCompare(decodedHash, computedHash) == 1, nil
}

// ValidatePasswordStrength checks if password meets minimum requirements
func (ph *PasswordHasher) ValidatePasswordStrength(password string) error {
	if len(password) < ph.config.MinLength {
		return fmt.Errorf("password must be at least %d characters long", ph.config.MinLength)
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasNumber  bool
		hasSpecial bool
	)

	for _, char := range password {
		switch {
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= 'a' && char <= 'z':
			hasLower = true
		case char >= '0' && char <= '9':
			hasNumber = true
		case char >= '!' && char <= '/' || char >= ':' && char <= '@' || char >= '[' && char <= '`' || char >= '{' && char <= '~':
			hasSpecial = true
		}
	}

	if !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}
	if !hasNumber {
		return fmt.Errorf("password must contain at least one number")
	}
	if !hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}

	return nil
}
