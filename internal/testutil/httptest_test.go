package testutil_test

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/beatinaniwa/mf-cli/internal/testutil"
)

func TestNewMockServer_ReturnsStatusAndBody(t *testing.T) {
	body := map[string]any{"id": 1, "name": "test"}
	srv := testutil.NewMockServer(t, http.StatusOK, body)
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading body: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(got, &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if parsed["name"] != "test" {
		t.Errorf("name = %v, want %q", parsed["name"], "test")
	}
}

func TestNewMockServer_ReturnsErrorStatus(t *testing.T) {
	body := map[string]any{"errors": []any{"not found"}}
	srv := testutil.NewMockServer(t, http.StatusNotFound, body)
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

func TestNewMockServer_ContentTypeIsJSON(t *testing.T) {
	srv := testutil.NewMockServer(t, http.StatusOK, map[string]any{})
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Body.Close()

	ct := resp.Header.Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}
}
