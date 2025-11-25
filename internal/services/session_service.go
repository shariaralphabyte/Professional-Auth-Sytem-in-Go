package services

import (
	"context"
	"time"

	"github.com/professional-auth-system/internal/database"
	"github.com/professional-auth-system/internal/models"
)

type SessionService struct {
	db *database.DB
}

func NewSessionService(db *database.DB) *SessionService {
	return &SessionService{db: db}
}

// GetActiveSessions returns all active sessions for a user
func (ss *SessionService) GetActiveSessions(ctx context.Context, userID string) ([]models.SessionInfo, error) {
	query := `
		SELECT id, device_name, device_type, browser, os, ip_address, last_used_at, created_at
		FROM refresh_tokens
		WHERE user_id = $1 AND is_revoked = false AND expires_at > $2
		ORDER BY last_used_at DESC
	`

	rows, err := ss.db.QueryContext(ctx, query, userID, time.Now())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []models.SessionInfo
	for rows.Next() {
		var s models.SessionInfo
		err := rows.Scan(
			&s.ID, &s.DeviceName, &s.DeviceType, &s.Browser,
			&s.OS, &s.IPAddress, &s.LastUsedAt, &s.CreatedAt,
		)
		if err != nil {
			continue
		}
		sessions = append(sessions, s)
	}

	return sessions, nil
}

// RevokeSession revokes a specific session
func (ss *SessionService) RevokeSession(ctx context.Context, userID, sessionID string) error {
	now := time.Now()
	_, err := ss.db.ExecContext(ctx, `
		UPDATE refresh_tokens
		SET is_revoked = true, revoked_at = $1
		WHERE id = $2 AND user_id = $3 AND is_revoked = false
	`, now, sessionID, userID)
	return err
}

// RevokeAllSessions revokes all sessions for a user
func (ss *SessionService) RevokeAllSessions(ctx context.Context, userID string) error {
	now := time.Now()
	_, err := ss.db.ExecContext(ctx, `
		UPDATE refresh_tokens
		SET is_revoked = true, revoked_at = $1
		WHERE user_id = $2 AND is_revoked = false
	`, now, userID)
	return err
}
