package models

import (
	"time"
)

type User struct {
	ID                  string     `json:"id" db:"id"`
	Email               string     `json:"email" db:"email"`
	PasswordHash        string     `json:"-" db:"password_hash"`
	FullName            string     `json:"full_name" db:"full_name"`
	IsEmailVerified     bool       `json:"is_email_verified" db:"is_email_verified"`
	IsActive            bool       `json:"is_active" db:"is_active"`
	IsLocked            bool       `json:"is_locked" db:"is_locked"`
	LockedUntil         *time.Time `json:"locked_until,omitempty" db:"locked_until"`
	FailedLoginAttempts int        `json:"-" db:"failed_login_attempts"`
	LastLoginAt         *time.Time `json:"last_login_at,omitempty" db:"last_login_at"`
	LastLoginIP         *string    `json:"last_login_ip,omitempty" db:"last_login_ip"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at" db:"updated_at"`
}

type UserWithRoles struct {
	User
	Roles []string `json:"roles"`
}

// SafeUser returns user data safe for API responses (no sensitive fields)
func (u *User) SafeUser() map[string]interface{} {
	return map[string]interface{}{
		"id":                u.ID,
		"email":             u.Email,
		"full_name":         u.FullName,
		"is_email_verified": u.IsEmailVerified,
		"is_active":         u.IsActive,
		"last_login_at":     u.LastLoginAt,
		"created_at":        u.CreatedAt,
	}
}
