package api

import (
	"context"
	"net/url"
	"strconv"
)

func (c *Client) GetAccounts(ctx context.Context, available *bool) ([]byte, error) {
	query := url.Values{}
	if available != nil {
		query.Set("available", strconv.FormatBool(*available))
	}
	return c.Get(ctx, "/api/v3/accounts", query)
}
