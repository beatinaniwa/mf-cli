package cmd

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/spf13/cobra"
)

func newInvoiceDepartmentsCmd(deps cmdDeps) *cobra.Command {
	root := &cobra.Command{
		Use:           "invoice-departments",
		Short:         "List or fetch invoice partner departments",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newInvoiceDepartmentsListCmd(deps))
	root.AddCommand(newInvoiceDepartmentsGetCmd(deps))
	return root
}

func newInvoiceDepartmentsListCmd(deps cmdDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "list",
		Short:         "List departments under a partner (--partner-id required)",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseInvoiceDepartmentsListOptions(cmd, args)
			if err != nil {
				return err
			}
			if err := runInvoiceDepartmentsList(deps, opts); err != nil {
				exitInvoiceAPIError(err)
			}
			return nil
		},
	}
	addInvoicePaginationFlags(cmd)
	cmd.Flags().String("partner-id", "", "parent partner ID (required)")
	return cmd
}

func runInvoiceDepartmentsList(deps cmdDeps, opts invoiceDepartmentsListOptions) error {
	if strings.TrimSpace(opts.PartnerID) == "" {
		return fmt.Errorf("--partner-id is required")
	}
	if err := validateInvoicePagination(opts.Page, opts.PerPage); err != nil {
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
	params := api.DepartmentListParams{Page: opts.Page, PerPage: opts.PerPage}
	data, err := client.GetPartnerDepartments(context.Background(), opts.PartnerID, params)
	if err != nil {
		return err
	}
	return outputResultTo(deps.stdout, data, opts.Format, opts.Fields, departmentsTableRenderer)
}

func newInvoiceDepartmentsGetCmd(deps cmdDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "get <department_id>",
		Short:         "Get a single department under a partner (--partner-id required)",
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseInvoiceDepartmentsGetOptions(cmd, args)
			if err != nil {
				return err
			}
			if err := runInvoiceDepartmentsGet(deps, opts); err != nil {
				exitInvoiceAPIError(err)
			}
			return nil
		},
	}
	cmd.Flags().String("partner-id", "", "parent partner ID (required)")
	return cmd
}

func runInvoiceDepartmentsGet(deps cmdDeps, opts invoiceDepartmentsGetOptions) error {
	if strings.TrimSpace(opts.PartnerID) == "" {
		return fmt.Errorf("--partner-id is required")
	}
	if strings.TrimSpace(opts.DepartmentID) == "" {
		return fmt.Errorf("department id is required")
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
	data, err := client.GetPartnerDepartment(context.Background(), opts.PartnerID, opts.DepartmentID)
	if err != nil {
		return err
	}
	return outputResultTo(deps.stdout, data, opts.Format, opts.Fields, nil)
}

func departmentsTableRenderer(w io.Writer, data []byte) error {
	return renderInvoiceTable(w, data,
		[]string{"ID", "PERSON_NAME", "EMAIL", "TEL"},
		[]string{"id", "person_name", "email", "tel"},
	)
}
