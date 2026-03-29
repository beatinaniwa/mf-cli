package api

import (
	"context"
	"net/url"
	"strconv"

	"github.com/beatinaniwa/mf-cli/internal/model"
)

// JournalListParams holds query parameters for listing journals.
type JournalListParams struct {
	StartDate string
	EndDate   string
	AccountID string
	IsRealized *bool
	Page       *int
	PerPage    *int
}

// GetJournals retrieves a list of journals with optional filters.
// GET /api/v3/journals
func (c *Client) GetJournals(ctx context.Context, params JournalListParams) ([]byte, error) {
	query := url.Values{}
	if params.StartDate != "" {
		query.Set("start_date", params.StartDate)
	}
	if params.EndDate != "" {
		query.Set("end_date", params.EndDate)
	}
	if params.AccountID != "" {
		query.Set("account_id", params.AccountID)
	}
	if params.IsRealized != nil {
		query.Set("is_realized", strconv.FormatBool(*params.IsRealized))
	}
	if params.Page != nil {
		query.Set("page", strconv.Itoa(*params.Page))
	}
	if params.PerPage != nil {
		query.Set("per_page", strconv.Itoa(*params.PerPage))
	}
	return c.Get(ctx, "/api/v3/journals", query)
}

// GetJournal retrieves a single journal by ID.
// GET /api/v3/journals/{id}
func (c *Client) GetJournal(ctx context.Context, id string) ([]byte, error) {
	return c.Get(ctx, "/api/v3/journals/"+id, nil)
}

// CreateJournal creates a new journal entry.
// POST /api/v3/journals
func (c *Client) CreateJournal(ctx context.Context, req *model.CRUDJournalRequest) ([]byte, error) {
	return c.Post(ctx, "/api/v3/journals", req)
}

// UpdateJournal updates an existing journal entry.
// PUT /api/v3/journals/{id}
func (c *Client) UpdateJournal(ctx context.Context, id string, req *model.CRUDJournalRequest) ([]byte, error) {
	return c.Put(ctx, "/api/v3/journals/"+id, req)
}

// DeleteJournal deletes a journal entry by ID.
// DELETE /api/v3/journals/{id}
func (c *Client) DeleteJournal(ctx context.Context, id string) error {
	_, err := c.Delete(ctx, "/api/v3/journals/"+id, nil)
	return err
}
