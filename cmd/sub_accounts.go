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

var subAccountsAccountID string

var subAccountsCmd = &cobra.Command{
	Use:   "sub-accounts",
	Short: "List sub-accounts",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		data, err := client.GetSubAccounts(ctx, subAccountsAccountID)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, func(data []byte) {
			var resp model.SubAccountResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				output.PrintError(os.Stderr, fmt.Sprintf("failed to parse response: %s", err), 0, "", nil, "")
				os.Exit(1)
			}
			headers := []string{"ID", "ACCOUNT_ID", "NAME", "TAX_ID"}
			var rows [][]string
			for _, sa := range resp.SubAccounts {
				rows = append(rows, []string{
					sa.ID,
					sa.AccountID,
					sa.Name,
					sa.TaxID,
				})
			}
			output.PrintTable(os.Stdout, headers, rows)
		})
	},
}

func init() {
	subAccountsCmd.Flags().StringVar(&subAccountsAccountID, "account-id", "", "filter by account ID")
	rootCmd.AddCommand(subAccountsCmd)
}
