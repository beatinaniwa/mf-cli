package api

import (
	"context"
	"net/url"
	"strconv"

	invoicemodel "github.com/beatinaniwa/mf-cli/internal/model/invoice"
)

// BillingListParams holds query parameters for `GET /api/v3/billings`.
//
// status / tags / document_number / partner_name accept comma-separated
// values per the spec; we therefore keep them as raw strings rather
// than slices to avoid encoding ambiguity. Per the spec, when `q` is
// supplied the field-specific filters are ignored — callers should
// reject that combination at the CLI layer.
type BillingListParams struct {
	Page           *int
	PerPage        *int
	RangeKey       string
	From           string
	To             string
	Q              string
	PartnerID      string
	DocumentNumber string
	Status         string
	PartnerName    string
	Tags           string
}

// GetBillings retrieves a paginated list of billings.
// GET /api/v3/billings
func (c *Client) GetBillings(ctx context.Context, params BillingListParams) ([]byte, error) {
	q := url.Values{}
	if params.Page != nil {
		q.Set("page", strconv.Itoa(*params.Page))
	}
	if params.PerPage != nil {
		q.Set("per_page", strconv.Itoa(*params.PerPage))
	}
	if params.RangeKey != "" {
		q.Set("range_key", params.RangeKey)
	}
	if params.From != "" {
		q.Set("from", params.From)
	}
	if params.To != "" {
		q.Set("to", params.To)
	}
	if params.Q != "" {
		q.Set("q", params.Q)
	}
	if params.PartnerID != "" {
		q.Set("partner_id", params.PartnerID)
	}
	if params.DocumentNumber != "" {
		q.Set("document_number", params.DocumentNumber)
	}
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	if params.PartnerName != "" {
		q.Set("partner_name", params.PartnerName)
	}
	if params.Tags != "" {
		q.Set("tags", params.Tags)
	}
	return c.Get(ctx, invoicePath("/billings"), q)
}

// GetBilling retrieves a single billing by ID.
// GET /api/v3/billings/{billing_id}
func (c *Client) GetBilling(ctx context.Context, id string) ([]byte, error) {
	if err := requireNonBlankPathID("billing_id", id); err != nil {
		return nil, err
	}
	return c.Get(ctx, invoicePath("/billings/", escapeID(id)), nil)
}

// CreateBilling creates a new invoice using the invoice-template
// endpoint (this is the documented invoice-system-compliant create).
// POST /api/v3/invoice_template_billings
func (c *Client) CreateBilling(ctx context.Context, req *invoicemodel.CreateBillingRequest) ([]byte, error) {
	return c.Post(ctx, invoicePath("/invoice_template_billings"), req)
}

// UpdateBilling updates an existing billing.
// PUT /api/v3/billings/{billing_id}
func (c *Client) UpdateBilling(ctx context.Context, id string, req *invoicemodel.UpdateBillingRequest) ([]byte, error) {
	if err := requireNonBlankPathID("billing_id", id); err != nil {
		return nil, err
	}
	return c.Put(ctx, invoicePath("/billings/", escapeID(id)), req)
}

// DeleteBilling deletes a billing by ID.
// DELETE /api/v3/billings/{billing_id}
func (c *Client) DeleteBilling(ctx context.Context, id string) error {
	if err := requireNonBlankPathID("billing_id", id); err != nil {
		return err
	}
	_, err := c.Delete(ctx, invoicePath("/billings/", escapeID(id)), nil)
	return err
}

// BuildCreateBillingRequest is a dry-run helper.
func (c *Client) BuildCreateBillingRequest(req *invoicemodel.CreateBillingRequest) (*DryRunOutput, error) {
	return c.BuildRequest("POST", invoicePath("/invoice_template_billings"), nil, req)
}

// BuildUpdateBillingRequest is a dry-run helper.
func (c *Client) BuildUpdateBillingRequest(id string, req *invoicemodel.UpdateBillingRequest) (*DryRunOutput, error) {
	if err := requireNonBlankPathID("billing_id", id); err != nil {
		return nil, err
	}
	return c.BuildRequest("PUT", invoicePath("/billings/", escapeID(id)), nil, req)
}

// BuildDeleteBillingRequest is a dry-run helper.
func (c *Client) BuildDeleteBillingRequest(id string) (*DryRunOutput, error) {
	if err := requireNonBlankPathID("billing_id", id); err != nil {
		return nil, err
	}
	return c.BuildRequest("DELETE", invoicePath("/billings/", escapeID(id)), nil, nil)
}
