package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
)

const (
	defaultBaseURL  = "https://api-accounting.moneyforward.com"
	defaultAuthPort = 8089
)

type Config struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	BaseURL      string `json:"base_url"`
	ConfigDir    string `json:"-"`
	AuthPort     int    `json:"auth_port"`
}

func Load() (*Config, error) {
	cfg := &Config{
		BaseURL:  defaultBaseURL,
		AuthPort: defaultAuthPort,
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

	return cfg, nil
}

// RequireClientID returns an error if ClientID is not set.
func (c *Config) RequireClientID() error {
	if c.ClientID == "" {
		return fmt.Errorf("MF_CLIENT_ID is required (set via environment variable or config file)")
	}
	return nil
}

func resolveConfigDir() (string, error) {
	if v := os.Getenv("MF_CONFIG_DIR"); v != "" {
		return v, nil
	}
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" && filepath.IsAbs(v) {
		return filepath.Join(v, "mf-cli"), nil
	}
	if runtime.GOOS == "windows" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(base, "mf-cli"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "mf-cli"), nil
}
