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

var departmentsCmd = &cobra.Command{
	Use:   "departments",
	Short: "List departments",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		data, err := client.GetDepartments(ctx)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, func(data []byte) {
			var resp model.DepartmentResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				output.PrintError(os.Stderr, fmt.Sprintf("failed to parse response: %s", err), 0, "", nil, "")
				os.Exit(1)
			}
			headers := []string{"ID", "NAME", "PARENT_ID"}
			var rows [][]string
			for _, d := range resp.Departments {
				parentID := ""
				if d.ParentID != nil {
					parentID = *d.ParentID
				}
				rows = append(rows, []string{d.ID, d.Name, parentID})
			}
			output.PrintTable(os.Stdout, headers, rows)
		})
	},
}

func init() {
	rootCmd.AddCommand(departmentsCmd)
}
