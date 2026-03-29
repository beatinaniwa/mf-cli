package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/beatinaniwa/mf-cli/internal/auth"
	"github.com/beatinaniwa/mf-cli/internal/config"
)

// saveTestToken persists a non-expired token into a temp dir and returns the config.
func saveTestToken(t *testing.T, accessToken string) *config.Config {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.Config{
		ClientID:  "test-client",
		ConfigDir: dir,
	}
	tok := &auth.Token{
		AccessToken:  accessToken,
		RefreshToken: "test-refresh",
		TokenType:    "Bearer",
		Expiry:       time.Now().Add(1 * time.Hour),
		Scopes:       []string{"scope.read"},
	}
	if err := auth.SaveToken(cfg, tok); err != nil {
		t.Fatalf("saveTestToken: %v", err)
	}
	return cfg
}

// ---------------------------------------------------------------------------
// Do() — happy path
// ---------------------------------------------------------------------------

func TestDo_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer valid-token" {
			t.Errorf("Authorization = %q, want %q", got, "Bearer valid-token")
		}
		if r.Method != http.MethodGet {
			t.Errorf("Method = %s, want GET", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "valid-token")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	body, err := c.Do(context.Background(), http.MethodGet, "/test", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Errorf("body = %s, want %s", body, `{"ok":true}`)
	}
}

func TestDo_PostWithBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Method = %s, want POST", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", ct)
		}
		var reqBody map[string]any
		json.NewDecoder(r.Body).Decode(&reqBody)
		if reqBody["name"] != "test" {
			t.Errorf("body.name = %v, want test", reqBody["name"])
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"123"}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "valid-token")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	body, err := c.Do(context.Background(), http.MethodPost, "/items", nil, map[string]string{"name": "test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(body), `"id":"123"`) {
		t.Errorf("body = %s, want to contain id:123", body)
	}
}

// ---------------------------------------------------------------------------
// Do() — 401 → refresh → retry
// ---------------------------------------------------------------------------

func TestDo_401_RefreshSuccess_RetrySucceeds(t *testing.T) {
	var callCount int32

	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&callCount, 1)
		authHeader := r.Header.Get("Authorization")

		if n == 1 {
			// First call: return 401
			if authHeader != "Bearer old-token" {
				t.Errorf("first call auth = %q, want Bearer old-token", authHeader)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"errors":[{"code":"unauthorized","message":"token expired"}]}`)
			return
		}
		// Second call after refresh: expect new token
		if authHeader != "Bearer refreshed-token" {
			t.Errorf("retry auth = %q, want Bearer refreshed-token", authHeader)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":"refreshed"}`)
	}))
	defer apiSrv.Close()

	// Mock the token refresh endpoint
	refreshSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "refreshed-token",
			"refresh_token": "new-refresh",
			"token_type":    "Bearer",
			"expires_in":    3600,
		})
	}))
	defer refreshSrv.Close()

	restore := auth.OverrideTokenURL(refreshSrv.URL)
	defer restore()

	cfg := saveTestToken(t, "old-token")
	cfg.BaseURL = apiSrv.URL
	c := NewClient(cfg, false)

	body, err := c.Do(context.Background(), http.MethodGet, "/test", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(body) != `{"ok":"refreshed"}` {
		t.Errorf("body = %s, want %s", body, `{"ok":"refreshed"}`)
	}
	if atomic.LoadInt32(&callCount) != 2 {
		t.Errorf("callCount = %d, want 2", atomic.LoadInt32(&callCount))
	}
}

func TestDo_401_RefreshFails_ReturnsOriginalError(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"errors":[{"code":"unauthorized","message":"bad token"}]}`)
	}))
	defer apiSrv.Close()

	// Refresh endpoint returns error
	refreshSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"invalid_grant"}`)
	}))
	defer refreshSrv.Close()

	restore := auth.OverrideTokenURL(refreshSrv.URL)
	defer restore()

	cfg := saveTestToken(t, "bad-token")
	cfg.BaseURL = apiSrv.URL
	c := NewClient(cfg, false)

	_, err := c.Do(context.Background(), http.MethodGet, "/test", nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 401 {
		t.Errorf("StatusCode = %d, want 401", apiErr.StatusCode)
	}
}

