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

var officeCmd = &cobra.Command{
	Use:   "office",
	Short: "Get office information",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		data, err := client.GetOffice(ctx)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, func(data []byte) {
			var office model.Office
			if err := json.Unmarshal(data, &office); err != nil {
				output.PrintError(os.Stderr, fmt.Sprintf("failed to parse response: %s", err), 0, "", nil, "")
				os.Exit(1)
			}

			// Office info.
			headers := []string{"NAME", "CODE", "TYPE"}
			rows := [][]string{{office.Name, office.Code, office.Type}}
			output.PrintTable(os.Stdout, headers, rows)

			// Accounting periods.
			if len(office.AccountingPeriods) > 0 {
				fmt.Fprintln(os.Stdout)
				pHeaders := []string{"FISCAL_YEAR", "START_DATE", "END_DATE"}
				var pRows [][]string
				for _, p := range office.AccountingPeriods {
					pRows = append(pRows, []string{
						fmt.Sprintf("%d", p.FiscalYear),
						p.StartDate,
						p.EndDate,
					})
				}
				output.PrintTable(os.Stdout, pHeaders, pRows)
			}
		})
	},
}

func init() {
	rootCmd.AddCommand(officeCmd)
}
