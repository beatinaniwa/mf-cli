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

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.BaseURL != "https://api-accounting.moneyforward.com" {
		t.Errorf("BaseURL = %q, want %q", cfg.BaseURL, "https://api-accounting.moneyforward.com")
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
