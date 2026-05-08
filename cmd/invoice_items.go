package cmd

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/spf13/cobra"
)

func newInvoiceItemsCmd(deps cmdDeps) *cobra.Command {
	root := &cobra.Command{
		Use:           "invoice-items",
		Short:         "List or fetch MoneyForward Invoice API items",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newInvoiceItemsListCmd(deps))
	root.AddCommand(newInvoiceItemsGetCmd(deps))
	return root
}

func newInvoiceItemsListCmd(deps cmdDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "list",
		Short:         "List invoice items",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseInvoiceItemsListOptions(cmd, args)
			if err != nil {
				return err
			}
			if err := runInvoiceItemsList(deps, opts); err != nil {
				exitInvoiceAPIError(err)
			}
			return nil
		},
	}
	addInvoicePaginationFlags(cmd)
	cmd.Flags().String("name", "", "item name filter (CSV-supported)")
	cmd.Flags().String("code", "", "item code filter (CSV-supported)")
	return cmd
}

func runInvoiceItemsList(deps cmdDeps, opts invoiceItemsListOptions) error {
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
	params := api.ItemListParams{Page: opts.Page, PerPage: opts.PerPage, Name: opts.Name, Code: opts.Code}
	data, err := client.GetItems(context.Background(), params)
	if err != nil {
		return err
	}
	return outputResultTo(deps.stdout, data, opts.Format, opts.Fields, itemsTableRenderer)
}

func newInvoiceItemsGetCmd(deps cmdDeps) *cobra.Command {
	return &cobra.Command{
		Use:           "get <id>",
		Short:         "Get a single invoice item by ID",
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseInvoiceItemsGetOptions(cmd, args)
			if err != nil {
				return err
			}
			if err := runInvoiceItemsGet(deps, opts); err != nil {
				exitInvoiceAPIError(err)
			}
			return nil
		},
	}
}

func runInvoiceItemsGet(deps cmdDeps, opts invoiceItemsGetOptions) error {
	if strings.TrimSpace(opts.ID) == "" {
		return fmt.Errorf("item id is required")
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
	data, err := client.GetItem(context.Background(), opts.ID)
	if err != nil {
		return err
	}
	return outputResultTo(deps.stdout, data, opts.Format, opts.Fields, nil)
}

func itemsTableRenderer(w io.Writer, data []byte) error {
	return renderInvoiceTable(w, data,
		[]string{"ID", "CODE", "NAME", "PRICE", "EXCISE"},
		[]string{"id", "code", "name", "price", "excise"},
	)
}
