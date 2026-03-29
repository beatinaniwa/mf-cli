package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/beatinaniwa/mf-cli/internal/config"
	"github.com/beatinaniwa/mf-cli/internal/formatter"
	"github.com/beatinaniwa/mf-cli/internal/output"
	"github.com/beatinaniwa/mf-cli/internal/validate"
	"github.com/spf13/cobra"
)

var reportsCmd = &cobra.Command{
	Use:   "reports",
	Short: "Report commands",
}

// Trial balance flags
var (
	tbFiscalYear      int
	tbStartMonth      int
	tbEndMonth        int
	tbStartDate       string
	tbEndDate         string
	tbWithSubAccounts bool
	tbIncludeTax      bool
	tbJournalTypes    string
)

func buildTBParams(cmd *cobra.Command) api.TBParams {
	params := api.TBParams{
		StartDate: tbStartDate,
		EndDate:   tbEndDate,
	}
	if cmd.Flags().Changed("fiscal-year") {
		params.FiscalYear = intPtr(tbFiscalYear)
	}
	if cmd.Flags().Changed("start-month") {
		params.StartMonth = intPtr(tbStartMonth)
	}
	if cmd.Flags().Changed("end-month") {
		params.EndMonth = intPtr(tbEndMonth)
	}
	if cmd.Flags().Changed("with-sub-accounts") {
		params.WithSubAccounts = boolPtr(tbWithSubAccounts)
	}
	if cmd.Flags().Changed("include-tax") {
		params.IncludeTax = boolPtr(tbIncludeTax)
	}
	if tbJournalTypes != "" {
		types := strings.Split(tbJournalTypes, ",")
		for _, t := range types {
			t = strings.TrimSpace(t)
			if err := validate.ValidateJournalType(t); err != nil {
				exitError(err, 1)
			}
		}
		params.JournalTypes = types
	}
	return params
}

func addTBFlags(cmd *cobra.Command) {
	cmd.Flags().IntVar(&tbFiscalYear, "fiscal-year", 0, "fiscal year")
	cmd.Flags().IntVar(&tbStartMonth, "start-month", 0, "start month")
	cmd.Flags().IntVar(&tbEndMonth, "end-month", 0, "end month")
	cmd.Flags().StringVar(&tbStartDate, "start-date", "", "start date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&tbEndDate, "end-date", "", "end date (YYYY-MM-DD)")
	cmd.Flags().BoolVar(&tbWithSubAccounts, "with-sub-accounts", false, "include sub-accounts")
	cmd.Flags().BoolVar(&tbIncludeTax, "include-tax", false, "include tax")
	cmd.Flags().StringVar(&tbJournalTypes, "journal-types", "", "journal types (comma-separated: journal_entry,adjusting_entry)")
}

var tbBSCmd = &cobra.Command{
	Use:   "trial-balance-bs",
	Short: "Get trial balance (balance sheet)",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()
		params := buildTBParams(cmd)

		data, err := client.GetTrialBalanceBS(ctx, params)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, nil)
	},
}

var tbPLCmd = &cobra.Command{
	Use:   "trial-balance-pl",
	Short: "Get trial balance (profit and loss)",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()
		params := buildTBParams(cmd)

		data, err := client.GetTrialBalancePL(ctx, params)
		if err != nil {
			exitError(err, 2)
		}

		var tableRenderer func([]byte)
		if fields == "" {
			tableRenderer = func(data []byte) {
				headers, rows, err := formatter.FormatPL(data)
				if err != nil {
					output.PrintError(os.Stderr, fmt.Sprintf("failed to format PL: %s", err), 0, "", nil, "")
					os.Exit(1)
				}
				output.PrintTable(os.Stdout, headers, rows)
			}
		}
		outputResult(data, tableRenderer)
	},
}

// Transition flags
var (
	trFiscalYear      int
	trStartMonth      int
	trEndMonth        int
	trWithSubAccounts bool
	trIncludeTax      bool
	trType            string
)

func buildTransitionParams(cmd *cobra.Command) api.TransitionParams {
	if err := validate.ValidateTransitionType(trType); err != nil {
		exitError(err, 1)
	}

	params := api.TransitionParams{
		Type: trType,
	}
	if cmd.Flags().Changed("fiscal-year") {
		params.FiscalYear = intPtr(trFiscalYear)
	}
	if cmd.Flags().Changed("start-month") {
		params.StartMonth = intPtr(trStartMonth)
	}
	if cmd.Flags().Changed("end-month") {
		params.EndMonth = intPtr(trEndMonth)
	}
	if cmd.Flags().Changed("with-sub-accounts") {
		params.WithSubAccounts = boolPtr(trWithSubAccounts)
	}
	if cmd.Flags().Changed("include-tax") {
		params.IncludeTax = boolPtr(trIncludeTax)
	}
	return params
}

func addTransitionFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&trType, "type", "monthly", "transition type (monthly)")
	cmd.Flags().IntVar(&trFiscalYear, "fiscal-year", 0, "fiscal year")
	cmd.Flags().IntVar(&trStartMonth, "start-month", 0, "start month")
	cmd.Flags().IntVar(&trEndMonth, "end-month", 0, "end month")
	cmd.Flags().BoolVar(&trWithSubAccounts, "with-sub-accounts", false, "include sub-accounts")
	cmd.Flags().BoolVar(&trIncludeTax, "include-tax", false, "include tax")
}

var transitionBSCmd = &cobra.Command{
	Use:   "transition-bs",
	Short: "Get balance sheet transition report",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()
		params := buildTransitionParams(cmd)

		data, err := client.GetTransitionBS(ctx, params)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, nil)
	},
}

var transitionPLCmd = &cobra.Command{
	Use:   "transition-pl",
	Short: "Get profit and loss transition report",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()
		params := buildTransitionParams(cmd)

		data, err := client.GetTransitionPL(ctx, params)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, nil)
	},
}

func init() {
	addTBFlags(tbBSCmd)
	addTBFlags(tbPLCmd)
	addTransitionFlags(transitionBSCmd)
	addTransitionFlags(transitionPLCmd)

	reportsCmd.AddCommand(tbBSCmd)
	reportsCmd.AddCommand(tbPLCmd)
	reportsCmd.AddCommand(transitionBSCmd)
	reportsCmd.AddCommand(transitionPLCmd)
	rootCmd.AddCommand(reportsCmd)
}
