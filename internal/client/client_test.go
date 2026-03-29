package client_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/beatinaniwa/mf-cli/internal/client"
)

// stubTokenSource implements client.TokenSource for testing.
type stubTokenSource struct {
	token        string
	refreshToken string
	refreshErr   error
	refreshCount int
}

func (s *stubTokenSource) Token() (string, error) {
	return s.token, nil
}

func (s *stubTokenSource) Refresh() (string, error) {
	s.refreshCount++
	if s.refreshErr != nil {
		return "", s.refreshErr
	}
	s.token = s.refreshToken
	return s.refreshToken, nil
}

func TestClient_Get_SetsBearerToken(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := client.New(srv.URL, &stubTokenSource{token: "test-token-123"})

	_, err := c.Get(context.Background(), "/test", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotAuth != "Bearer test-token-123" {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer test-token-123")
	}
}

func TestClient_Get_RefreshesTokenOn401(t *testing.T) {
	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		auth := r.Header.Get("Authorization")
		if auth == "Bearer expired-token" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"errors":[{"code":"unauthorized"}]}`))
			return
		}
		if auth == "Bearer refreshed-token" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"ok":true}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	ts := &stubTokenSource{
		token:        "expired-token",
		refreshToken: "refreshed-token",
	}
	c := client.New(srv.URL, ts)

	body, err := c.Get(context.Background(), "/test", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Errorf("body = %s, want %s", body, `{"ok":true}`)
	}
	if ts.refreshCount != 1 {
		t.Errorf("refreshCount = %d, want 1", ts.refreshCount)
	}
	if callCount != 2 {
		t.Errorf("callCount = %d, want 2", callCount)
	}
}

func TestClient_Get_RetriesOn429(t *testing.T) {
	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"errors":[{"code":"rate_limit"}]}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := client.New(srv.URL, &stubTokenSource{token: "valid-token"})

	body, err := c.Get(context.Background(), "/test", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Errorf("body = %s, want %s", body, `{"ok":true}`)
	}
	if callCount != 2 {
		t.Errorf("callCount = %d, want 2", callCount)
	}
}

func TestClient_GetAllPages_CombinesPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		switch page {
		case "", "1":
			fmt.Fprint(w, `{"accounts":[{"id":1}],"metadata":{"total_pages":3,"total_count":3}}`)
		case "2":
			fmt.Fprint(w, `{"accounts":[{"id":2}],"metadata":{"total_pages":3,"total_count":3}}`)
		case "3":
			fmt.Fprint(w, `{"accounts":[{"id":3}],"metadata":{"total_pages":3,"total_count":3}}`)
		}
	}))
	defer srv.Close()

	c := client.New(srv.URL, &stubTokenSource{token: "valid-token"})

	data, err := c.GetAllPages(context.Background(), "/api/v3/accounts", nil, "accounts")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var items []map[string]any
	if err := json.Unmarshal(data, &items); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("len(items) = %d, want 3", len(items))
	}
	for i, item := range items {
		wantID := float64(i + 1)
		if item["id"] != wantID {
			t.Errorf("items[%d][\"id\"] = %v, want %v", i, item["id"], wantID)
		}
	}
}
