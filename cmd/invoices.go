package cmd

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/beatinaniwa/mf-cli/internal/api"
	invoicemodel "github.com/beatinaniwa/mf-cli/internal/model/invoice"
	"github.com/beatinaniwa/mf-cli/internal/validate"
	"github.com/spf13/cobra"
)

// validRangeKeys mirrors the spec enum on `range_key` for `GET /billings`.
var validRangeKeys = []string{"billing_date", "due_date", "sales_date", "created_at", "updated_at"}

// newInvoicesCmd returns the `mf invoices` subcommand tree.
func newInvoicesCmd(deps cmdDeps) *cobra.Command {
	root := &cobra.Command{
		Use:           "invoices",
		Short:         "Manage MoneyForward Invoice API billings",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.AddCommand(newInvoicesListCmd(deps))
	root.AddCommand(newInvoicesGetCmd(deps))
	root.AddCommand(newInvoicesCreateCmd(deps))
	root.AddCommand(newInvoicesUpdateCmd(deps))
	root.AddCommand(newInvoicesDeleteCmd(deps))
	return root
}

func newInvoicesListCmd(deps cmdDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "list",
		Short:         "List invoices (billings)",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseInvoicesListOptions(cmd, args)
			if err != nil {
				return err
			}
			if err := runInvoicesList(deps, opts); err != nil {
				exitInvoiceAPIError(err)
			}
			return nil
		},
	}
	addInvoicePaginationFlags(cmd)
	cmd.Flags().String("range-key", "", "field used for date range filtering ("+strings.Join(validRangeKeys, "|")+")")
	cmd.Flags().String("from", "", "range start date")
	cmd.Flags().String("to", "", "range end date")
	cmd.Flags().String("q", "", "free-text search (overrides other field-specific filters)")
	cmd.Flags().String("partner-id", "", "filter by partner ID")
	cmd.Flags().String("document-number", "", "filter by billing number (CSV-supported)")
	cmd.Flags().String("status", "", "filter by status (CSV-supported)")
	cmd.Flags().String("partner-name", "", "filter by partner name (CSV-supported)")
	cmd.Flags().String("tags", "", "filter by tag names (CSV-supported)")
	return cmd
}

func runInvoicesList(deps cmdDeps, opts invoicesListOptions) error {
	if err := validateInvoiceListOptions(opts); err != nil {
		return err
	}

	cfg, err := deps.loadConfig()
	if err != nil {
		return err
	}
	tok, err := deps.loadToken(cfg)
	if err == nil {
		if err := requireInvoiceScope(tok, invoiceReadScopes...); err != nil {
			return err
		}
	}
	client, err := deps.newClient(cfg)
	if err != nil {
		return err
	}

	params := api.BillingListParams{
		Page: opts.Page, PerPage: opts.PerPage,
		RangeKey: opts.RangeKey, From: opts.From, To: opts.To,
		Q: opts.Q, PartnerID: opts.PartnerID,
		DocumentNumber: opts.DocumentNumber, Status: opts.Status,
		PartnerName: opts.PartnerName, Tags: opts.Tags,
	}
	data, err := client.GetBillings(context.Background(), params)
	if err != nil {
		return err
	}
	return outputResultTo(deps.stdout, data, opts.Format, opts.Fields, billingsTableRenderer)
}

