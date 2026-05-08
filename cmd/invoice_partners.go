package cmd

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/spf13/cobra"
)

func newInvoicePartnersCmd(deps cmdDeps) *cobra.Command {
	root := &cobra.Command{
		Use:           "invoice-partners",
		Short:         "List or fetch MoneyForward Invoice API partners",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newInvoicePartnersListCmd(deps))
	root.AddCommand(newInvoicePartnersGetCmd(deps))
	return root
}

func newInvoicePartnersListCmd(deps cmdDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "list",
		Short:         "List invoice partners",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseInvoicePartnersListOptions(cmd, args)
			if err != nil {
				return err
			}
			if err := runInvoicePartnersList(deps, opts); err != nil {
				exitInvoiceAPIError(err)
			}
			return nil
		},
	}
	addInvoicePaginationFlags(cmd)
	cmd.Flags().String("name", "", "partner name filter (CSV-supported)")
	cmd.Flags().String("code", "", "partner code filter (CSV-supported)")
	cmd.Flags().String("name-kana", "", "partner katakana name filter")
	cmd.Flags().String("partner-pic", "", "partner person-in-charge filter")
	cmd.Flags().String("office-pic", "", "office person-in-charge filter")
	return cmd
}

func runInvoicePartnersList(deps cmdDeps, opts invoicePartnersListOptions) error {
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
	params := api.PartnerListParams{
		Page: opts.Page, PerPage: opts.PerPage,
		Name: opts.Name, Code: opts.Code, NameKana: opts.NameKana,
		PartnerPic: opts.PartnerPic, OfficePic: opts.OfficePic,
	}
	data, err := client.GetPartners(context.Background(), params)
	if err != nil {
		return err
	}
	return outputResultTo(deps.stdout, data, opts.Format, opts.Fields, partnersTableRenderer)
}

func newInvoicePartnersGetCmd(deps cmdDeps) *cobra.Command {
	return &cobra.Command{
		Use:           "get <id>",
		Short:         "Get a single invoice partner by ID",
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseInvoicePartnersGetOptions(cmd, args)
			if err != nil {
				return err
			}
			if err := runInvoicePartnersGet(deps, opts); err != nil {
				exitInvoiceAPIError(err)
			}
			return nil
		},
	}
}

func runInvoicePartnersGet(deps cmdDeps, opts invoicePartnersGetOptions) error {
	if strings.TrimSpace(opts.ID) == "" {
		return fmt.Errorf("partner id is required")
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
	data, err := client.GetPartner(context.Background(), opts.ID)
	if err != nil {
		return err
	}
	return outputResultTo(deps.stdout, data, opts.Format, opts.Fields, nil)
}

func partnersTableRenderer(w io.Writer, data []byte) error {
	return renderInvoiceTable(w, data,
		[]string{"ID", "CODE", "NAME", "NAME_KANA"},
		[]string{"id", "code", "name", "name_kana"},
	)
}