func TestDo_401_RefreshSuccess_RetryStillFails(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Always return 401
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"errors":[{"code":"unauthorized","message":"still bad"}]}`)
	}))
	defer apiSrv.Close()

	refreshSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "new-token",
			"refresh_token": "new-refresh",
			"token_type":    "Bearer",
			"expires_in":    3600,
		})
	}))
	defer refreshSrv.Close()

	restore := auth.OverrideTokenURL(refreshSrv.URL)
	defer restore()

	cfg := saveTestToken(t, "old-token")
	cfg.BaseURL = apiSrv.URL
	c := NewClient(cfg, false)

	_, err := c.Do(context.Background(), http.MethodGet, "/test", nil, nil)
	if err == nil {
		t.Fatal("expected error when retry also returns 401")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 401 {
		t.Errorf("StatusCode = %d, want 401", apiErr.StatusCode)
	}
}

// ---------------------------------------------------------------------------
// Do() — GET retry on 429
// ---------------------------------------------------------------------------

func TestDo_GET_429_RetriesAndSucceeds(t *testing.T) {
	var callCount int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&callCount, 1)
		if n == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"errors":[{"code":"rate_limit","message":"slow down"}]}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "valid-token")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	body, err := c.Do(context.Background(), http.MethodGet, "/test", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Errorf("body = %s, want %s", body, `{"ok":true}`)
	}
	if atomic.LoadInt32(&callCount) != 2 {
		t.Errorf("callCount = %d, want 2", atomic.LoadInt32(&callCount))
	}
}

// ---------------------------------------------------------------------------
// Do() — GET retry on 5xx
// ---------------------------------------------------------------------------

func TestDo_GET_500_RetriesAndSucceeds(t *testing.T) {
	var callCount int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&callCount, 1)
		if n == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"errors":[{"code":"server_error","message":"internal"}]}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "valid-token")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	body, err := c.Do(context.Background(), http.MethodGet, "/test", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Errorf("body = %s, want %s", body, `{"ok":true}`)
	}
}

func TestDo_GET_500_AllRetriesFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"errors":[{"code":"server_error","message":"down"}]}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "valid-token")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	// Cancel quickly to avoid waiting for full backoff (1s+2s+4s=7s).
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	_, err := c.Do(ctx, http.MethodGet, "/test", nil, nil)
	if err == nil {
		t.Fatal("expected error after retries exhausted or context cancelled")
	}
}

// ---------------------------------------------------------------------------
// Do() — non-GET 429
// ---------------------------------------------------------------------------

func TestDo_POST_429_ReturnsErrorWithRetryAfter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprint(w, `{"errors":[{"code":"rate_limit","message":"too many"}]}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "valid-token")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	_, err := c.Do(context.Background(), http.MethodPost, "/test", nil, map[string]string{"k": "v"})
	if err == nil {
		t.Fatal("expected error for POST 429")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 429 {
		t.Errorf("StatusCode = %d, want 429", apiErr.StatusCode)
	}
	if !strings.Contains(apiErr.Operation, "retry after 30 seconds") {
		t.Errorf("Operation = %q, want to contain retry info", apiErr.Operation)
	}
}

func TestDo_POST_429_NoRetryAfterHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprint(w, `{"errors":[{"code":"rate_limit","message":"too many"}]}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "valid-token")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	_, err := c.Do(context.Background(), http.MethodPost, "/test", nil, nil)
	if err == nil {
		t.Fatal("expected error for POST 429")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.Operation != "rate limited (429)" {
		t.Errorf("Operation = %q, want %q", apiErr.Operation, "rate limited (429)")
	}
}

// ---------------------------------------------------------------------------
// Do() — 4xx error
// ---------------------------------------------------------------------------

func TestDo_400_ReturnsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"errors":[{"code":"invalid","message":"bad request"}]}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "valid-token")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	_, err := c.Do(context.Background(), http.MethodGet, "/test", nil, nil)
	if err == nil {
		t.Fatal("expected error for 400")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", apiErr.StatusCode)
	}
	if len(apiErr.Errors) != 1 || apiErr.Errors[0].Code != "invalid" {
		t.Errorf("Errors = %+v, want code=invalid", apiErr.Errors)
	}
}

func TestDo_404_ReturnsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `not found`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "valid-token")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	_, err := c.Do(context.Background(), http.MethodGet, "/missing", nil, nil)
	if err == nil {
		t.Fatal("expected error for 404")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", apiErr.StatusCode)
	}
	if apiErr.RawResponse != "not found" {
		t.Errorf("RawResponse = %q, want %q", apiErr.RawResponse, "not found")
	}
}

// ---------------------------------------------------------------------------
// Do() — no token file
// ---------------------------------------------------------------------------

func TestDo_NoTokenFile_ReturnsError(t *testing.T) {
	cfg := &config.Config{
		ClientID:  "test",
		ConfigDir: t.TempDir(), // empty dir, no token file
		BaseURL:   "http://localhost",
	}
	c := NewClient(cfg, false)

	_, err := c.Do(context.Background(), http.MethodGet, "/test", nil, nil)
	if err == nil {
		t.Fatal("expected error when no token file exists")
	}
	if !strings.Contains(err.Error(), "getting valid token") {
		t.Errorf("error = %q, want to contain 'getting valid token'", err.Error())
	}
}

// ---------------------------------------------------------------------------
// Do() — debug mode
// ---------------------------------------------------------------------------

func TestDo_DebugMode_DoesNotBreak(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "valid-token")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, true) // debug enabled

	body, err := c.Do(context.Background(), http.MethodGet, "/test", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Errorf("body = %s, want %s", body, `{"ok":true}`)
	}
}

// ---------------------------------------------------------------------------
// Convenience methods
// ---------------------------------------------------------------------------

func TestGet_CallsDo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Method = %s, want GET", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"method":"get"}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "tok")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	body, err := c.Get(context.Background(), "/test", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(body), "get") {
		t.Errorf("body = %s", body)
	}
}

func TestPost_CallsDo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Method = %s, want POST", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"method":"post"}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "tok")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	body, err := c.Post(context.Background(), "/test", map[string]string{"k": "v"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(body), "post") {
		t.Errorf("body = %s", body)
	}
}

func TestPut_CallsDo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("Method = %s, want PUT", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"method":"put"}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "tok")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	body, err := c.Put(context.Background(), "/test", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(body), "put") {
		t.Errorf("body = %s", body)
	}
}

func TestDelete_CallsDo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("Method = %s, want DELETE", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"method":"delete"}`)
	}))
	defer srv.Close()

	cfg := saveTestToken(t, "tok")
	cfg.BaseURL = srv.URL
	c := NewClient(cfg, false)

	body, err := c.Delete(context.Background(), "/test", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(body), "delete") {
		t.Errorf("body = %s", body)
	}
}
