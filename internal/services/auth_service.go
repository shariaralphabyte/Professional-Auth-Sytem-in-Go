package services

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/professional-auth-system/internal/config"
	"github.com/professional-auth-system/internal/crypto"
	"github.com/professional-auth-system/internal/database"
	"github.com/professional-auth-system/internal/jwt"
	"github.com/professional-auth-system/internal/models"
	"github.com/professional-auth-system/internal/security"
)

type AuthService struct {
	db              *database.DB
	redis           *database.RedisClient
	config          *config.Config
	passwordHasher  *crypto.PasswordHasher
	jwtManager      *jwt.JWTManager
	bruteForce      *security.BruteForceProtector
	hibpChecker     *security.HIBPChecker
}

func NewAuthService(
	db *database.DB,
	redis *database.RedisClient,
	cfg *config.Config,
	passwordHasher *crypto.PasswordHasher,
	jwtManager *jwt.JWTManager,
	bruteForce *security.BruteForceProtector,
	hibpChecker *security.HIBPChecker,
) *AuthService {
	return &AuthService{
		db:             db,
		redis:          redis,
		config:         cfg,
		passwordHasher: passwordHasher,
		jwtManager:     jwtManager,
		bruteForce:     bruteForce,
		hibpChecker:    hibpChecker,
	}
}

// Register creates a new user account
func (as *AuthService) Register(ctx context.Context, email, password, fullName string) (*models.User, error) {
	// Validate password strength
	if err := as.passwordHasher.ValidatePasswordStrength(password); err != nil {
		return nil, fmt.Errorf("password validation failed: %w", err)
	}

	// Check if password is breached (optional)
	if as.config.Security.EnableHIBPCheck {
		breached, err := as.hibpChecker.IsPasswordBreached(ctx, password)
		if err == nil && breached {
			return nil, fmt.Errorf("password has been found in data breaches, please choose a different password")
		}
	}

	// Check if email already exists
	var exists bool
	err := as.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", email).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("failed to check email existence: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("email already registered")
	}

	// Hash password
	passwordHash, err := as.passwordHasher.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &models.User{
		ID:              uuid.New().String(),
		Email:           email,
		PasswordHash:    passwordHash,
		FullName:        fullName,
		IsEmailVerified: false,
		IsActive:        true,
		IsLocked:        false,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	query := `
		INSERT INTO users (id, email, password_hash, full_name, is_email_verified, is_active, is_locked, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err = as.db.ExecContext(ctx, query,
		user.ID, user.Email, user.PasswordHash, user.FullName,
		user.IsEmailVerified, user.IsActive, user.IsLocked,
		user.CreatedAt, user.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Assign default "user" role
	_, err = as.db.ExecContext(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = 'user'
	`, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to assign default role: %w", err)
	}

	// Log event
	as.logAuthEvent(ctx, user.ID, models.EventTypeRegister, models.EventStatusSuccess, "", "")

	return user, nil
}

