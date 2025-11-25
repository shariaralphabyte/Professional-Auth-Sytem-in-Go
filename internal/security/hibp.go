package security

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const hibpAPIURL = "https://api.pwnedpasswords.com/range/"

type HIBPChecker struct {
	client *http.Client
}

func NewHIBPChecker() *HIBPChecker {
	return &HIBPChecker{
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// IsPasswordBreached checks if a password has been found in data breaches
// Uses k-anonymity model - only sends first 5 chars of SHA-1 hash
func (h *HIBPChecker) IsPasswordBreached(ctx context.Context, password string) (bool, error) {
	// Calculate SHA-1 hash
	hash := sha1.Sum([]byte(password))
	hashStr := strings.ToUpper(hex.EncodeToString(hash[:]))

	// Split hash into prefix (first 5 chars) and suffix
	prefix := hashStr[:5]
	suffix := hashStr[5:]

	// Query HIBP API with prefix only (k-anonymity)
	req, err := http.NewRequestWithContext(ctx, "GET", hibpAPIURL+prefix, nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "Professional-Auth-System")

	resp, err := h.client.Do(req)
	if err != nil {
		// If API is unavailable, don't block the user
		return false, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, nil
	}

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, nil
	}

	// Check if our suffix is in the response
	lines := strings.Split(string(body), "\n")
	for _, line := range lines {
		parts := strings.Split(line, ":")
		if len(parts) < 2 {
			continue
		}

		if strings.TrimSpace(parts[0]) == suffix {
			// Password found in breach
			return true, nil
		}
	}

	return false, nil
}
