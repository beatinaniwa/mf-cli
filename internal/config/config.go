package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const (
	defaultBaseURL = "https://api-accounting.moneyforward.com"
	// DefaultInvoiceBaseURL is the production origin for the MoneyForward
	// Invoice API v3. It is exported so packages outside config (e.g.
	// internal/api) can fall back to the same default when callers
	// construct a Config manually without going through Load.
	DefaultInvoiceBaseURL = "https://invoice.moneyforward.com"
	defaultAuthPort       = 8089
)

type Config struct {
	ClientID       string `json:"client_id"`
	ClientSecret   string `json:"client_secret"`
	BaseURL        string `json:"base_url"`
	InvoiceBaseURL string `json:"invoice_base_url"`
	ConfigDir      string `json:"-"`
	AuthPort       int    `json:"auth_port"`
}

func Load() (*Config, error) {
	cfg := &Config{
		BaseURL:        defaultBaseURL,
		InvoiceBaseURL: DefaultInvoiceBaseURL,
		AuthPort:       defaultAuthPort,
	}

	configDir, err := resolveConfigDir()
	if err != nil {
		return nil, fmt.Errorf("resolving config dir: %w", err)
	}
	cfg.ConfigDir = configDir

	configFile := filepath.Join(configDir, "config.json")
	data, err := os.ReadFile(configFile)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("reading %s: %w", configFile, err)
	}
	if err == nil {
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing %s: %w", configFile, err)
		}
	}

	if v := os.Getenv("MF_CLIENT_ID"); v != "" {
		cfg.ClientID = v
	}
	if v := os.Getenv("MF_CLIENT_SECRET"); v != "" {
		cfg.ClientSecret = v
	}
	if v := os.Getenv("MF_AUTH_PORT"); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("invalid MF_AUTH_PORT: %w", err)
		}
		cfg.AuthPort = port
	}
	// MF_INVOICE_BASE_URL overrides config.json. An empty value is treated
	// as "no override" so that unsetting the variable through `export
	// MF_INVOICE_BASE_URL=""` does not blank out a configured value.
	if v := os.Getenv("MF_INVOICE_BASE_URL"); strings.TrimSpace(v) != "" {
		cfg.InvoiceBaseURL = v
	}
	if cfg.InvoiceBaseURL == "" {
		cfg.InvoiceBaseURL = DefaultInvoiceBaseURL
	}

	return cfg, nil
}

// RequireClientID returns an error if ClientID is not set.
func (c *Config) RequireClientID() error {
	if c.ClientID == "" {
		return fmt.Errorf("MF_CLIENT_ID is required (set via environment variable or config file)")
	}
	return nil
}

// NormalizeInvoiceBaseURL validates and normalizes a raw Invoice API base URL
// value. It is exported so api.NewInvoiceClient can apply the same strict
// rules to manually constructed Config values without relying on Load.
//
// Rules:
//   - Empty / whitespace-only input falls back to DefaultInvoiceBaseURL.
//   - Scheme must be http or https.
//   - Host must be present.
//   - RawQuery, Fragment, and Userinfo must be empty.
//   - Trailing slashes are trimmed; a trailing "/api/v3" segment is also
//     trimmed (origin-only contract). Any other non-empty path is rejected.
func NormalizeInvoiceBaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return DefaultInvoiceBaseURL, nil
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid invoice_base_url %q: %w", raw, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("invalid invoice_base_url %q: scheme must be http or https", raw)
	}
	if u.Host == "" {
		return "", fmt.Errorf("invalid invoice_base_url %q: host is required", raw)
	}
	// ForceQuery captures inputs like "https://host/?" where there is
	// no query content but the URL is parsed as having a query
	// marker; treat that as an invalid query just like a non-empty
	// RawQuery so the URL composer cannot accidentally emit "?".
	if u.RawQuery != "" || u.ForceQuery {
		return "", fmt.Errorf("invalid invoice_base_url %q: query string is not allowed", raw)
	}
	if u.Fragment != "" {
		return "", fmt.Errorf("invalid invoice_base_url %q: fragment is not allowed", raw)
	}
	if u.User != nil {
		return "", fmt.Errorf("invalid invoice_base_url %q: userinfo is not allowed", raw)
	}
	path := strings.TrimRight(u.Path, "/")
	path = strings.TrimSuffix(path, "/api/v3")
	if path != "" {
		return "", fmt.Errorf("invalid invoice_base_url %q: must be origin only (no path other than optional /api/v3 suffix)", raw)
	}
	u.Path = ""
	return u.String(), nil
}

func resolveConfigDir() (string, error) {
	if v := os.Getenv("MF_CONFIG_DIR"); v != "" {
		return v, nil
	}
	if runtime.GOOS == "windows" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(base, "mf-cli"), nil
	}
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" && filepath.IsAbs(v) {
		return filepath.Join(v, "mf-cli"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "mf-cli"), nil
}