func validateInvoiceListOptions(opts invoicesListOptions) error {
	if opts.RangeKey != "" {
		if err := validate.ValidateEnum(opts.RangeKey, validRangeKeys); err != nil {
			return fmt.Errorf("--range-key: %w", err)
		}
	}
	if opts.From != "" {
		if err := validate.ValidateInvoiceDate(opts.From); err != nil {
			return fmt.Errorf("--from: %w", err)
		}
	}
	if opts.To != "" {
		if err := validate.ValidateInvoiceDate(opts.To); err != nil {
			return fmt.Errorf("--to: %w", err)
		}
	}
	if err := validateInvoicePagination(opts.Page, opts.PerPage); err != nil {
		return err
	}
	// Spec note: only document_number / status / partner_name / tags
	// are documented as ignored when `q` is supplied. Date range and
	// partner_id remain effective alongside q, so we keep them out of
	// the conflict list.
	if opts.Q != "" {
		conflicts := []string{}
		if opts.Status != "" {
			conflicts = append(conflicts, "--status")
		}
		if opts.Tags != "" {
			conflicts = append(conflicts, "--tags")
		}
		if opts.DocumentNumber != "" {
			conflicts = append(conflicts, "--document-number")
		}
		if opts.PartnerName != "" {
			conflicts = append(conflicts, "--partner-name")
		}
		if len(conflicts) > 0 {
			return fmt.Errorf("--q cannot be combined with %s; the API ignores those filters when q is supplied",
				strings.Join(conflicts, ", "))
		}
	}
	return nil
}

func newInvoicesGetCmd(deps cmdDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "get <id>",
		Short:         "Get a single invoice by ID",
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseInvoicesGetOptions(cmd, args)
			if err != nil {
				return err
			}
			if err := runInvoicesGet(deps, opts); err != nil {
				exitInvoiceAPIError(err)
			}
			return nil
		},
	}
	return cmd
}

func runInvoicesGet(deps cmdDeps, opts invoicesGetOptions) error {
	if strings.TrimSpace(opts.ID) == "" {
		return fmt.Errorf("invoice id is required")
	}
	cfg, err := deps.loadConfig()
	if err != nil {
		return err
	}
	tok, err := deps.loadToken(cfg)
	if err == nil {
		if err := requireInvoiceScope(tok, invoiceReadScopes...); err != nil {
			return err
		}
	}
	client, err := deps.newClient(cfg)
	if err != nil {
		return err
	}
	data, err := client.GetBilling(context.Background(), opts.ID)
	if err != nil {
		return err
	}
	return outputResultTo(deps.stdout, data, opts.Format, opts.Fields, nil)
}

func newInvoicesCreateCmd(deps cmdDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "create",
		Short:         "Create a new invoice draft (POST /api/v3/invoice_template_billings)",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseInvoicesCreateOptions(cmd, args)
			if err != nil {
				return err
			}
			if err := runInvoicesCreate(deps, opts); err != nil {
				exitInvoiceAPIError(err)
			}
			return nil
		},
	}
	cmd.Flags().String("json", "", `request body as JSON (or "-" for stdin)`)
	cmd.Flags().Bool("dry-run", false, "print the request without sending it")
	return cmd
}

func runInvoicesCreate(deps cmdDeps, opts invoicesCreateOptions) error {
	if opts.JSONInput == "" {
		return fmt.Errorf("--json is required (use \"-\" to read from stdin)")
	}
	var req invoicemodel.CreateBillingRequest
	if err := readAndUnmarshalJSONUseNumber(deps.stdin, opts.JSONInput, &req); err != nil {
		return err
	}
	if err := validate.ValidateInvoiceCreateRequest(&req); err != nil {
		return err
	}
	cfg, err := deps.loadConfig()
	if err != nil {
		return err
	}

	if opts.DryRun {
		builder, err := deps.newDryRunBuilder(cfg)
		if err != nil {
			return err
		}
		return handleDryRunTo(deps.stdout, builder, "POST", "/api/v3/invoice_template_billings", &req)
	}

	tok, err := deps.loadToken(cfg)
	if err == nil {
		if err := requireInvoiceScope(tok, invoiceWriteScopes...); err != nil {
			return err
		}
	}
	client, err := deps.newClient(cfg)
	if err != nil {
		return err
	}
	data, err := client.CreateBilling(context.Background(), &req)
	if err != nil {
		return err
	}
	return outputResultTo(deps.stdout, data, opts.Format, opts.Fields, nil)
}

