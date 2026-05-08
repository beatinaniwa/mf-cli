package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("MF_CONFIG_DIR", t.TempDir())
	t.Setenv("MF_CLIENT_ID", "")
	t.Setenv("MF_CLIENT_SECRET", "")
	t.Setenv("MF_AUTH_PORT", "")
	t.Setenv("MF_INVOICE_BASE_URL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.BaseURL != "https://api-accounting.moneyforward.com" {
		t.Errorf("BaseURL = %q, want %q", cfg.BaseURL, "https://api-accounting.moneyforward.com")
	}
	if cfg.InvoiceBaseURL != DefaultInvoiceBaseURL {
		t.Errorf("InvoiceBaseURL = %q, want %q", cfg.InvoiceBaseURL, DefaultInvoiceBaseURL)
	}
	if cfg.AuthPort != 8089 {
		t.Errorf("AuthPort = %d, want %d", cfg.AuthPort, 8089)
	}
	if cfg.ClientID != "" {
		t.Errorf("ClientID = %q, want empty", cfg.ClientID)
	}
	if cfg.ClientSecret != "" {
		t.Errorf("ClientSecret = %q, want empty", cfg.ClientSecret)
	}
}

func TestLoad_InvoiceBaseURLFromConfigFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MF_CONFIG_DIR", dir)
	t.Setenv("MF_INVOICE_BASE_URL", "")

	cfgData := map[string]any{
		"invoice_base_url": "https://invoice.example.com",
	}
	data, err := json.Marshal(cfgData)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), data, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.InvoiceBaseURL != "https://invoice.example.com" {
		t.Errorf("InvoiceBaseURL = %q, want %q", cfg.InvoiceBaseURL, "https://invoice.example.com")
	}
}

func TestLoad_MFInvoiceBaseURLOverride(t *testing.T) {
	t.Setenv("MF_CONFIG_DIR", t.TempDir())
	t.Setenv("MF_INVOICE_BASE_URL", "https://override.example.com")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.InvoiceBaseURL != "https://override.example.com" {
		t.Errorf("InvoiceBaseURL = %q, want override", cfg.InvoiceBaseURL)
	}
}

func TestLoad_MFInvoiceBaseURLEmpty_PreservesValue(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MF_CONFIG_DIR", dir)
	t.Setenv("MF_INVOICE_BASE_URL", "")

	cfgData := map[string]any{
		"invoice_base_url": "https://from-file.example.com",
	}
	data, err := json.Marshal(cfgData)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), data, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.InvoiceBaseURL != "https://from-file.example.com" {
		t.Errorf("InvoiceBaseURL = %q, want config-file value (empty env should be ignored)", cfg.InvoiceBaseURL)
	}
}

func TestLoad_PreservesInvalidInvoiceBaseURLAsIs(t *testing.T) {
	// Load() is permissive: NormalizeInvoiceBaseURL is exercised in api.NewInvoiceClient,
	// not here. A bad value should round-trip through Load without error so unrelated
	// commands keep working.
	dir := t.TempDir()
	t.Setenv("MF_CONFIG_DIR", dir)
	t.Setenv("MF_INVOICE_BASE_URL", "")

	cfgData := map[string]any{
		"invoice_base_url": "not-a-url",
	}
	data, err := json.Marshal(cfgData)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), data, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.InvoiceBaseURL != "not-a-url" {
		t.Errorf("InvoiceBaseURL = %q, want raw value preserved", cfg.InvoiceBaseURL)
	}
}

