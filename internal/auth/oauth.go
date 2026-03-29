package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/beatinaniwa/mf-cli/internal/config"
)

const authorizationURL = "https://api.biz.moneyforward.com/authorize"

// tokenURL is the OAuth token endpoint. It is a var (not const) so tests can
// override it with an httptest server URL.
var tokenURL = "https://api.biz.moneyforward.com/token"

// OverrideTokenURL replaces the token endpoint and returns a restore function.
// Intended for use in tests from external packages.
func OverrideTokenURL(u string) func() {
	orig := tokenURL
	tokenURL = u
	return func() { tokenURL = orig }
}

// DefaultScopes contains read-only scopes for MoneyForward Accounting API.
var DefaultScopes = []string{
	"mfc/accounting/offices.read",
	"mfc/accounting/accounts.read",
	"mfc/accounting/departments.read",
	"mfc/accounting/journal.read",
	"mfc/accounting/report.read",
	"mfc/accounting/taxes.read",
	"mfc/accounting/trade_partners.read",
	"mfc/accounting/connected_account.read",
}

// AllScopes contains all available scopes including write permissions.
var AllScopes = []string{
	"mfc/accounting/offices.read",
	"mfc/accounting/accounts.read",
	"mfc/accounting/departments.read",
	"mfc/accounting/journal.read",
	"mfc/accounting/report.read",
	"mfc/accounting/taxes.read",
	"mfc/accounting/trade_partners.read",
	"mfc/accounting/connected_account.read",
	"mfc/accounting/journal.write",
	"mfc/accounting/voucher.write",
	"mfc/accounting/trade_partners.write",
	"mfc/accounting/transaction.write",
}

// GenerateCodeVerifier generates a PKCE code verifier (32 random bytes, base64url encoded).
func GenerateCodeVerifier() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating code verifier: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// GenerateCodeChallenge derives a PKCE code challenge from a verifier (SHA256 + base64url).
func GenerateCodeChallenge(verifier string) string {
	h := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

// GenerateState generates a random state parameter (16 random bytes, hex encoded).
func GenerateState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating state: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// BuildAuthURL constructs the OAuth 2.0 authorization URL with PKCE parameters.
func BuildAuthURL(cfg *config.Config, codeChallenge, state string, scopes []string) string {
	params := url.Values{
		"response_type":         {"code"},
		"client_id":             {cfg.ClientID},
		"redirect_uri":          {fmt.Sprintf("http://127.0.0.1:%d/callback", cfg.AuthPort)},
		"scope":                 {strings.Join(scopes, " ")},
		"code_challenge":        {codeChallenge},
		"code_challenge_method": {"S256"},
		"state":                 {state},
	}
	return authorizationURL + "?" + params.Encode()
}

// ExchangeCode exchanges an authorization code for an access token.
func ExchangeCode(ctx context.Context, cfg *config.Config, code, codeVerifier string) (*Token, error) {
	data := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {fmt.Sprintf("http://127.0.0.1:%d/callback", cfg.AuthPort)},
		"code_verifier": {codeVerifier},
	}
	if cfg.ClientSecret == "" {
		data.Set("client_id", cfg.ClientID)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("creating token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if cfg.ClientSecret != "" {
		req.SetBasicAuth(cfg.ClientID, cfg.ClientSecret)
	}

	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("exchanging code: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token exchange failed (status %d): %s", resp.StatusCode, body)
	}

	var token Token
	if err := json.Unmarshal(body, &token); err != nil {
		return nil, fmt.Errorf("parsing token response: %w", err)
	}
	token.SetExpiryFromExpiresIn()
	return &token, nil
}
