package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/professional-auth-system/internal/config"
	"github.com/professional-auth-system/internal/crypto"
	"github.com/professional-auth-system/internal/database"
	"github.com/professional-auth-system/internal/models"
)

type UserService struct {
	db             *database.DB
	config         *config.Config
	passwordHasher *crypto.PasswordHasher
	authService    *AuthService
}

func NewUserService(
	db *database.DB,
	cfg *config.Config,
	passwordHasher *crypto.PasswordHasher,
	authService *AuthService,
) *UserService {
	return &UserService{
		db:             db,
		config:         cfg,
		passwordHasher: passwordHasher,
		authService:    authService,
	}
}

// CreateEmailVerificationToken creates a token for email verification
func (us *UserService) CreateEmailVerificationToken(ctx context.Context, userID string) (string, error) {
	plainToken, tokenHash, err := crypto.GenerateAndHashToken(32)
	if err != nil {
		return "", err
	}

	expiresAt := time.Now().Add(us.config.Security.EmailVerificationExpiry)

	query := `
		INSERT INTO email_verification_tokens (id, user_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err = us.db.ExecContext(ctx, query,
		uuid.New().String(), userID, tokenHash, expiresAt, time.Now(),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create verification token: %w", err)
	}

	return plainToken, nil
}

// VerifyEmail verifies user's email with token
func (us *UserService) VerifyEmail(ctx context.Context, token string) error {
	tokenHash := crypto.HashToken(token)

	// Get token from database
	var tokenID, userID string
	var expiresAt time.Time
	var usedAt *time.Time

	query := `SELECT id, user_id, expires_at, used_at FROM email_verification_tokens WHERE token_hash = $1`
	err := us.db.QueryRowContext(ctx, query, tokenHash).Scan(&tokenID, &userID, &expiresAt, &usedAt)
	if err != nil {
		return fmt.Errorf("invalid verification token")
	}

	// Check if already used
	if usedAt != nil {
		return fmt.Errorf("verification token already used")
	}

	// Check if expired
	if time.Now().After(expiresAt) {
		return fmt.Errorf("verification token expired")
	}

	// Mark token as used
	now := time.Now()
	_, err = us.db.ExecContext(ctx, `UPDATE email_verification_tokens SET used_at = $1 WHERE id = $2`, now, tokenID)
	if err != nil {
		return fmt.Errorf("failed to mark token as used: %w", err)
	}

	// Update user
	_, err = us.db.ExecContext(ctx, `UPDATE users SET is_email_verified = true WHERE id = $1`, userID)
	if err != nil {
		return fmt.Errorf("failed to verify email: %w", err)
	}

	// Log event
	us.authService.logAuthEvent(ctx, userID, models.EventTypeEmailVerification, models.EventStatusSuccess, "", "")

	return nil
}

// RequestPasswordReset creates a password reset token
func (us *UserService) RequestPasswordReset(ctx context.Context, email, ip string) (string, error) {
	// Get user
	user, err := us.authService.getUserByEmail(ctx, email)
	if err != nil {
		// Don't reveal if email exists
		return "", nil
	}

	plainToken, tokenHash, err := crypto.GenerateAndHashToken(32)
	if err != nil {
		return "", err
	}

	expiresAt := time.Now().Add(us.config.Security.PasswordResetExpiry)

	query := `
		INSERT INTO password_reset_tokens (id, user_id, token_hash, expires_at, ip_address, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err = us.db.ExecContext(ctx, query,
		uuid.New().String(), user.ID, tokenHash, expiresAt, ip, time.Now(),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create reset token: %w", err)
	}

	return plainToken, nil
}

// ConfirmPasswordReset resets password using token
func (us *UserService) ConfirmPasswordReset(ctx context.Context, token, newPassword string) error {
	// Validate new password
	if err := us.passwordHasher.ValidatePasswordStrength(newPassword); err != nil {
		return fmt.Errorf("password validation failed: %w", err)
	}

	tokenHash := crypto.HashToken(token)

	// Get token
	var tokenID, userID string
	var expiresAt time.Time
	var usedAt *time.Time

	query := `SELECT id, user_id, expires_at, used_at FROM password_reset_tokens WHERE token_hash = $1`
	err := us.db.QueryRowContext(ctx, query, tokenHash).Scan(&tokenID, &userID, &expiresAt, &usedAt)
	if err != nil {
		return fmt.Errorf("invalid reset token")
	}

	// Check if already used
	if usedAt != nil {
		return fmt.Errorf("reset token already used")
	}

	// Check if expired
	if time.Now().After(expiresAt) {
		return fmt.Errorf("reset token expired")
	}

	// Hash new password
	passwordHash, err := us.passwordHasher.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	_, err = us.db.ExecContext(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2`, passwordHash, userID)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Mark token as used
	now := time.Now()
	_, err = us.db.ExecContext(ctx, `UPDATE password_reset_tokens SET used_at = $1 WHERE id = $2`, now, tokenID)
	if err != nil {
		return fmt.Errorf("failed to mark token as used: %w", err)
	}

	// Revoke all sessions
	us.authService.revokeAllUserSessions(ctx, userID)

	// Log event
	us.authService.logAuthEvent(ctx, userID, models.EventTypePasswordReset, models.EventStatusSuccess, "", "")

	return nil
}

// ChangePassword changes user's password
func (us *UserService) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	// Get user
	user, err := us.authService.getUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Verify old password
	valid, err := us.passwordHasher.VerifyPassword(oldPassword, user.PasswordHash)
	if err != nil || !valid {
		return fmt.Errorf("invalid current password")
	}

	// Validate new password
	if err := us.passwordHasher.ValidatePasswordStrength(newPassword); err != nil {
		return fmt.Errorf("password validation failed: %w", err)
	}

	// Hash new password
	passwordHash, err := us.passwordHasher.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	_, err = us.db.ExecContext(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2`, passwordHash, userID)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Revoke all sessions except current one (user will need to re-login)
	us.authService.revokeAllUserSessions(ctx, userID)

	// Log event
	us.authService.logAuthEvent(ctx, userID, models.EventTypePasswordChange, models.EventStatusSuccess, "", "")

	return nil
}

// GetUserProfile returns user profile
func (us *UserService) GetUserProfile(ctx context.Context, userID string) (*models.User, error) {
	return us.authService.getUserByID(ctx, userID)
}

// UpdateUserProfile updates user profile
func (us *UserService) UpdateUserProfile(ctx context.Context, userID, fullName string) error {
	_, err := us.db.ExecContext(ctx, `UPDATE users SET full_name = $1, updated_at = $2 WHERE id = $3`,
		fullName, time.Now(), userID)
	return err
}