// Login authenticates a user and returns tokens
func (as *AuthService) Login(ctx context.Context, email, password string, r *http.Request) (string, string, *models.User, error) {
	ip := security.GetClientIP(r)
	
	fmt.Printf("[DEBUG] Login attempt for email: %s\n", email)

	// Check brute force protection
	locked, ttl, err := as.bruteForce.IsLocked(ctx, email, as.config.Security.MaxFailedLoginAttempts)
	if err != nil {
		fmt.Printf("[DEBUG] Brute force check error: %v\n", err)
		return "", "", nil, fmt.Errorf("failed to check account lock status: %w", err)
	}
	if locked {
		fmt.Printf("[DEBUG] Account locked for %v\n", ttl)
		return "", "", nil, fmt.Errorf("account temporarily locked due to too many failed attempts, try again in %v", ttl.Round(time.Second))
	}

	// Get user
	fmt.Printf("[DEBUG] Getting user by email...\n")
	user, err := as.getUserByEmail(ctx, email)
	if err != nil {
		fmt.Printf("[DEBUG] getUserByEmail error: %v\n", err)
		as.bruteForce.RecordFailedAttempt(ctx, email)
		as.logAuthEvent(ctx, "", models.EventTypeLogin, models.EventStatusFailure, ip, r.UserAgent())
		return "", "", nil, fmt.Errorf("invalid credentials")
	}
	fmt.Printf("[DEBUG] User found: %s, is_active: %v, is_locked: %v, is_email_verified: %v\n", 
		user.Email, user.IsActive, user.IsLocked, user.IsEmailVerified)

	// Check if user is active
	if !user.IsActive {
		fmt.Printf("[DEBUG] User is not active\n")
		return "", "", nil, fmt.Errorf("account is disabled")
	}

	// Check if account is locked
	if user.IsLocked {
		if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
			fmt.Printf("[DEBUG] User is locked until %v\n", user.LockedUntil)
			return "", "", nil, fmt.Errorf("account is locked until %v", user.LockedUntil)
		}
		// Unlock if lock period expired
		as.db.ExecContext(ctx, "UPDATE users SET is_locked = false, locked_until = NULL WHERE id = $1", user.ID)
		user.IsLocked = false
	}

	// Verify password
	fmt.Printf("[DEBUG] Verifying password...\n")
	valid, err := as.passwordHasher.VerifyPassword(password, user.PasswordHash)
	if err != nil {
		fmt.Printf("[DEBUG] Password verification error: %v\n", err)
	}
	fmt.Printf("[DEBUG] Password valid: %v\n", valid)
	if err != nil || !valid {
		as.bruteForce.RecordFailedAttempt(ctx, email)
		as.incrementFailedLoginAttempts(ctx, user.ID)
		as.logAuthEvent(ctx, user.ID, models.EventTypeLogin, models.EventStatusFailure, ip, r.UserAgent())
		return "", "", nil, fmt.Errorf("invalid credentials")
	}

	// Check email verification
	if !user.IsEmailVerified {
		fmt.Printf("[DEBUG] Email not verified\n")
		return "", "", nil, fmt.Errorf("email not verified, please check your email")
	}

	fmt.Printf("[DEBUG] Login successful, generating tokens...\n")

	// Reset failed attempts
	as.bruteForce.ResetFailedAttempts(ctx, email)
	as.resetFailedLoginAttempts(ctx, user.ID)

	// Get user roles
	roles, err := as.getUserRoles(ctx, user.ID)
	if err != nil {
		roles = []string{"user"}
	}

	// Generate access token
	accessToken, err := as.jwtManager.GenerateAccessToken(user.ID, user.Email, roles)
	if err != nil {
		return "", "", nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate refresh token
	refreshToken, err := as.createRefreshToken(ctx, user.ID, r)
	if err != nil {
		return "", "", nil, fmt.Errorf("failed to create refresh token: %w", err)
	}

	// Update last login
	as.db.ExecContext(ctx, "UPDATE users SET last_login_at = $1, last_login_ip = $2 WHERE id = $3",
		time.Now(), ip, user.ID)

	// Log event
	as.logAuthEvent(ctx, user.ID, models.EventTypeLogin, models.EventStatusSuccess, ip, r.UserAgent())

	return accessToken, refreshToken, user, nil
}