func newInvoicesUpdateCmd(deps cmdDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "update <id>",
		Short:         "Update an existing invoice (PUT /api/v3/billings/{id})",
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseInvoicesUpdateOptions(cmd, args)
			if err != nil {
				return err
			}
			if err := runInvoicesUpdate(deps, opts); err != nil {
				exitInvoiceAPIError(err)
			}
			return nil
		},
	}
	cmd.Flags().String("json", "", `request body as JSON (or "-" for stdin)`)
	cmd.Flags().Bool("dry-run", false, "print the request without sending it")
	return cmd
}

func runInvoicesUpdate(deps cmdDeps, opts invoicesUpdateOptions) error {
	if strings.TrimSpace(opts.ID) == "" {
		return fmt.Errorf("invoice id is required")
	}
	if opts.JSONInput == "" {
		return fmt.Errorf("--json is required (use \"-\" to read from stdin)")
	}
	var req invoicemodel.UpdateBillingRequest
	if err := readAndUnmarshalJSONUseNumber(deps.stdin, opts.JSONInput, &req); err != nil {
		return err
	}
	if err := validate.ValidateInvoiceUpdateRequest(&req); err != nil {
		return err
	}

	cfg, err := deps.loadConfig()
	if err != nil {
		return err
	}

	if opts.DryRun {
		builder, err := deps.newDryRunBuilder(cfg)
		if err != nil {
			return err
		}
		return handleDryRunTo(deps.stdout, builder, "PUT", "/api/v3/billings/"+url.PathEscape(opts.ID), &req)
	}

	tok, err := deps.loadToken(cfg)
	if err == nil {
		if err := requireInvoiceScope(tok, invoiceWriteScopes...); err != nil {
			return err
		}
	}
	client, err := deps.newClient(cfg)
	if err != nil {
		return err
	}
	data, err := client.UpdateBilling(context.Background(), opts.ID, &req)
	if err != nil {
		return err
	}
	return outputResultTo(deps.stdout, data, opts.Format, opts.Fields, nil)
}

func newInvoicesDeleteCmd(deps cmdDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "delete <id>",
		Short:         "Delete an invoice (DELETE /api/v3/billings/{id})",
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseInvoicesDeleteOptions(cmd, args)
			if err != nil {
				return err
			}
			if err := runInvoicesDelete(deps, opts); err != nil {
				exitInvoiceAPIError(err)
			}
			return nil
		},
	}
	cmd.Flags().Bool("dry-run", false, "print the request without sending it")
	return cmd
}

func runInvoicesDelete(deps cmdDeps, opts invoicesDeleteOptions) error {
	if strings.TrimSpace(opts.ID) == "" {
		return fmt.Errorf("invoice id is required")
	}
	cfg, err := deps.loadConfig()
	if err != nil {
		return err
	}

	if opts.DryRun {
		builder, err := deps.newDryRunBuilder(cfg)
		if err != nil {
			return err
		}
		return handleDryRunTo(deps.stdout, builder, "DELETE", "/api/v3/billings/"+url.PathEscape(opts.ID), nil)
	}

	tok, err := deps.loadToken(cfg)
	if err == nil {
		if err := requireInvoiceScope(tok, invoiceWriteScopes...); err != nil {
			return err
		}
	}
	client, err := deps.newClient(cfg)
	if err != nil {
		return err
	}
	if err := client.DeleteBilling(context.Background(), opts.ID); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(deps.stdout, `{"ok": true}`)
	return nil
}

func billingsTableRenderer(w io.Writer, data []byte) error {
	return renderInvoiceTable(w, data,
		[]string{"ID", "BILLING_NUMBER", "PARTNER_NAME", "BILLING_DATE", "DUE_DATE", "TOTAL_PRICE", "PAYMENT_STATUS"},
		[]string{"id", "billing_number", "partner_name", "billing_date", "due_date", "total_price", "payment_status"},
	)
}
