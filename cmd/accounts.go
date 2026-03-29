package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/beatinaniwa/mf-cli/internal/config"
	"github.com/beatinaniwa/mf-cli/internal/model"
	"github.com/beatinaniwa/mf-cli/internal/output"
	"github.com/spf13/cobra"
)

var accountsAvailable bool

var accountsCmd = &cobra.Command{
	Use:   "accounts",
	Short: "List accounts",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		var avail *bool
		if cmd.Flags().Changed("available") {
			avail = boolPtr(accountsAvailable)
		}

		data, err := client.GetAccounts(ctx, avail)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, func(data []byte) {
			var resp model.AccountResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				output.PrintError(os.Stderr, fmt.Sprintf("failed to parse response: %s", err), 0, "", nil, "")
				os.Exit(1)
			}
			headers := []string{"ID", "NAME", "CATEGORY", "FS_TYPE", "AVAILABLE"}
			var rows [][]string
			for _, a := range resp.Accounts {
				rows = append(rows, []string{
					a.ID,
					a.Name,
					a.Category,
					a.FinancialStatementType,
					fmt.Sprintf("%t", a.Available),
				})
			}
			output.PrintTable(os.Stdout, headers, rows)
		})
	},
}

func init() {
	accountsCmd.Flags().BoolVar(&accountsAvailable, "available", false, "filter by available status")
	rootCmd.AddCommand(accountsCmd)
}
