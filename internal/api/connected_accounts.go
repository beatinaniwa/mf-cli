package api

import "context"

// GetConnectedAccounts retrieves the list of connected accounts.
// GET /api/v3/connected_accounts
func (c *Client) GetConnectedAccounts(ctx context.Context) ([]byte, error) {
	return c.Get(ctx, "/api/v3/connected_accounts", nil)
}
