package api

import (
	"context"
	"net/url"
	"strconv"
)

// DepartmentListParams holds query parameters for
// `GET /api/v3/partners/{partner_id}/departments`.
type DepartmentListParams struct {
	Page    *int
	PerPage *int
}

// GetPartnerDepartments retrieves the departments belonging to a
// partner.
// GET /api/v3/partners/{partner_id}/departments
func (c *Client) GetPartnerDepartments(ctx context.Context, partnerID string, params DepartmentListParams) ([]byte, error) {
	if err := requireNonBlankPathID("partner_id", partnerID); err != nil {
		return nil, err
	}
	q := url.Values{}
	if params.Page != nil {
		q.Set("page", strconv.Itoa(*params.Page))
	}
	if params.PerPage != nil {
		q.Set("per_page", strconv.Itoa(*params.PerPage))
	}
	return c.Get(ctx, invoicePath("/partners/", escapeID(partnerID), "/departments"), q)
}

// GetPartnerDepartment retrieves a single department under a partner.
// GET /api/v3/partners/{partner_id}/departments/{department_id}
func (c *Client) GetPartnerDepartment(ctx context.Context, partnerID, departmentID string) ([]byte, error) {
	if err := requireNonBlankPathID("partner_id", partnerID); err != nil {
		return nil, err
	}
	if err := requireNonBlankPathID("department_id", departmentID); err != nil {
		return nil, err
	}
	return c.Get(ctx, invoicePath("/partners/", escapeID(partnerID), "/departments/", escapeID(departmentID)), nil)
}
