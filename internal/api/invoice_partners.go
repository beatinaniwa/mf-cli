package api

import (
	"context"
	"net/url"
	"strconv"
)

// PartnerListParams holds query parameters for `GET /api/v3/partners`.
//
// All filter fields accept comma-separated values per the spec.
type PartnerListParams struct {
	Name       string
	Code       string
	NameKana   string
	PartnerPic string
	OfficePic  string
	Page       *int
	PerPage    *int
}

// GetPartners retrieves a paginated list of partners.
// GET /api/v3/partners
func (c *Client) GetPartners(ctx context.Context, params PartnerListParams) ([]byte, error) {
	q := url.Values{}
	if params.Name != "" {
		q.Set("name", params.Name)
	}
	if params.Code != "" {
		q.Set("code", params.Code)
	}
	if params.NameKana != "" {
		q.Set("name_kana", params.NameKana)
	}
	if params.PartnerPic != "" {
		q.Set("partner_pic", params.PartnerPic)
	}
	if params.OfficePic != "" {
		q.Set("office_pic", params.OfficePic)
	}
	if params.Page != nil {
		q.Set("page", strconv.Itoa(*params.Page))
	}
	if params.PerPage != nil {
		q.Set("per_page", strconv.Itoa(*params.PerPage))
	}
	return c.Get(ctx, invoicePath("/partners"), q)
}

// GetPartner retrieves a single partner by ID.
// GET /api/v3/partners/{partner_id}
func (c *Client) GetPartner(ctx context.Context, id string) ([]byte, error) {
	if err := requireNonBlankPathID("partner_id", id); err != nil {
		return nil, err
	}
	return c.Get(ctx, invoicePath("/partners/", escapeID(id)), nil)
}
