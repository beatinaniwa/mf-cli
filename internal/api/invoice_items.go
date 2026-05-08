package api

import (
	"context"
	"net/url"
	"strconv"
)

// ItemListParams holds query parameters for `GET /api/v3/items`.
//
// Both Name and Code accept comma-separated values per the spec.
type ItemListParams struct {
	Name    string
	Code    string
	Page    *int
	PerPage *int
}

// GetItems retrieves a paginated list of items.
// GET /api/v3/items
func (c *Client) GetItems(ctx context.Context, params ItemListParams) ([]byte, error) {
	q := url.Values{}
	if params.Name != "" {
		q.Set("name", params.Name)
	}
	if params.Code != "" {
		q.Set("code", params.Code)
	}
	if params.Page != nil {
		q.Set("page", strconv.Itoa(*params.Page))
	}
	if params.PerPage != nil {
		q.Set("per_page", strconv.Itoa(*params.PerPage))
	}
	return c.Get(ctx, invoicePath("/items"), q)
}

// GetItem retrieves a single item by ID.
// GET /api/v3/items/{item_id}
func (c *Client) GetItem(ctx context.Context, id string) ([]byte, error) {
	if err := requireNonBlankPathID("item_id", id); err != nil {
		return nil, err
	}
	return c.Get(ctx, invoicePath("/items/", escapeID(id)), nil)
}
