package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/beatinaniwa/mf-cli/internal/auth"
	"github.com/beatinaniwa/mf-cli/internal/config"
	invoicemodel "github.com/beatinaniwa/mf-cli/internal/model/invoice"
	"github.com/beatinaniwa/mf-cli/internal/output"
	"github.com/spf13/cobra"
)

// Required-scope sets used by invoice command preflights. `data.write`
// is documented to grant both reference and update access, so read
// commands accept either scope.
var (
	invoiceReadScopes  = []string{auth.ScopeInvoiceRead, auth.ScopeInvoiceWrite}
	invoiceWriteScopes = []string{auth.ScopeInvoiceWrite}
)

// Client interfaces are defined here in the consumer package so
// internal/api stays focused on concrete operations; *api.Client
// satisfies each interface implicitly so production wiring needs no
// adapter and tests can substitute fakes freely.

// BillingClient covers the invoice billings endpoints.
type BillingClient interface {
	GetBillings(ctx context.Context, params api.BillingListParams) ([]byte, error)
	GetBilling(ctx context.Context, id string) ([]byte, error)
	CreateBilling(ctx context.Context, req *invoicemodel.CreateBillingRequest) ([]byte, error)
	UpdateBilling(ctx context.Context, id string, req *invoicemodel.UpdateBillingRequest) ([]byte, error)
	DeleteBilling(ctx context.Context, id string) error
}

// PartnerClient covers the invoice partners endpoints.
type PartnerClient interface {
	GetPartners(ctx context.Context, params api.PartnerListParams) ([]byte, error)
	GetPartner(ctx context.Context, id string) ([]byte, error)
}

// DepartmentClient covers the invoice departments endpoints.
type DepartmentClient interface {
	GetPartnerDepartments(ctx context.Context, partnerID string, params api.DepartmentListParams) ([]byte, error)
	GetPartnerDepartment(ctx context.Context, partnerID, departmentID string) ([]byte, error)
}

// ItemClient covers the invoice items endpoints.
type ItemClient interface {
	GetItems(ctx context.Context, params api.ItemListParams) ([]byte, error)
	GetItem(ctx context.Context, id string) ([]byte, error)
}

// InvoiceClient is the aggregate interface returned by cmdDeps.newClient.
type InvoiceClient interface {
	BillingClient
	PartnerClient
	DepartmentClient
	ItemClient
}

// cmdDeps groups the side effects an invoice command runner needs. The
// fields are factories rather than concrete values because RunE fires
// after flags are parsed, and we want each invocation to load fresh
// config and tokens (without forcing tests through that machinery).
type cmdDeps struct {
	loadConfig       func() (*config.Config, error)
	newClient        func(cfg *config.Config) (InvoiceClient, error)
	newDryRunBuilder func(cfg *config.Config) (DryRunBuilder, error)
	loadToken        func(cfg *config.Config) (*auth.Token, error)
	stdin            io.Reader
	stdout           io.Writer
	stderr           io.Writer
}

// productionDeps returns the standard wiring used by the real CLI.
func productionDeps() cmdDeps {
	return cmdDeps{
		loadConfig: config.Load,
		newClient: func(cfg *config.Config) (InvoiceClient, error) {
			return api.NewInvoiceClient(cfg, debug)
		},
		newDryRunBuilder: func(cfg *config.Config) (DryRunBuilder, error) {
			return api.NewInvoiceClient(cfg, debug)
		},
		loadToken: auth.LoadToken,
		stdin:     os.Stdin,
		stdout:    os.Stdout,
		stderr:    os.Stderr,
	}
}

// addInvoiceCommands registers all invoice subcommands under root.
// Implemented as a function (rather than init()-only registration) so
// tests can build an isolated root and inspect what was attached
// without touching the package-global rootCmd.
func addInvoiceCommands(root *cobra.Command, deps cmdDeps) {
	root.AddCommand(newInvoicesCmd(deps))
	root.AddCommand(newInvoicePartnersCmd(deps))
	root.AddCommand(newInvoiceDepartmentsCmd(deps))
	root.AddCommand(newInvoiceItemsCmd(deps))
}

