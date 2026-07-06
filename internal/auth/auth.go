package auth

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var (
	ErrUnauthorized = errors.New("unauthorized: missing or invalid token")
	ErrExpired      = errors.New("unauthorized: token expired")
)

// Login verifies user credentials and returns a timestamped token
func Login(username, password string) (string, error) {
	if username == "admin" && password == "admin123" {
		token := fmt.Sprintf("token_admin_%d", time.Now().Unix())
		return token, nil
	}
	return "", errors.New("unauthorized: invalid username or password")
}

// ValidateToken checks if the token is valid and has not expired (2 hours limit)
func ValidateToken(token string) error {
	if token == "" {
		return ErrUnauthorized
	}
	parts := strings.Split(token, "_")
	if len(parts) != 3 || parts[0] != "token" {
		return ErrUnauthorized
	}
	username := parts[1]
	timestampStr := parts[2]
	timestamp, err := strconv.ParseInt(timestampStr, 10, 64)
	if err != nil {
		return ErrUnauthorized
	}

	// 2 hours validity = 7200 seconds
	if time.Now().Unix()-timestamp > 7200 {
		return ErrExpired
	}

	if username != "admin" {
		return ErrUnauthorized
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
