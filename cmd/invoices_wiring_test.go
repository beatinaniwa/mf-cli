package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

// newTestRoot mirrors the persistent-flag setup of the production
// rootCmd so command constructors can be inspected without touching
// global state.
func newTestRoot() *cobra.Command {
	root := &cobra.Command{Use: "mf"}
	root.PersistentFlags().StringVar(new(string), "format", "json", "")
	root.PersistentFlags().StringVar(new(string), "fields", "", "")
	root.PersistentFlags().BoolVar(new(bool), "debug", false, "")
	return root
}

func TestAddInvoiceCommands_RegistersAll(t *testing.T) {
	root := newTestRoot()
	addInvoiceCommands(root, productionDeps())

	want := map[string]bool{
		"invoices":            false,
		"invoice-partners":    false,
		"invoice-departments": false,
		"invoice-items":       false,
	}
	for _, c := range root.Commands() {
		if _, ok := want[c.Name()]; ok {
			want[c.Name()] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("expected command %q to be registered", name)
		}
	}
}

func TestNewInvoicesCmd_HasCRUDSubcommands(t *testing.T) {
	cmd := newInvoicesCmd(productionDeps())
	want := map[string]bool{"list": false, "get": false, "create": false, "update": false, "delete": false}
	for _, c := range cmd.Commands() {
		if _, ok := want[c.Name()]; ok {
			want[c.Name()] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("invoices missing subcommand %q", name)
		}
	}
}

func TestNewInvoicesListCmd_FlagsExist(t *testing.T) {
	cmd := newInvoicesListCmd(productionDeps())
	for _, name := range []string{"page", "per-page", "range-key", "from", "to", "q", "partner-id", "document-number", "status", "partner-name", "tags"} {
		if cmd.Flags().Lookup(name) == nil {
			t.Errorf("flag %q not defined", name)
		}
	}
}

func TestParseInvoicesListOptions_PageSetWiring(t *testing.T) {
	root := newTestRoot()
	addInvoiceCommands(root, productionDeps())
	listCmd, _, err := root.Find([]string{"invoices", "list"})
	if err != nil {
		t.Fatal(err)
	}
	if err := listCmd.Flags().Set("page", "0"); err != nil {
		t.Fatal(err)
	}
	if err := listCmd.Flags().Set("per-page", "100"); err != nil {
		t.Fatal(err)
	}
	opts, err := parseInvoicesListOptions(listCmd, nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Page == nil || *opts.Page != 0 {
		t.Errorf("Page = %v, want pointer to 0", opts.Page)
	}
	if opts.PerPage == nil || *opts.PerPage != 100 {
		t.Errorf("PerPage = %v, want pointer to 100", opts.PerPage)
	}
}

func TestParseInvoicesListOptions_UnsetPageRemainsNil(t *testing.T) {
	root := newTestRoot()
	addInvoiceCommands(root, productionDeps())
	listCmd, _, err := root.Find([]string{"invoices", "list"})
	if err != nil {
		t.Fatal(err)
	}
	opts, err := parseInvoicesListOptions(listCmd, nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Page != nil {
		t.Errorf("Page should be nil when not set, got %v", *opts.Page)
	}
	if opts.PerPage != nil {
		t.Errorf("PerPage should be nil when not set, got %v", *opts.PerPage)
	}
}
