package cmd

import (
	"context"
	"net/http"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/beatinaniwa/mf-cli/internal/config"
	"github.com/beatinaniwa/mf-cli/internal/model"
	"github.com/spf13/cobra"
)

var transactionsCmd = &cobra.Command{
	Use:   "transactions",
	Short: "Transaction commands",
}

var (
	transactionsCreateJSON   string
	transactionsCreateDryRun bool
)

var transactionsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create transactions",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		var req model.PostTransactionsRequest
		if err := readAndUnmarshalJSON(transactionsCreateJSON, &req); err != nil {
			exitError(err, 1)
		}

		if transactionsCreateDryRun {
			handleDryRun(client, http.MethodPost, "/api/v3/transactions", &req)
			return
		}

		data, err := client.CreateTransactions(ctx, &req)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, nil)
	},
}

func init() {
	transactionsCreateCmd.Flags().StringVar(&transactionsCreateJSON, "json", "", "JSON body (use \"-\" for stdin)")
	transactionsCreateCmd.MarkFlagRequired("json")
	transactionsCreateCmd.Flags().BoolVar(&transactionsCreateDryRun, "dry-run", false, "show request without executing")

	transactionsCmd.AddCommand(transactionsCreateCmd)
	rootCmd.AddCommand(transactionsCmd)
}
