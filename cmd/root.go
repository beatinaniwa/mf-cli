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
	Use:           "mf",
	Short:         "CLI for MoneyForward Accounting API",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&format, "format", "json", "output format (json|table)")
	rootCmd.PersistentFlags().StringVar(&fields, "fields", "", "comma-separated list of fields to display")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "enable debug output")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
