package api

import "context"

// GetDepartments retrieves the list of departments.
// GET /api/v3/departments
func (c *Client) GetDepartments(ctx context.Context) ([]byte, error) {
	return c.Get(ctx, "/api/v3/departments", nil)
}
