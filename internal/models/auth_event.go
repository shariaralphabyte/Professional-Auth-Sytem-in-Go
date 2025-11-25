package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type AuthEvent struct {
	ID          string          `json:"id" db:"id"`
	UserID      *string         `json:"user_id,omitempty" db:"user_id"`
	EventType   string          `json:"event_type" db:"event_type"`
	EventStatus string          `json:"event_status" db:"event_status"`
	IPAddress   string          `json:"ip_address" db:"ip_address"`
	UserAgent   string          `json:"user_agent" db:"user_agent"`
	Metadata    json.RawMessage `json:"metadata,omitempty" db:"metadata"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
}

// Event types
const (
	EventTypeLogin               = "login"
	EventTypeLogout              = "logout"
	EventTypeRegister            = "register"
	EventTypePasswordChange      = "password_change"
	EventTypePasswordReset       = "password_reset"
	EventTypeEmailVerification   = "email_verification"
	EventTypeTokenRefresh        = "token_refresh"
	EventTypeMFAEnroll           = "mfa_enroll"
	EventTypeMFADisable          = "mfa_disable"
	EventTypeSessionRevoke       = "session_revoke"
	EventTypeAccountLock         = "account_lock"
	EventTypeAccountUnlock       = "account_unlock"
	EventTypeOAuthLink           = "oauth_link"
)

// Event statuses
const (
	EventStatusSuccess = "success"
	EventStatusFailure = "failure"
	EventStatusPending = "pending"
)

// JSONB implements the sql.Scanner and driver.Valuer interfaces for JSONB
type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = make(map[string]interface{})
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}
