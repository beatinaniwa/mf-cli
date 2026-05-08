package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/beatinaniwa/mf-cli/internal/auth"
	"github.com/beatinaniwa/mf-cli/internal/config"
)

const (
	maxRetries    = 3
	initialDelay  = 1 * time.Second
	backoffFactor = 2
)

// Client is an HTTP client for the MoneyForward Accounting API.
type Client struct {
	httpClient *http.Client
	baseURL    string
	cfg        *config.Config
	debug      bool
}

// DryRunOutput represents the details of a request without executing it.
type DryRunOutput struct {
	Method string          `json:"method"`
	URL    string          `json:"url"`
	Body   json.RawMessage `json:"body,omitempty"`
}

// NewClient creates a new API client for the MoneyForward Accounting API.
func NewClient(cfg *config.Config, debug bool) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    cfg.BaseURL,
		cfg:        cfg,
		debug:      debug,
	}
}

// NewInvoiceClient creates a new API client for the MoneyForward Invoice API.
//
// The base URL is derived from cfg.InvoiceBaseURL after passing through
// config.NormalizeInvoiceBaseURL: a strict origin-only validation that
// trims trailing slashes / "/api/v3" suffixes and rejects malformed
// values. An empty cfg.InvoiceBaseURL falls back to the production
// default (config.DefaultInvoiceBaseURL); any other invalid value is
// returned as a hard error rather than silently rewritten, so a typo in
// a test fixture cannot accidentally route requests to production.
//
// Resource methods on the returned *Client must build their request
// path including the "/api/v3" prefix (the spec uses servers.url for
// the prefix; CLI HTTP paths concatenate it explicitly to mirror the
// accounting client style).
func NewInvoiceClient(cfg *config.Config, debug bool) (*Client, error) {
	normalized, err := config.NormalizeInvoiceBaseURL(cfg.InvoiceBaseURL)
	if err != nil {
		return nil, err
	}
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    normalized,
		cfg:        cfg,
		debug:      debug,
	}, nil
}

// Do executes an HTTP request against the API with authentication, retry, and error handling.
func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body any) ([]byte, error) {
	token, err := auth.GetValidToken(c.cfg)
	if err != nil {
		return nil, fmt.Errorf("getting valid token: %w", err)
	}

	req, err := c.buildRequest(ctx, method, path, query, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	if c.debug {
		c.logRequest(req)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	// Handle 401: attempt token refresh and replay once.
	if resp.StatusCode == http.StatusUnauthorized {
		newToken, refreshErr := c.refreshAndSave(ctx, token)
		if refreshErr != nil {
			return nil, ParseErrorResponse(resp.StatusCode, respBody)
		}

		req, err = c.buildRequest(ctx, method, path, query, body)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+newToken.AccessToken)

		if c.debug {
			c.logRequest(req)
		}

		resp2, err := c.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("executing request after token refresh: %w", err)
		}
		defer resp2.Body.Close()

		respBody, err = io.ReadAll(resp2.Body)
		if err != nil {
			return nil, fmt.Errorf("reading response body: %w", err)
		}

		if resp2.StatusCode >= 400 {
			return nil, ParseErrorResponse(resp2.StatusCode, respBody)
		}
		if c.debug {
			c.logResponse(resp2)
		}
		return respBody, nil
	}

	// Handle retryable errors for GET requests.
	if method == http.MethodGet && (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500) {
		return c.retryGet(ctx, method, path, query, body, token.AccessToken, resp, respBody)
	}

	// Handle 429 for non-GET requests: return error with Retry-After info.
	if resp.StatusCode == http.StatusTooManyRequests {
		retryAfter := resp.Header.Get("Retry-After")
		msg := "rate limited (429)"
		if retryAfter != "" {
			msg = fmt.Sprintf("rate limited (429), retry after %s seconds", retryAfter)
		}
		apiErr := ParseErrorResponse(resp.StatusCode, respBody)
		apiErr.Operation = msg
		return nil, apiErr
	}

	if resp.StatusCode >= 400 {
		return nil, ParseErrorResponse(resp.StatusCode, respBody)
	}

	if c.debug {
		c.logResponse(resp)
	}

	return respBody, nil
}