func TestNormalizeInvoiceBaseURL(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{"empty falls back to default", "", DefaultInvoiceBaseURL, false},
		{"whitespace falls back to default", "   ", DefaultInvoiceBaseURL, false},
		{"plain origin", "https://invoice.moneyforward.com", "https://invoice.moneyforward.com", false},
		{"trailing slash trimmed", "https://invoice.moneyforward.com/", "https://invoice.moneyforward.com", false},
		{"api/v3 suffix trimmed", "https://invoice.moneyforward.com/api/v3", "https://invoice.moneyforward.com", false},
		{"api/v3 with trailing slash", "https://invoice.moneyforward.com/api/v3/", "https://invoice.moneyforward.com", false},
		{"surrounding whitespace", "  https://invoice.moneyforward.com  ", "https://invoice.moneyforward.com", false},
		{"http allowed", "http://localhost:1234", "http://localhost:1234", false},
		{"bad scheme", "ftp://invoice.example.com", "", true},
		{"missing host", "https://", "", true},
		{"raw query rejected", "https://invoice.example.com?x=1", "", true},
		{"force query (bare ?) rejected", "https://invoice.example.com/?", "", true},
		{"fragment rejected", "https://invoice.example.com#frag", "", true},
		{"userinfo rejected", "https://user:pass@invoice.example.com", "", true},
		{"unexpected path rejected", "https://invoice.example.com/foo", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeInvoiceBaseURL(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Errorf("NormalizeInvoiceBaseURL(%q) error = nil, want error", tc.raw)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeInvoiceBaseURL(%q) returned error: %v", tc.raw, err)
			}
			if got != tc.want {
				t.Errorf("NormalizeInvoiceBaseURL(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestLoad_FromConfigFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MF_CONFIG_DIR", dir)
	t.Setenv("MF_CLIENT_ID", "")
	t.Setenv("MF_CLIENT_SECRET", "")
	t.Setenv("MF_AUTH_PORT", "")

	cfgData := map[string]any{
		"client_id":     "file-id",
		"client_secret": "file-secret",
		"base_url":      "https://custom.example.com",
		"auth_port":     9999,
	}
	data, err := json.Marshal(cfgData)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), data, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.ClientID != "file-id" {
		t.Errorf("ClientID = %q, want %q", cfg.ClientID, "file-id")
	}
	if cfg.ClientSecret != "file-secret" {
		t.Errorf("ClientSecret = %q, want %q", cfg.ClientSecret, "file-secret")
	}
	if cfg.BaseURL != "https://custom.example.com" {
		t.Errorf("BaseURL = %q, want %q", cfg.BaseURL, "https://custom.example.com")
	}
	if cfg.AuthPort != 9999 {
		t.Errorf("AuthPort = %d, want %d", cfg.AuthPort, 9999)
	}
	if cfg.ConfigDir != dir {
		t.Errorf("ConfigDir = %q, want %q", cfg.ConfigDir, dir)
	}
}

func TestLoad_EnvOverridesConfigFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MF_CONFIG_DIR", dir)

	cfgData := map[string]any{
		"client_id":     "file-id",
		"client_secret": "file-secret",
		"auth_port":     9999,
	}
	data, err := json.Marshal(cfgData)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), data, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	t.Setenv("MF_CLIENT_ID", "env-id")
	t.Setenv("MF_CLIENT_SECRET", "env-secret")
	t.Setenv("MF_AUTH_PORT", "7777")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.ClientID != "env-id" {
		t.Errorf("ClientID = %q, want %q", cfg.ClientID, "env-id")
	}
	if cfg.ClientSecret != "env-secret" {
		t.Errorf("ClientSecret = %q, want %q", cfg.ClientSecret, "env-secret")
	}
	if cfg.AuthPort != 7777 {
		t.Errorf("AuthPort = %d, want %d", cfg.AuthPort, 7777)
	}
}

func TestLoad_InvalidAuthPort(t *testing.T) {
	t.Setenv("MF_CONFIG_DIR", t.TempDir())
	t.Setenv("MF_CLIENT_ID", "")
	t.Setenv("MF_CLIENT_SECRET", "")
	t.Setenv("MF_AUTH_PORT", "not-a-number")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() should return error for invalid MF_AUTH_PORT")
	}
}

func TestLoad_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MF_CONFIG_DIR", dir)
	t.Setenv("MF_CLIENT_ID", "")
	t.Setenv("MF_CLIENT_SECRET", "")
	t.Setenv("MF_AUTH_PORT", "")

	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{invalid json}"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	_, err := Load()
	if err == nil {
		t.Fatal("Load() should return error for invalid JSON in config file")
	}
}

func TestResolveConfigDir_XDGConfigHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not recognise /custom/xdg as absolute")
	}
	t.Setenv("MF_CONFIG_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", "/custom/xdg")

	dir, err := resolveConfigDir()
	if err != nil {
		t.Fatalf("resolveConfigDir() returned error: %v", err)
	}
	want := filepath.Join("/custom/xdg", "mf-cli")
	if dir != want {
		t.Errorf("resolveConfigDir() = %q, want %q", dir, want)
	}
}

func TestResolveConfigDir_DefaultFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("default fallback on Windows uses AppData, not ~/.config")
	}
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("MF_CONFIG_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", "")

	dir, err := resolveConfigDir()
	if err != nil {
		t.Fatalf("resolveConfigDir() returned error: %v", err)
	}

	want := filepath.Join(tmpHome, ".config", "mf-cli")
	if dir != want {
		t.Errorf("resolveConfigDir() = %q, want %q", dir, want)
	}
}

func TestResolveConfigDir_RelativeXDGIgnored(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("XDG fallback test not applicable on Windows")
	}
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("MF_CONFIG_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", "relative/path")

	dir, err := resolveConfigDir()
	if err != nil {
		t.Fatalf("resolveConfigDir() returned error: %v", err)
	}

	want := filepath.Join(tmpHome, ".config", "mf-cli")
	if dir != want {
		t.Errorf("resolveConfigDir() = %q, want %q (relative XDG_CONFIG_HOME should be ignored)", dir, want)
	}
}

func TestRequireClientID_Empty(t *testing.T) {
	cfg := &Config{ClientID: ""}
	if err := cfg.RequireClientID(); err == nil {
		t.Error("RequireClientID() should return error when ClientID is empty")
	}
}

func TestRequireClientID_Set(t *testing.T) {
	cfg := &Config{ClientID: "some-id"}
	if err := cfg.RequireClientID(); err != nil {
		t.Errorf("RequireClientID() returned unexpected error: %v", err)
	}
}