// RefreshToken generates new tokens using refresh token
func (as *AuthService) RefreshToken(ctx context.Context, refreshTokenStr string, r *http.Request) (string, string, error) {
	ip := security.GetClientIP(r)

	// Hash the refresh token
	tokenHash := crypto.HashToken(refreshTokenStr)

	// Get refresh token from database
	var rt models.RefreshToken
	query := `
		SELECT id, user_id, jti, is_revoked, expires_at, replaced_by
		FROM refresh_tokens
		WHERE token_hash = $1
	`
	err := as.db.QueryRowContext(ctx, query, tokenHash).Scan(
		&rt.ID, &rt.UserID, &rt.JTI, &rt.IsRevoked, &rt.ExpiresAt, &rt.ReplacedBy,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", "", fmt.Errorf("invalid refresh token")
		}
		return "", "", fmt.Errorf("failed to get refresh token: %w", err)
	}

	// Check if token is revoked
	if rt.IsRevoked {
		// Replay attack detected! Revoke all user sessions
		as.revokeAllUserSessions(ctx, rt.UserID)
		as.logAuthEvent(ctx, rt.UserID, "token_replay_detected", models.EventStatusFailure, ip, r.UserAgent())
		return "", "", fmt.Errorf("token replay detected, all sessions have been revoked")
	}

	// Check if token is expired
	if time.Now().After(rt.ExpiresAt) {
		return "", "", fmt.Errorf("refresh token expired")
	}

	// Get user
	user, err := as.getUserByID(ctx, rt.UserID)
	if err != nil {
		return "", "", fmt.Errorf("user not found")
	}

	// Check if user is active
	if !user.IsActive {
		return "", "", fmt.Errorf("account is disabled")
	}

	// Get user roles
	roles, err := as.getUserRoles(ctx, rt.UserID)
	if err != nil {
		roles = []string{"user"}
	}

	// Generate new access token
	accessToken, err := as.jwtManager.GenerateAccessToken(user.ID, user.Email, roles)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	// Create new refresh token (rotation)
	newRefreshToken, err := as.createRefreshToken(ctx, rt.UserID, r)
	if err != nil {
		return "", "", fmt.Errorf("failed to create refresh token: %w", err)
	}

	// Revoke old refresh token and link to new one
	newTokenHash := crypto.HashToken(newRefreshToken)
	var newTokenID string
	as.db.QueryRowContext(ctx, "SELECT id FROM refresh_tokens WHERE token_hash = $1", newTokenHash).Scan(&newTokenID)

	now := time.Now()
	_, err = as.db.ExecContext(ctx, `
		UPDATE refresh_tokens
		SET is_revoked = true, revoked_at = $1, replaced_by = $2
		WHERE id = $3
	`, now, newTokenID, rt.ID)
	if err != nil {
		return "", "", fmt.Errorf("failed to revoke old token: %w", err)
	}

	// Log event
	as.logAuthEvent(ctx, rt.UserID, models.EventTypeTokenRefresh, models.EventStatusSuccess, ip, r.UserAgent())

	return accessToken, newRefreshToken, nil
}