// retryGet retries a GET request with exponential backoff on 429 or 5xx responses.
func (c *Client) retryGet(ctx context.Context, method, path string, query url.Values, body any, accessToken string, lastResp *http.Response, lastBody []byte) ([]byte, error) {
	delay := initialDelay

	for attempt := 0; attempt < maxRetries; attempt++ {
		// For 429, check Retry-After header.
		if lastResp.StatusCode == http.StatusTooManyRequests {
			if ra := lastResp.Header.Get("Retry-After"); ra != "" {
				if secs, err := strconv.Atoi(ra); err == nil {
					delay = time.Duration(secs) * time.Second
				}
			}
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}

		req, err := c.buildRequest(ctx, method, path, query, body)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+accessToken)

		if c.debug {
			fmt.Fprintf(debugWriter(), "[DEBUG] Retry %d/%d\n", attempt+1, maxRetries)
			c.logRequest(req)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("executing request (retry %d): %w", attempt+1, err)
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("reading response body (retry %d): %w", attempt+1, err)
		}

		if resp.StatusCode < 400 {
			if c.debug {
				c.logResponse(resp)
			}
			return respBody, nil
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			lastResp = resp
			lastBody = respBody
			delay *= backoffFactor
			continue
		}

		// Non-retryable error.
		return nil, ParseErrorResponse(resp.StatusCode, respBody)
	}

	return nil, ParseErrorResponse(lastResp.StatusCode, lastBody)
}

// refreshAndSave refreshes the token and saves it to disk.
func (c *Client) refreshAndSave(ctx context.Context, token *auth.Token) (*auth.Token, error) {
	newToken, err := auth.RefreshAccessToken(ctx, c.cfg, token)
	if err != nil {
		return nil, fmt.Errorf("refreshing token: %w", err)
	}
	if err := auth.SaveToken(c.cfg, newToken); err != nil {
		return nil, fmt.Errorf("saving refreshed token: %w", err)
	}
	return newToken, nil
}

// buildRequest creates an HTTP request with the given parameters.
func (c *Client) buildRequest(ctx context.Context, method, path string, query url.Values, body any) (*http.Request, error) {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("parsing URL: %w", err)
	}
	if query != nil {
		u.RawQuery = query.Encode()
	}

	var bodyReader io.Reader
	if body != nil {
		jsonBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshaling request body: %w", err)
		}
		bodyReader = bytes.NewBuffer(jsonBytes)
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	return req, nil
}

// logRequest logs request details to stderr, redacting the Authorization header.
func (c *Client) logRequest(req *http.Request) {
	w := debugWriter()
	fmt.Fprintf(w, "[DEBUG] %s %s\n", req.Method, req.URL.String())
	for key, values := range req.Header {
		for _, v := range values {
			if strings.EqualFold(key, "Authorization") {
				v = "Bearer [REDACTED]"
			}
			fmt.Fprintf(w, "[DEBUG]   %s: %s\n", key, v)
		}
	}
}

// logResponse logs response status to stderr.
func (c *Client) logResponse(resp *http.Response) {
	fmt.Fprintf(debugWriter(), "[DEBUG] Response: %s\n", resp.Status)
}

// Get is a convenience method for GET requests.
func (c *Client) Get(ctx context.Context, path string, query url.Values) ([]byte, error) {
	return c.Do(ctx, http.MethodGet, path, query, nil)
}

// Post is a convenience method for POST requests.
func (c *Client) Post(ctx context.Context, path string, body any) ([]byte, error) {
	return c.Do(ctx, http.MethodPost, path, nil, body)
}

// Put is a convenience method for PUT requests.
func (c *Client) Put(ctx context.Context, path string, body any) ([]byte, error) {
	return c.Do(ctx, http.MethodPut, path, nil, body)
}

// Delete is a convenience method for DELETE requests.
func (c *Client) Delete(ctx context.Context, path string, body any) ([]byte, error) {
	return c.Do(ctx, http.MethodDelete, path, nil, body)
}

// BuildRequest constructs a DryRunOutput without making any network calls.
// For bodies containing "file_data" fields, base64 values are truncated.
func (c *Client) BuildRequest(method, path string, query url.Values, body any) (*DryRunOutput, error) {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("parsing URL: %w", err)
	}
	if query != nil {
		u.RawQuery = query.Encode()
	}

	out := &DryRunOutput{
		Method: method,
		URL:    u.String(),
	}

	if body != nil {
		jsonBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshaling request body: %w", err)
		}
		jsonBytes = truncateFileData(jsonBytes)
		out.Body = json.RawMessage(jsonBytes)
	}

	return out, nil
}

func truncateFileData(data []byte) []byte {
	if !bytes.Contains(data, []byte(`"file_data"`)) {
		return data
	}
	var parsed any
	if err := json.Unmarshal(data, &parsed); err != nil {
		return data
	}
	truncated := truncateFileDataRecursive(parsed)
	result, err := json.Marshal(truncated)
	if err != nil {
		return data
	}
	return result
}

func truncateFileDataRecursive(v any) any {
	switch val := v.(type) {
	case map[string]any:
		for key, value := range val {
			if key == "file_data" {
				if s, ok := value.(string); ok && len(s) > 64 {
					val[key] = s[:64] + "...(truncated)"
				}
			} else {
				val[key] = truncateFileDataRecursive(value)
			}
		}
		return val
	case []any:
		for i, item := range val {
			val[i] = truncateFileDataRecursive(item)
		}
		return val
	default:
		return v
	}
}
