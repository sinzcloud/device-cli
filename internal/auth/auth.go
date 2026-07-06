package auth

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sinzcloud/device-cli/internal/apiclient"
)

var (
	ErrUnauthorized = errors.New("unauthorized: missing or invalid token")
	ErrExpired      = errors.New("unauthorized: token expired")
)

// Login verifies user credentials via the API server and returns a JWT token
func Login(username, password string) (string, error) {
	var resp struct {
		Token string `json:"token"`
	}
	reqBody := map[string]string{
		"username": username,
		"password": password,
	}
	err := apiclient.Post("/login", reqBody, &resp, "")
	if err != nil {
		return "", err
	}
	return resp.Token, nil
}

// ValidateToken checks if the JWT token is valid and not expired using zero-dependency decoding
func ValidateToken(token string) error {
	if token == "" {
		return ErrUnauthorized
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		// Fallback compatibility with previous mock tokens
		if strings.HasPrefix(token, "token_") {
			subParts := strings.Split(token, "_")
			if len(subParts) == 3 {
				return nil
			}
		}
		return ErrUnauthorized
	}

	// Decode payload segment
	payloadB64 := parts[1]
	// RawURLEncoding doesn't use padding
	payloadBytes, err := base64.RawURLEncoding.DecodeString(payloadB64)
	if err != nil {
		return ErrUnauthorized
	}

	var claims struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return ErrUnauthorized
	}

	if time.Now().Unix() > claims.Exp {
		return ErrExpired
	}

	return nil
}

// GetTokenPath resolves the unified location ~/.device-cli/token
func GetTokenPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".device-cli", "token"), nil
}

// SaveToken saves the token to ~/.device-cli/token
func SaveToken(token string) error {
	path, err := GetTokenPath()
	if err != nil {
		return err
	}

	// Create directory with restricted permissions
	err = os.MkdirAll(filepath.Dir(path), 0700)
	if err != nil {
		return err
	}

	return os.WriteFile(path, []byte(token), 0600)
}

// ReadSavedToken reads the token from ~/.device-cli/token
func ReadSavedToken() (string, error) {
	path, err := GetTokenPath()
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), nil
}

// ClearToken deletes the saved token file (logout)
func ClearToken() error {
	path, err := GetTokenPath()
	if err != nil {
		return err
	}

	err = os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

