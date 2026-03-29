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

var connectedAccountsCmd = &cobra.Command{
	Use:   "connected-accounts",
	Short: "List connected accounts",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		data, err := client.GetConnectedAccounts(ctx)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, func(data []byte) {
			var resp model.ConnectedAccountsResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				output.PrintError(os.Stderr, fmt.Sprintf("failed to parse response: %s", err), 0, "", nil, "")
				os.Exit(1)
			}
			headers := []string{"ID", "NAME"}
			var rows [][]string
			for _, ca := range resp.ConnectedAccounts {
				rows = append(rows, []string{ca.ID, ca.Name})
			}
			output.PrintTable(os.Stdout, headers, rows)
		})
	},
}

func init() {
	rootCmd.AddCommand(connectedAccountsCmd)
}
