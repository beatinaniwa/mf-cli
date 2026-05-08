package api

import (
	"strings"
	"testing"

	"github.com/beatinaniwa/mf-cli/internal/config"
)

func TestNewInvoiceClient_EmptyBaseURL_UsesDefault(t *testing.T) {
	cfg := &config.Config{}
	c, err := NewInvoiceClient(cfg, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.baseURL != config.DefaultInvoiceBaseURL {
		t.Errorf("baseURL = %q, want %q", c.baseURL, config.DefaultInvoiceBaseURL)
	}
}

func TestNewInvoiceClient_WhitespaceBaseURL_UsesDefault(t *testing.T) {
	cfg := &config.Config{InvoiceBaseURL: "   "}
	c, err := NewInvoiceClient(cfg, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.baseURL != config.DefaultInvoiceBaseURL {
		t.Errorf("baseURL = %q, want %q", c.baseURL, config.DefaultInvoiceBaseURL)
	}
}

func TestNewInvoiceClient_TrailingSlash_Normalized(t *testing.T) {
	cfg := &config.Config{InvoiceBaseURL: "https://invoice.example.com/"}
	c, err := NewInvoiceClient(cfg, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.baseURL != "https://invoice.example.com" {
		t.Errorf("baseURL = %q, want without trailing slash", c.baseURL)
	}
}

func TestNewInvoiceClient_ApiV3Suffix_Stripped(t *testing.T) {
	cfg := &config.Config{InvoiceBaseURL: "https://invoice.example.com/api/v3"}
	c, err := NewInvoiceClient(cfg, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.baseURL != "https://invoice.example.com" {
		t.Errorf("baseURL = %q, want with /api/v3 stripped", c.baseURL)
	}
}

func TestNewInvoiceClient_BadScheme_ReturnsError(t *testing.T) {
	cfg := &config.Config{InvoiceBaseURL: "ftp://invoice.example.com"}
	if _, err := NewInvoiceClient(cfg, false); err == nil {
		t.Fatal("expected error for non-http(s) scheme")
	} else if !strings.Contains(err.Error(), "scheme") {
		t.Errorf("error should mention scheme, got: %v", err)
	}
}

func TestNewInvoiceClient_RawQuery_ReturnsError(t *testing.T) {
	cfg := &config.Config{InvoiceBaseURL: "https://invoice.example.com?x=1"}
	if _, err := NewInvoiceClient(cfg, false); err == nil {
		t.Fatal("expected error for raw query")
	}
}

func TestNewInvoiceClient_Userinfo_ReturnsError(t *testing.T) {
	cfg := &config.Config{InvoiceBaseURL: "https://user:pass@invoice.example.com"}
	if _, err := NewInvoiceClient(cfg, false); err == nil {
		t.Fatal("expected error for userinfo")
	}
}

func TestNewInvoiceClient_UnexpectedPath_ReturnsError(t *testing.T) {
	cfg := &config.Config{InvoiceBaseURL: "https://invoice.example.com/foo"}
	if _, err := NewInvoiceClient(cfg, false); err == nil {
		t.Fatal("expected error for unexpected path")
	}
}

func TestNewClient_AccountingUnchanged(t *testing.T) {
	// The accounting NewClient is intentionally permissive — it must not
	// have been broken by adding InvoiceBaseURL handling.
	cfg := &config.Config{BaseURL: "https://api-accounting.moneyforward.com"}
	c := NewClient(cfg, false)
	if c.baseURL != "https://api-accounting.moneyforward.com" {
		t.Errorf("baseURL = %q, want unchanged", c.baseURL)
	}
}
