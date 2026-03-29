package api

import "context"

// GetOffice retrieves office information.
// GET /api/v3/offices
func (c *Client) GetOffice(ctx context.Context) ([]byte, error) {
	return c.Get(ctx, "/api/v3/offices", nil)
}
