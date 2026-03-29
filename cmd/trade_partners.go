package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/beatinaniwa/mf-cli/internal/config"
	"github.com/beatinaniwa/mf-cli/internal/model"
	"github.com/beatinaniwa/mf-cli/internal/output"
	"github.com/spf13/cobra"
)

var tradePartnersCmd = &cobra.Command{
	Use:   "trade-partners",
	Short: "Trade partner commands",
}

var tradePartnersListAvailable bool

var tradePartnersListCmd = &cobra.Command{
	Use:   "list",
	Short: "List trade partners",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		var avail *bool
		if cmd.Flags().Changed("available") {
			avail = boolPtr(tradePartnersListAvailable)
		}

		data, err := client.GetTradePartners(ctx, avail)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, func(data []byte) {
			var resp model.TradePartnersResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				output.PrintError(os.Stderr, fmt.Sprintf("failed to parse response: %s", err), 0, "", nil, "")
				os.Exit(1)
			}
			headers := []string{"NAME", "CODE", "AVAILABLE", "INVOICE_REG_NUM", "CORPORATE_NUM"}
			var rows [][]string
			for _, tp := range resp.TradePartners {
				rows = append(rows, []string{
					tp.Name,
					tp.Code,
					fmt.Sprintf("%t", tp.Available),
					tp.InvoiceRegistrationNumber,
					tp.CorporateNumber,
				})
			}
			output.PrintTable(os.Stdout, headers, rows)
		})
	},
}

var (
	tradePartnersCreateJSON   string
	tradePartnersCreateDryRun bool
)

var tradePartnersCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create trade partners",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		var req model.PostTradePartnersRequest
		if err := readAndUnmarshalJSON(tradePartnersCreateJSON, &req); err != nil {
			exitError(err, 1)
		}

		if tradePartnersCreateDryRun {
			handleDryRun(client, http.MethodPost, "/api/v3/trade_partners", &req)
			return
		}

		data, err := client.CreateTradePartners(ctx, &req)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, nil)
	},
}

func init() {
	tradePartnersListCmd.Flags().BoolVar(&tradePartnersListAvailable, "available", false, "filter by available status")

	tradePartnersCreateCmd.Flags().StringVar(&tradePartnersCreateJSON, "json", "", "JSON body (use \"-\" for stdin)")
	tradePartnersCreateCmd.MarkFlagRequired("json")
	tradePartnersCreateCmd.Flags().BoolVar(&tradePartnersCreateDryRun, "dry-run", false, "show request without executing")

	tradePartnersCmd.AddCommand(tradePartnersListCmd)
	tradePartnersCmd.AddCommand(tradePartnersCreateCmd)
	rootCmd.AddCommand(tradePartnersCmd)
}
