package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	maxRetries   = 3
	initialDelay = 1 * time.Second
)

// TokenSource provides access tokens for API authentication.
type TokenSource interface {
	Token() (string, error)
	Refresh() (string, error)
}

// Client is an HTTP client for the MoneyForward Accounting API.
type Client struct {
	httpClient  *http.Client
	baseURL     string
	tokenSource TokenSource
}

// New creates a new Client.
func New(baseURL string, ts TokenSource) *Client {
	return &Client{
		httpClient:  &http.Client{Timeout: 30 * time.Second},
		baseURL:     baseURL,
		tokenSource: ts,
	}
}

// Get performs a GET request to the given path with optional query parameters.
func (c *Client) Get(ctx context.Context, path string, query url.Values) ([]byte, error) {
	return c.do(ctx, http.MethodGet, path, query)
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values) ([]byte, error) {
	token, err := c.tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("getting token: %w", err)
	}

	status, body, resp, err := c.sendRequest(ctx, method, path, query, token) //nolint:bodyclose // body is closed inside sendRequest
	if err != nil {
		return nil, err
	}

	if status == http.StatusUnauthorized {
		newToken, refreshErr := c.tokenSource.Refresh()
		if refreshErr != nil {
			return nil, fmt.Errorf("refreshing token: %w", refreshErr)
		}
		status, body, resp, err = c.sendRequest(ctx, method, path, query, newToken) //nolint:bodyclose // body is closed inside sendRequest
		if err != nil {
			return nil, err
		}
		token = newToken
	}

	if method == http.MethodGet && (status == http.StatusTooManyRequests || status >= 500) {
		return c.retryWithBackoff(ctx, method, path, query, token, resp)
	}

	if status >= 400 {
		return nil, fmt.Errorf("API error %d: %s", status, body)
	}

	return body, nil
}

// sendRequest builds and executes a single HTTP request, returning the status
// code, response body, and the raw response (for header inspection on retries).
func (c *Client) sendRequest(ctx context.Context, method, path string, query url.Values, token string) (int, []byte, *http.Response, error) {
	req, err := c.buildRequest(ctx, method, path, query)
	if err != nil {
		return 0, nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, nil, fmt.Errorf("reading response body: %w", err)
	}

	return resp.StatusCode, body, resp, nil
}

func (c *Client) retryWithBackoff(ctx context.Context, method, path string, query url.Values, token string, lastResp *http.Response) ([]byte, error) {
	delay := initialDelay
	for attempt := 0; attempt < maxRetries; attempt++ {
		if ra := lastResp.Header.Get("Retry-After"); ra != "" {
			if secs, err := strconv.Atoi(ra); err == nil {
				delay = time.Duration(secs) * time.Second
			}
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}

		status, body, resp, err := c.sendRequest(ctx, method, path, query, token) //nolint:bodyclose // body is closed inside sendRequest
		if err != nil {
			return nil, err
		}

		if status < 400 {
			return body, nil
		}
		if status == http.StatusTooManyRequests || status >= 500 {
			lastResp = resp
			delay *= 2
			continue
		}
		return nil, fmt.Errorf("API error %d: %s", status, body)
	}
	return nil, fmt.Errorf("API error %d: max retries exceeded", lastResp.StatusCode)
}

// GetAllPages fetches all pages for a paginated endpoint and returns the
// combined items as a JSON array. key is the JSON field containing the items
// array (e.g. "accounts", "journals").
func (c *Client) GetAllPages(ctx context.Context, path string, query url.Values, key string) ([]byte, error) {
	q := url.Values{}
	for k, v := range query {
		q[k] = v
	}
	q.Set("page", "1")

	first, err := c.Get(ctx, path, q)
	if err != nil {
		return nil, err
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(first, &envelope); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	var meta struct {
		TotalPages int `json:"total_pages"`
		TotalCount int `json:"total_count"`
	}
	if err := json.Unmarshal(envelope["metadata"], &meta); err != nil {
		return nil, fmt.Errorf("parsing metadata: %w", err)
	}

	allItems := make([]json.RawMessage, 0, meta.TotalCount)
	if err := json.Unmarshal(envelope[key], &allItems); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", key, err)
	}

	for page := 2; page <= meta.TotalPages; page++ {
		q.Set("page", strconv.Itoa(page))
		data, err := c.Get(ctx, path, q)
		if err != nil {
			return nil, fmt.Errorf("fetching page %d: %w", page, err)
		}

		var env map[string]json.RawMessage
		if err := json.Unmarshal(data, &env); err != nil {
			return nil, fmt.Errorf("parsing page %d: %w", page, err)
		}

		var items []json.RawMessage
		if err := json.Unmarshal(env[key], &items); err != nil {
			return nil, fmt.Errorf("parsing %s on page %d: %w", key, page, err)
		}
		allItems = append(allItems, items...)
	}

	return json.Marshal(allItems)
}

func (c *Client) buildRequest(ctx context.Context, method, path string, query url.Values) (*http.Request, error) {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("parsing URL: %w", err)
	}
	if query != nil {
		u.RawQuery = query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	return req, nil
}
