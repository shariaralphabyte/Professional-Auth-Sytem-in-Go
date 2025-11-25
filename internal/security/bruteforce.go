package security

import (
	"context"
	"fmt"
	"time"

	"github.com/professional-auth-system/internal/database"
)

type BruteForceProtector struct {
	redis *database.RedisClient
}

func NewBruteForceProtector(redis *database.RedisClient) *BruteForceProtector {
	return &BruteForceProtector{redis: redis}
}

// RecordFailedAttempt records a failed login attempt
func (bfp *BruteForceProtector) RecordFailedAttempt(ctx context.Context, identifier string) error {
	key := fmt.Sprintf("failed_attempts:%s", identifier)
	
	// Increment counter
	count, err := bfp.redis.Incr(ctx, key).Result()
	if err != nil {
		return err
	}

	// Set expiry on first attempt
	if count == 1 {
		bfp.redis.Expire(ctx, key, 15*time.Minute)
	}

	return nil
}

// GetFailedAttempts returns the number of failed attempts
func (bfp *BruteForceProtector) GetFailedAttempts(ctx context.Context, identifier string) (int, error) {
	key := fmt.Sprintf("failed_attempts:%s", identifier)
	
	count, err := bfp.redis.Get(ctx, key).Int()
	if err != nil {
		if err.Error() == "redis: nil" {
			return 0, nil
		}
		return 0, err
	}

	return count, nil
}

// ResetFailedAttempts clears failed attempt counter
func (bfp *BruteForceProtector) ResetFailedAttempts(ctx context.Context, identifier string) error {
	key := fmt.Sprintf("failed_attempts:%s", identifier)
	return bfp.redis.Del(ctx, key).Err()
}

// IsLocked checks if an account is temporarily locked
func (bfp *BruteForceProtector) IsLocked(ctx context.Context, identifier string, maxAttempts int) (bool, time.Duration, error) {
	count, err := bfp.GetFailedAttempts(ctx, identifier)
	if err != nil {
		return false, 0, err
	}

	if count >= maxAttempts {
		// Get TTL
		key := fmt.Sprintf("failed_attempts:%s", identifier)
		ttl, err := bfp.redis.TTL(ctx, key).Result()
		if err != nil {
			return true, 0, err
		}
		return true, ttl, nil
	}

	return false, 0, nil
}

// CalculateDelay returns progressive delay based on failed attempts
func (bfp *BruteForceProtector) CalculateDelay(attempts int) time.Duration {
	if attempts <= 0 {
		return 0
	}

	// Progressive delay: 1s, 2s, 4s, 8s, 16s, etc.
	delay := time.Duration(1<<uint(attempts-1)) * time.Second
	
	// Cap at 30 seconds
	if delay > 30*time.Second {
		delay = 30 * time.Second
	}

	return delay
}