// invoiceCommonOptions captures the persistent flags every invoice
// command needs to read out of the cobra layer.
type invoiceCommonOptions struct {
	Format string
	Fields string
	Debug  bool
}

func parseInvoiceCommonOptions(cmd *cobra.Command) invoiceCommonOptions {
	getStr := func(name, fallback string) string {
		if v, err := cmd.Flags().GetString(name); err == nil && v != "" {
			return v
		}
		return fallback
	}
	getBool := func(name string) bool {
		if cmd.Flags().Lookup(name) == nil {
			return false
		}
		v, _ := cmd.Flags().GetBool(name)
		return v
	}
	return invoiceCommonOptions{
		Format: getStr("format", "json"),
		Fields: getStr("fields", ""),
		Debug:  getBool("debug"),
	}
}

// requireInvoiceScope confirms the saved token carries one of the
// supplied scopes. An empty scope list on the token is treated as
// "unknown" and allowed through — api.Client.Do still gets a chance to
// surface the API's insufficient_scope response.
func requireInvoiceScope(token *auth.Token, scopes ...string) error {
	if token == nil || len(token.Scopes) == 0 {
		return nil
	}
	if auth.HasAnyScope(token, scopes...) {
		return nil
	}
	return &invoiceScopeError{requiredScopes: scopes}
}

type invoiceScopeError struct {
	requiredScopes []string
}

func (e *invoiceScopeError) Error() string {
	return "your token does not include the required invoice scope (" +
		strings.Join(e.requiredScopes, " or ") +
		"). Run `unset MF_SCOPES && mf auth login --scopes all` to re-authenticate with both invoice scopes."
}

// addInvoicePaginationFlags registers the standard --page / --per-page
// flags on cmd. All four invoice list commands use the same shape, so
// keep their definitions in lockstep.
func addInvoicePaginationFlags(cmd *cobra.Command) {
	cmd.Flags().Int("page", 0, "page number (1-based)")
	cmd.Flags().Int("per-page", 0, "page size (1..100)")
}

// parseInvoicePaginationFlags reads --page / --per-page, returning
// pointers so callers can distinguish "not provided" from a value of 0.
func parseInvoicePaginationFlags(cmd *cobra.Command) (page, perPage *int) {
	if cmd.Flags().Changed("page") {
		v, _ := cmd.Flags().GetInt("page")
		page = &v
	}
	if cmd.Flags().Changed("per-page") {
		v, _ := cmd.Flags().GetInt("per-page")
		perPage = &v
	}
	return page, perPage
}

// validateInvoicePagination enforces the bounds the API documents for
// page (>=1) and per_page (1..100).
func validateInvoicePagination(page, perPage *int) error {
	if page != nil && *page < 1 {
		return fmt.Errorf("--page must be >= 1")
	}
	if perPage != nil && (*perPage < 1 || *perPage > 100) {
		return fmt.Errorf("--per-page must be between 1 and 100")
	}
	return nil
}

// renderInvoiceTable is the shared table renderer for invoice list
// responses. The Invoice API wraps every list payload in
// {"data":[...], "pagination":{...}}; we extract data, then build rows
// by reading fieldKeys[i] out of each row map.
//
// fieldKeys must be the same length as headers; missing or nil values
// render as the empty string.
func renderInvoiceTable(w io.Writer, data []byte, headers, fieldKeys []string) error {
	var resp struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		_, _ = w.Write(data)
		return nil
	}
	rows := make([][]string, 0, len(resp.Data))
	for _, row := range resp.Data {
		cells := make([]string, len(fieldKeys))
		for i, key := range fieldKeys {
			cells[i] = stringifyCell(row[key])
		}
		rows = append(rows, cells)
	}
	output.PrintTable(w, headers, rows)
	return nil
}

// stringifyCell renders a JSON-decoded cell for table output, treating
// nil as the empty string.
func stringifyCell(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}
