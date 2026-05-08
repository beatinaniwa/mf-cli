package cmd

import "github.com/spf13/cobra"

// invoicesListOptions captures all flags for `mf invoices list`. Page
// and PerPage are pointers so we can distinguish "not provided" (use
// API default) from an explicitly invalid value like 0.
type invoicesListOptions struct {
	invoiceCommonOptions

	Page    *int
	PerPage *int

	RangeKey string
	From     string
	To       string

	Q              string
	PartnerID      string
	DocumentNumber string
	Status         string
	PartnerName    string
	Tags           string
}

// invoicesGetOptions captures flags for `mf invoices get <id>`.
type invoicesGetOptions struct {
	invoiceCommonOptions

	ID string
}

// invoicesCreateOptions captures flags for `mf invoices create`.
type invoicesCreateOptions struct {
	invoiceCommonOptions

	JSONInput string
	DryRun    bool
}

// invoicesUpdateOptions captures flags for `mf invoices update`.
type invoicesUpdateOptions struct {
	invoiceCommonOptions

	ID        string
	JSONInput string
	DryRun    bool
}

// invoicesDeleteOptions captures flags for `mf invoices delete`.
type invoicesDeleteOptions struct {
	invoiceCommonOptions

	ID     string
	DryRun bool
}

// parseInvoicesListOptions extracts the list flags from a cobra
// command. cmd.Flags().Changed is consulted so unset numeric flags
// remain nil rather than zero.
func parseInvoicesListOptions(cmd *cobra.Command, _ []string) (invoicesListOptions, error) {
	o := invoicesListOptions{
		invoiceCommonOptions: parseInvoiceCommonOptions(cmd),
	}
	o.Page, o.PerPage = parseInvoicePaginationFlags(cmd)
	o.RangeKey, _ = cmd.Flags().GetString("range-key")
	o.From, _ = cmd.Flags().GetString("from")
	o.To, _ = cmd.Flags().GetString("to")
	o.Q, _ = cmd.Flags().GetString("q")
	o.PartnerID, _ = cmd.Flags().GetString("partner-id")
	o.DocumentNumber, _ = cmd.Flags().GetString("document-number")
	o.Status, _ = cmd.Flags().GetString("status")
	o.PartnerName, _ = cmd.Flags().GetString("partner-name")
	o.Tags, _ = cmd.Flags().GetString("tags")
	return o, nil
}

func parseInvoicesGetOptions(cmd *cobra.Command, args []string) (invoicesGetOptions, error) {
	o := invoicesGetOptions{
		invoiceCommonOptions: parseInvoiceCommonOptions(cmd),
	}
	if len(args) > 0 {
		o.ID = args[0]
	}
	return o, nil
}

func parseInvoicesCreateOptions(cmd *cobra.Command, _ []string) (invoicesCreateOptions, error) {
	o := invoicesCreateOptions{
		invoiceCommonOptions: parseInvoiceCommonOptions(cmd),
	}
	o.JSONInput, _ = cmd.Flags().GetString("json")
	o.DryRun, _ = cmd.Flags().GetBool("dry-run")
	return o, nil
}

func parseInvoicesUpdateOptions(cmd *cobra.Command, args []string) (invoicesUpdateOptions, error) {
	o := invoicesUpdateOptions{
		invoiceCommonOptions: parseInvoiceCommonOptions(cmd),
	}
	if len(args) > 0 {
		o.ID = args[0]
	}
	o.JSONInput, _ = cmd.Flags().GetString("json")
	o.DryRun, _ = cmd.Flags().GetBool("dry-run")
	return o, nil
}

func parseInvoicesDeleteOptions(cmd *cobra.Command, args []string) (invoicesDeleteOptions, error) {
	o := invoicesDeleteOptions{
		invoiceCommonOptions: parseInvoiceCommonOptions(cmd),
	}
	if len(args) > 0 {
		o.ID = args[0]
	}
	o.DryRun, _ = cmd.Flags().GetBool("dry-run")
	return o, nil
}

