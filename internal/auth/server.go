package auth

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

const callbackTimeout = 5 * time.Minute

const successHTML = `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>Authentication Successful</title></head>
<body style="font-family:sans-serif;text-align:center;padding:2em">
<h1>Authentication Successful</h1>
<p>You can close this window and return to the terminal.</p>
</body></html>`

// CallbackResult holds the result from the OAuth callback.
type CallbackResult struct {
	Code string
	Err  error
}

// StartCallbackServerAsync starts the listener and returns a channel that delivers the result.
// The server is started before returning, so the caller can open the browser after this call.
func StartCallbackServerAsync(port int, state string) (<-chan CallbackResult, error) {
	ch := make(chan CallbackResult, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.Error(w, "state mismatch", http.StatusBadRequest)
			ch <- CallbackResult{Err: fmt.Errorf("state mismatch: expected %q, got %q", state, r.URL.Query().Get("state"))}
			return
		}
		if errParam := r.URL.Query().Get("error"); errParam != "" {
			desc := r.URL.Query().Get("error_description")
			http.Error(w, "authorization error: "+errParam, http.StatusBadRequest)
			ch <- CallbackResult{Err: fmt.Errorf("authorization error: %s (%s)", errParam, desc)}
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "missing code parameter", http.StatusBadRequest)
			ch <- CallbackResult{Err: fmt.Errorf("missing code parameter in callback")}
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, successHTML)
		ch <- CallbackResult{Code: code}
	})

	srv := &http.Server{
		Addr:    fmt.Sprintf("127.0.0.1:%d", port),
		Handler: mux,
	}

	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return nil, fmt.Errorf("listening on %s: %w", srv.Addr, err)
	}

	go srv.Serve(ln)

	out := make(chan CallbackResult, 1)
	go func() {
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			srv.Shutdown(ctx)
		}()
		select {
		case res := <-ch:
			out <- res
		case <-time.After(callbackTimeout):
			out <- CallbackResult{Err: fmt.Errorf("timed out waiting for OAuth callback after %v", callbackTimeout)}
		}
	}()

	return out, nil
}

// StartCallbackServer starts a local HTTP server that waits for the OAuth callback.
// It verifies the state parameter and returns the authorization code.
func StartCallbackServer(port int, state string) (string, error) {
	type result struct {
		code string
		err  error
	}
	ch := make(chan result, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.Error(w, "state mismatch", http.StatusBadRequest)
			ch <- result{err: fmt.Errorf("state mismatch: expected %q, got %q", state, r.URL.Query().Get("state"))}
			return
		}

		if errParam := r.URL.Query().Get("error"); errParam != "" {
			desc := r.URL.Query().Get("error_description")
			http.Error(w, "authorization error: "+errParam, http.StatusBadRequest)
			ch <- result{err: fmt.Errorf("authorization error: %s (%s)", errParam, desc)}
			return
		}

		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "missing code parameter", http.StatusBadRequest)
			ch <- result{err: fmt.Errorf("missing code parameter in callback")}
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, successHTML)
		ch <- result{code: code}
	})

	srv := &http.Server{
		Addr:    fmt.Sprintf("127.0.0.1:%d", port),
		Handler: mux,
	}

	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return "", fmt.Errorf("listening on %s: %w", srv.Addr, err)
	}

	go srv.Serve(ln)

	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}()

	select {
	case res := <-ch:
		return res.code, res.err
	case <-time.After(callbackTimeout):
		return "", fmt.Errorf("timed out waiting for OAuth callback after %v", callbackTimeout)
	}
}
