package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type MFACredential struct {
	ID             string          `json:"id" db:"id"`
	UserID         string          `json:"user_id" db:"user_id"`
	MFAType        string          `json:"mfa_type" db:"mfa_type"`
	Secret         string          `json:"-" db:"secret"`
	CredentialData json.RawMessage `json:"credential_data,omitempty" db:"credential_data"`
	BackupCodes    StringArray     `json:"-" db:"backup_codes"`
	IsActive       bool            `json:"is_active" db:"is_active"`
	VerifiedAt     *time.Time      `json:"verified_at,omitempty" db:"verified_at"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at" db:"updated_at"`
}

// MFA types
const (
	MFATypeTOTP     = "totp"
	MFATypeWebAuthn = "webauthn"
	MFATypeSMS      = "sms"
	MFATypeEmail    = "email"
)

type OAuthConnection struct {
	ID             string          `json:"id" db:"id"`
	UserID         string          `json:"user_id" db:"user_id"`
	Provider       string          `json:"provider" db:"provider"`
	ProviderUserID string          `json:"provider_user_id" db:"provider_user_id"`
	AccessToken    string          `json:"-" db:"access_token"`
	RefreshToken   string          `json:"-" db:"refresh_token"`
	TokenExpiresAt *time.Time      `json:"token_expires_at,omitempty" db:"token_expires_at"`
	ProfileData    json.RawMessage `json:"profile_data,omitempty" db:"profile_data"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at" db:"updated_at"`
}

// OAuth providers
const (
	OAuthProviderGoogle = "google"
	OAuthProviderGitHub = "github"
	OAuthProviderApple  = "apple"
)

// StringArray implements sql.Scanner and driver.Valuer for string arrays
type StringArray []string

func (s StringArray) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil
	}
	return json.Marshal(s)
}

func (s *StringArray) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, s)
}