// invoicePartnersListOptions captures flags for `mf invoice-partners list`.
type invoicePartnersListOptions struct {
	invoiceCommonOptions

	Page    *int
	PerPage *int

	Name       string
	Code       string
	NameKana   string
	PartnerPic string
	OfficePic  string
}

type invoicePartnersGetOptions struct {
	invoiceCommonOptions

	ID string
}

func parseInvoicePartnersListOptions(cmd *cobra.Command, _ []string) (invoicePartnersListOptions, error) {
	o := invoicePartnersListOptions{
		invoiceCommonOptions: parseInvoiceCommonOptions(cmd),
	}
	o.Page, o.PerPage = parseInvoicePaginationFlags(cmd)
	o.Name, _ = cmd.Flags().GetString("name")
	o.Code, _ = cmd.Flags().GetString("code")
	o.NameKana, _ = cmd.Flags().GetString("name-kana")
	o.PartnerPic, _ = cmd.Flags().GetString("partner-pic")
	o.OfficePic, _ = cmd.Flags().GetString("office-pic")
	return o, nil
}

func parseInvoicePartnersGetOptions(cmd *cobra.Command, args []string) (invoicePartnersGetOptions, error) {
	o := invoicePartnersGetOptions{
		invoiceCommonOptions: parseInvoiceCommonOptions(cmd),
	}
	if len(args) > 0 {
		o.ID = args[0]
	}
	return o, nil
}

// invoiceDepartmentsListOptions captures flags for
// `mf invoice-departments list`. PartnerID is required.
type invoiceDepartmentsListOptions struct {
	invoiceCommonOptions

	PartnerID string
	Page      *int
	PerPage   *int
}

type invoiceDepartmentsGetOptions struct {
	invoiceCommonOptions

	PartnerID    string
	DepartmentID string
}

func parseInvoiceDepartmentsListOptions(cmd *cobra.Command, _ []string) (invoiceDepartmentsListOptions, error) {
	o := invoiceDepartmentsListOptions{
		invoiceCommonOptions: parseInvoiceCommonOptions(cmd),
	}
	o.Page, o.PerPage = parseInvoicePaginationFlags(cmd)
	o.PartnerID, _ = cmd.Flags().GetString("partner-id")
	return o, nil
}

func parseInvoiceDepartmentsGetOptions(cmd *cobra.Command, args []string) (invoiceDepartmentsGetOptions, error) {
	o := invoiceDepartmentsGetOptions{
		invoiceCommonOptions: parseInvoiceCommonOptions(cmd),
	}
	o.PartnerID, _ = cmd.Flags().GetString("partner-id")
	if len(args) > 0 {
		o.DepartmentID = args[0]
	}
	return o, nil
}

// invoiceItemsListOptions captures flags for `mf invoice-items list`.
type invoiceItemsListOptions struct {
	invoiceCommonOptions

	Page    *int
	PerPage *int

	Name string
	Code string
}

type invoiceItemsGetOptions struct {
	invoiceCommonOptions

	ID string
}

func parseInvoiceItemsListOptions(cmd *cobra.Command, _ []string) (invoiceItemsListOptions, error) {
	o := invoiceItemsListOptions{
		invoiceCommonOptions: parseInvoiceCommonOptions(cmd),
	}
	o.Page, o.PerPage = parseInvoicePaginationFlags(cmd)
	o.Name, _ = cmd.Flags().GetString("name")
	o.Code, _ = cmd.Flags().GetString("code")
	return o, nil
}

func parseInvoiceItemsGetOptions(cmd *cobra.Command, args []string) (invoiceItemsGetOptions, error) {
	o := invoiceItemsGetOptions{
		invoiceCommonOptions: parseInvoiceCommonOptions(cmd),
	}
	if len(args) > 0 {
		o.ID = args[0]
	}
	return o, nil
}
