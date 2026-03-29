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

var taxesAvailable bool

var taxesCmd = &cobra.Command{
	Use:   "taxes",
	Short: "List tax categories",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		var avail *bool
		if cmd.Flags().Changed("available") {
			avail = boolPtr(taxesAvailable)
		}

		data, err := client.GetTaxes(ctx, avail)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, func(data []byte) {
			var resp model.TaxResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				output.PrintError(os.Stderr, fmt.Sprintf("failed to parse response: %s", err), 0, "", nil, "")
				os.Exit(1)
			}
			headers := []string{"ID", "NAME", "ABBREVIATION", "TAX_RATE", "AVAILABLE"}
			var rows [][]string
			for _, t := range resp.Taxes {
				rate := ""
				if t.TaxRate != nil {
					rate = fmt.Sprintf("%.2f", *t.TaxRate)
				}
				rows = append(rows, []string{
					t.ID,
					t.Name,
					t.Abbreviation,
					rate,
					fmt.Sprintf("%t", t.Available),
				})
			}
			output.PrintTable(os.Stdout, headers, rows)
		})
	},
}

func init() {
	taxesCmd.Flags().BoolVar(&taxesAvailable, "available", false, "filter by available status")
	rootCmd.AddCommand(taxesCmd)
}
