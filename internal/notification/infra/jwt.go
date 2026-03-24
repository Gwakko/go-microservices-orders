package infra

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gwakko/go-microservices-orders/pkg/types"
)

// jwtClaims is a minimal representation of JWT claims.
type jwtClaims struct {
	Sub string `json:"sub"`
}

// parseUserIDFromJWT extracts the UserID from a JWT token without full validation.
// The API gateway is responsible for proper JWT validation; this simply extracts the "sub" claim.
func parseUserIDFromJWT(token string) (types.UserID, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("parseUserIDFromJWT: invalid token format: expected 3 parts, got %d", len(parts))
	}

	payload := parts[1]
	// Add padding if necessary
	switch len(payload) % 4 {
	case 2:
		payload += "=="
	case 3:
		payload += "="
	}

	decoded, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		return "", fmt.Errorf("parseUserIDFromJWT: decode payload: %w", err)
	}

	var claims jwtClaims
	if err := json.Unmarshal(decoded, &claims); err != nil {
		return "", fmt.Errorf("parseUserIDFromJWT: unmarshal claims: %w", err)
	}

	if claims.Sub == "" {
		return "", fmt.Errorf("parseUserIDFromJWT: missing sub claim")
	}

	return types.UserID(claims.Sub), nil
}
