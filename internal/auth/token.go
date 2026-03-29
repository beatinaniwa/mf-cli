package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/beatinaniwa/mf-cli/internal/config"
	"github.com/gofrs/flock"
)

// Token represents an OAuth 2.0 token.
type Token struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int       `json:"expires_in,omitempty"`
	Expiry       time.Time `json:"expiry"`
	Scopes       []string  `json:"scopes"`
}

// SetExpiryFromExpiresIn computes the Expiry field from ExpiresIn (seconds).
func (t *Token) SetExpiryFromExpiresIn() {
	if t.ExpiresIn > 0 && t.Expiry.IsZero() {
		t.Expiry = time.Now().Add(time.Duration(t.ExpiresIn) * time.Second)
	}
}

const expiryBuffer = 30 * time.Second

// TokenPath returns the file path for the persisted token.
func TokenPath(cfg *config.Config) string {
	return filepath.Join(cfg.ConfigDir, "token.json")
}

// SaveToken writes a token to disk atomically with restricted permissions.
func SaveToken(cfg *config.Config, token *Token) error {
	dir := cfg.ConfigDir
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling token: %w", err)
	}

	path := TokenPath(cfg)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return fmt.Errorf("writing temp token file: %w", err)
	}

	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("renaming token file: %w", err)
	}
	return nil
}

// LoadToken reads a token from disk.
func LoadToken(cfg *config.Config) (*Token, error) {
	data, err := os.ReadFile(TokenPath(cfg))
	if err != nil {
		return nil, fmt.Errorf("reading token file: %w", err)
	}

	var token Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, fmt.Errorf("parsing token file: %w", err)
	}
	return &token, nil
}

// IsExpired reports whether the token has expired (with a 30-second buffer).
func (t *Token) IsExpired() bool {
	return t.Expiry.Before(time.Now().Add(expiryBuffer))
}

// RefreshAccessToken exchanges a refresh token for a new access token.
func RefreshAccessToken(ctx context.Context, cfg *config.Config, token *Token) (*Token, error) {
	if err := cfg.RequireClientID(); err != nil {
		return nil, fmt.Errorf("cannot refresh token: %w", err)
	}
	data := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {token.RefreshToken},
	}
	if cfg.ClientSecret == "" {
		data.Set("client_id", cfg.ClientID)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("creating refresh request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if cfg.ClientSecret != "" {
		req.SetBasicAuth(cfg.ClientID, cfg.ClientSecret)
	}

	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("refreshing token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading refresh response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token refresh failed (status %d): %s", resp.StatusCode, body)
	}

	var newToken Token
	if err := json.Unmarshal(body, &newToken); err != nil {
		return nil, fmt.Errorf("parsing refresh response: %w", err)
	}
	newToken.SetExpiryFromExpiresIn()
	if newToken.RefreshToken == "" {
		newToken.RefreshToken = token.RefreshToken
	}
	if len(newToken.Scopes) == 0 {
		newToken.Scopes = token.Scopes
	}
	return &newToken, nil
}

// GetValidToken loads a token, refreshes it if expired, and returns a valid token.
// It uses file locking to coordinate concurrent processes.
func GetValidToken(cfg *config.Config) (*Token, error) {
	token, err := LoadToken(cfg)
	if err != nil {
		return nil, err
	}

	if !token.IsExpired() {
		return token, nil
	}

	lockPath := TokenPath(cfg) + ".lock"
	fl := flock.New(lockPath)
	if err := fl.Lock(); err != nil {
		return nil, fmt.Errorf("acquiring token lock: %w", err)
	}
	defer fl.Unlock()

	// Reload in case another process already refreshed.
	token, err = LoadToken(cfg)
	if err != nil {
		return nil, err
	}
	if !token.IsExpired() {
		return token, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	newToken, err := RefreshAccessToken(ctx, cfg, token)
	if err != nil {
		return nil, err
	}

	if err := SaveToken(cfg, newToken); err != nil {
		return nil, fmt.Errorf("saving refreshed token: %w", err)
	}

	return newToken, nil
}
