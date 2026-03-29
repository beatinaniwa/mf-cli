package api

import (
	"context"

	"github.com/beatinaniwa/mf-cli/internal/model"
)

// CreateVouchers uploads voucher files.
// POST /api/v3/vouchers
func (c *Client) CreateVouchers(ctx context.Context, req *model.PostVouchersRequest) ([]byte, error) {
	return c.Post(ctx, "/api/v3/vouchers", req)
}

// DeleteVouchers deletes a voucher file.
// DELETE /api/v3/vouchers
func (c *Client) DeleteVouchers(ctx context.Context, req *model.DeleteVouchersRequest) error {
	_, err := c.Delete(ctx, "/api/v3/vouchers", req)
	return err
}
