package api

import (
	"context"
	"net/url"
	"strconv"
	"strings"
)

// TBParams holds query parameters for trial balance reports.
type TBParams struct {
	FiscalYear     *int
	StartMonth     *int
	EndMonth       *int
	StartDate      string
	EndDate        string
	WithSubAccounts *bool
	IncludeTax     *bool
	JournalTypes   []string
}

// TransitionParams holds query parameters for transition reports.
type TransitionParams struct {
	Type            string
	FiscalYear      *int
	StartMonth      *int
	EndMonth        *int
	WithSubAccounts *bool
	IncludeTax      *bool
}

// GetTrialBalanceBS retrieves the trial balance (balance sheet).
// GET /api/v3/reports/trial_balance_bs
func (c *Client) GetTrialBalanceBS(ctx context.Context, params TBParams) ([]byte, error) {
	return c.Get(ctx, "/api/v3/reports/trial_balance_bs", params.toQuery())
}

// GetTrialBalancePL retrieves the trial balance (profit and loss).
// GET /api/v3/reports/trial_balance_pl
func (c *Client) GetTrialBalancePL(ctx context.Context, params TBParams) ([]byte, error) {
	return c.Get(ctx, "/api/v3/reports/trial_balance_pl", params.toQuery())
}

// GetTransitionBS retrieves the balance sheet transition report.
// GET /api/v3/reports/transition_bs
func (c *Client) GetTransitionBS(ctx context.Context, params TransitionParams) ([]byte, error) {
	return c.Get(ctx, "/api/v3/reports/transition_bs", params.toQuery())
}

// GetTransitionPL retrieves the profit and loss transition report.
// GET /api/v3/reports/transition_pl
func (c *Client) GetTransitionPL(ctx context.Context, params TransitionParams) ([]byte, error) {
	return c.Get(ctx, "/api/v3/reports/transition_pl", params.toQuery())
}

// toQuery converts TBParams to URL query values.
func (p TBParams) toQuery() url.Values {
	query := url.Values{}
	if p.FiscalYear != nil {
		query.Set("fiscal_year", strconv.Itoa(*p.FiscalYear))
	}
	if p.StartMonth != nil {
		query.Set("start_month", strconv.Itoa(*p.StartMonth))
	}
	if p.EndMonth != nil {
		query.Set("end_month", strconv.Itoa(*p.EndMonth))
	}
	if p.StartDate != "" {
		query.Set("start_date", p.StartDate)
	}
	if p.EndDate != "" {
		query.Set("end_date", p.EndDate)
	}
	if p.WithSubAccounts != nil {
		query.Set("with_sub_accounts", strconv.FormatBool(*p.WithSubAccounts))
	}
	if p.IncludeTax != nil {
		query.Set("include_tax", strconv.FormatBool(*p.IncludeTax))
	}
	for _, jt := range p.JournalTypes {
		query.Add("journal_types", strings.TrimSpace(jt))
	}
	return query
}

// toQuery converts TransitionParams to URL query values.
func (p TransitionParams) toQuery() url.Values {
	query := url.Values{}
	if p.Type != "" {
		query.Set("type", p.Type)
	}
	if p.FiscalYear != nil {
		query.Set("fiscal_year", strconv.Itoa(*p.FiscalYear))
	}
	if p.StartMonth != nil {
		query.Set("start_month", strconv.Itoa(*p.StartMonth))
	}
	if p.EndMonth != nil {
		query.Set("end_month", strconv.Itoa(*p.EndMonth))
	}
	if p.WithSubAccounts != nil {
		query.Set("with_sub_accounts", strconv.FormatBool(*p.WithSubAccounts))
	}
	if p.IncludeTax != nil {
		query.Set("include_tax", strconv.FormatBool(*p.IncludeTax))
	}
	return query
}
