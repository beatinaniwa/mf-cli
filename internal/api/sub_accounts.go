package api

import (
	"context"
	"net/url"
)

// GetSubAccounts retrieves the list of sub-accounts for a given account.
// GET /api/v3/sub_accounts
func (c *Client) GetSubAccounts(ctx context.Context, accountID string) ([]byte, error) {
	query := url.Values{}
	if accountID != "" {
		query.Set("account_id", accountID)
	}
	return c.Get(ctx, "/api/v3/sub_accounts", query)
}