// Logout revokes the refresh token
func (as *AuthService) Logout(ctx context.Context, refreshTokenStr string) error {
	tokenHash := crypto.HashToken(refreshTokenStr)

	now := time.Now()
	result, err := as.db.ExecContext(ctx, `
		UPDATE refresh_tokens
		SET is_revoked = true, revoked_at = $1
		WHERE token_hash = $2 AND is_revoked = false
	`, now, tokenHash)
	if err != nil {
		return fmt.Errorf("failed to revoke token: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("token not found or already revoked")
	}

	return nil
}

// Helper methods

func (as *AuthService) createRefreshToken(ctx context.Context, userID string, r *http.Request) (string, error) {
	// Generate random token
	plainToken, tokenHash, err := crypto.GenerateAndHashToken(32)
	if err != nil {
		return "", err
	}

	// Parse device info
	deviceInfo := security.ParseUserAgent(r)
	ip := security.GetClientIP(r)

	// Create refresh token record
	rt := &models.RefreshToken{
		ID:         uuid.New().String(),
		UserID:     userID,
		TokenHash:  tokenHash,
		JTI:        uuid.New().String(),
		DeviceName: deviceInfo.DeviceName,
		DeviceType: deviceInfo.DeviceType,
		Browser:    deviceInfo.Browser,
		OS:         deviceInfo.OS,
		IPAddress:  ip,
		UserAgent:  deviceInfo.UserAgent,
		IsRevoked:  false,
		ExpiresAt:  time.Now().Add(as.config.JWT.RefreshTokenDuration),
		CreatedAt:  time.Now(),
		LastUsedAt: time.Now(),
	}

	query := `
		INSERT INTO refresh_tokens (id, user_id, token_hash, jti, device_name, device_type, browser, os, ip_address, user_agent, is_revoked, expires_at, created_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`
	_, err = as.db.ExecContext(ctx, query,
		rt.ID, rt.UserID, rt.TokenHash, rt.JTI, rt.DeviceName, rt.DeviceType,
		rt.Browser, rt.OS, rt.IPAddress, rt.UserAgent, rt.IsRevoked,
		rt.ExpiresAt, rt.CreatedAt, rt.LastUsedAt,
	)
	if err != nil {
		return "", fmt.Errorf("failed to save refresh token: %w", err)
	}

	return plainToken, nil
}

func (as *AuthService) getUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, email, password_hash, full_name, is_email_verified, is_active, is_locked, locked_until, failed_login_attempts, last_login_at, last_login_ip, created_at, updated_at
		FROM users WHERE email = $1
	`
	err := as.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.FullName,
		&user.IsEmailVerified, &user.IsActive, &user.IsLocked, &user.LockedUntil,
		&user.FailedLoginAttempts, &user.LastLoginAt, &user.LastLoginIP,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (as *AuthService) getUserByID(ctx context.Context, userID string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, email, password_hash, full_name, is_email_verified, is_active, is_locked, locked_until, failed_login_attempts, last_login_at, last_login_ip, created_at, updated_at
		FROM users WHERE id = $1
	`
	err := as.db.QueryRowContext(ctx, query, userID).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.FullName,
		&user.IsEmailVerified, &user.IsActive, &user.IsLocked, &user.LockedUntil,
		&user.FailedLoginAttempts, &user.LastLoginAt, &user.LastLoginIP,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (as *AuthService) getUserRoles(ctx context.Context, userID string) ([]string, error) {
	query := `
		SELECT r.name
		FROM roles r
		INNER JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
	`
	rows, err := as.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			continue
		}
		roles = append(roles, role)
	}

	return roles, nil
}

func (as *AuthService) incrementFailedLoginAttempts(ctx context.Context, userID string) {
	as.db.ExecContext(ctx, `
		UPDATE users
		SET failed_login_attempts = failed_login_attempts + 1
		WHERE id = $1
	`, userID)

	// Lock account if too many attempts
	as.db.ExecContext(ctx, `
		UPDATE users
		SET is_locked = true, locked_until = $1
		WHERE id = $2 AND failed_login_attempts >= $3
	`, time.Now().Add(as.config.Security.AccountLockoutDuration), userID, as.config.Security.MaxFailedLoginAttempts)
}

func (as *AuthService) resetFailedLoginAttempts(ctx context.Context, userID string) {
	as.db.ExecContext(ctx, "UPDATE users SET failed_login_attempts = 0 WHERE id = $1", userID)
}

func (as *AuthService) revokeAllUserSessions(ctx context.Context, userID string) {
	now := time.Now()
	as.db.ExecContext(ctx, `
		UPDATE refresh_tokens
		SET is_revoked = true, revoked_at = $1
		WHERE user_id = $2 AND is_revoked = false
	`, now, userID)
}

func (as *AuthService) logAuthEvent(ctx context.Context, userID, eventType, status, ip, userAgent string) {
	var userIDPtr *string
	if userID != "" {
		userIDPtr = &userID
	}

	as.db.ExecContext(ctx, `
		INSERT INTO auth_events (id, user_id, event_type, event_status, ip_address, user_agent, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, uuid.New().String(), userIDPtr, eventType, status, ip, userAgent, time.Now())
}
