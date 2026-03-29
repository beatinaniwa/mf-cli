package api

import (
	"context"

	"github.com/beatinaniwa/mf-cli/internal/model"
)

// CreateTransactions creates transactions for a connected account.
// POST /api/v3/transactions
func (c *Client) CreateTransactions(ctx context.Context, req *model.PostTransactionsRequest) ([]byte, error) {
	return c.Post(ctx, "/api/v3/transactions", req)
}
