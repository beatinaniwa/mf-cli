package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	format string
	fields string
	debug  bool
)

var rootCmd = &cobra.Command{
	Use:   "mf",
	Short: "CLI for MoneyForward Cloud Accounting and Invoice APIs",
	Long: `mf is a CLI for the MoneyForward Cloud Accounting and Invoice APIs.

It is designed to be agent-friendly: outputs JSON by default, supports
--dry-run for mutating operations, and exits with structured JSON
errors on stderr.

Use 'mf describe' to introspect operations for either API. Use
'mf invoices', 'mf invoice-partners', 'mf invoice-departments', and
'mf invoice-items' for the Invoice API.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&format, "format", "json", "output format (json|table)")
	rootCmd.PersistentFlags().StringVar(&fields, "fields", "", "comma-separated list of fields to display")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "enable debug output")

	addInvoiceCommands(rootCmd, productionDeps())
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
