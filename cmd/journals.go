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
	"github.com/beatinaniwa/mf-cli/internal/validate"
	"github.com/spf13/cobra"
)

var journalsCmd = &cobra.Command{
	Use:   "journals",
	Short: "Journal entry commands",
}

// journals list flags
var (
	journalsListStartDate string
	journalsListEndDate   string
	journalsListAccountID string
	journalsListRealized  bool
	journalsListPage      int
	journalsListPerPage   int
)

var journalsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List journal entries",
	Run: func(cmd *cobra.Command, args []string) {
		// Validate: at least start_date or end_date is required.
		if journalsListStartDate == "" && journalsListEndDate == "" {
			exitError(fmt.Errorf("at least --start-date or --end-date is required"), 1)
		}

		if journalsListStartDate != "" {
			if err := validate.ValidateDate(journalsListStartDate); err != nil {
				exitError(err, 1)
			}
		}
		if journalsListEndDate != "" {
			if err := validate.ValidateDate(journalsListEndDate); err != nil {
				exitError(err, 1)
			}
		}
		if journalsListStartDate != "" && journalsListEndDate != "" {
			if err := validate.ValidateDateRange(journalsListStartDate, journalsListEndDate); err != nil {
				exitError(err, 1)
			}
		}

		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		params := api.JournalListParams{
			StartDate: journalsListStartDate,
			EndDate:   journalsListEndDate,
			AccountID: journalsListAccountID,
		}
		if cmd.Flags().Changed("is-realized") {
			params.IsRealized = boolPtr(journalsListRealized)
		}
		if cmd.Flags().Changed("page") {
			params.Page = intPtr(journalsListPage)
		}
		if cmd.Flags().Changed("per-page") {
			params.PerPage = intPtr(journalsListPerPage)
		}

		data, err := client.GetJournals(ctx, params)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, func(data []byte) {
			var resp model.GetJournalsResponse
			if err := json.Unmarshal(data, &resp); err != nil {
				output.PrintError(os.Stderr, fmt.Sprintf("failed to parse response: %s", err), 0, "", nil, "")
				os.Exit(1)
			}
			headers := []string{"ID", "NUMBER", "DATE", "TYPE", "REALIZED", "MEMO"}
			var rows [][]string
			for _, j := range resp.Journals {
				memo := ""
				if j.Memo != nil {
					memo = *j.Memo
				}
				rows = append(rows, []string{
					j.ID,
					fmt.Sprintf("%d", j.Number),
					j.TransactionDate,
					j.JournalType,
					fmt.Sprintf("%t", j.IsRealized),
					memo,
				})
			}
			output.PrintTable(os.Stdout, headers, rows)
		})
	},
}

var journalsGetCmd = &cobra.Command{
	Use:   "get ID",
	Short: "Get a journal entry by ID",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		data, err := client.GetJournal(ctx, args[0])
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, nil)
	},
}

// journals create flags
var (
	journalsCreateJSON   string
	journalsCreateDryRun bool
)

var journalsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a journal entry",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		var req model.CRUDJournalRequest
		if err := readAndUnmarshalJSON(journalsCreateJSON, &req); err != nil {
			exitError(err, 1)
		}

		if journalsCreateDryRun {
			handleDryRun(client, http.MethodPost, "/api/v3/journals", &req)
			return
		}

		data, err := client.CreateJournal(ctx, &req)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, nil)
	},
}

// journals update flags
var (
	journalsUpdateJSON   string
	journalsUpdateDryRun bool
)

var journalsUpdateCmd = &cobra.Command{
	Use:   "update ID",
	Short: "Update a journal entry",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		var req model.CRUDJournalRequest
		if err := readAndUnmarshalJSON(journalsUpdateJSON, &req); err != nil {
			exitError(err, 1)
		}

		if journalsUpdateDryRun {
			handleDryRun(client, http.MethodPut, "/api/v3/journals/"+args[0], &req)
			return
		}

		data, err := client.UpdateJournal(ctx, args[0], &req)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, nil)
	},
}

// journals delete flags
var journalsDeleteDryRun bool

var journalsDeleteCmd = &cobra.Command{
	Use:   "delete ID",
	Short: "Delete a journal entry",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		if journalsDeleteDryRun {
			handleDryRun(client, http.MethodDelete, "/api/v3/journals/"+args[0], nil)
			return
		}

		if err := client.DeleteJournal(ctx, args[0]); err != nil {
			exitError(err, 2)
		}

		fmt.Fprintln(os.Stdout, `{"ok": true}`)
	},
}

func init() {
	journalsListCmd.Flags().StringVar(&journalsListStartDate, "start-date", "", "start date (YYYY-MM-DD)")
	journalsListCmd.Flags().StringVar(&journalsListEndDate, "end-date", "", "end date (YYYY-MM-DD)")
	journalsListCmd.Flags().StringVar(&journalsListAccountID, "account-id", "", "filter by account ID")
	journalsListCmd.Flags().BoolVar(&journalsListRealized, "is-realized", false, "filter by realized status")
	journalsListCmd.Flags().IntVar(&journalsListPage, "page", 1, "page number")
	journalsListCmd.Flags().IntVar(&journalsListPerPage, "per-page", 25, "items per page")

	journalsCreateCmd.Flags().StringVar(&journalsCreateJSON, "json", "", "JSON body (use \"-\" for stdin)")
	journalsCreateCmd.MarkFlagRequired("json")
	journalsCreateCmd.Flags().BoolVar(&journalsCreateDryRun, "dry-run", false, "show request without executing")

	journalsUpdateCmd.Flags().StringVar(&journalsUpdateJSON, "json", "", "JSON body (use \"-\" for stdin)")
	journalsUpdateCmd.MarkFlagRequired("json")
	journalsUpdateCmd.Flags().BoolVar(&journalsUpdateDryRun, "dry-run", false, "show request without executing")

	journalsDeleteCmd.Flags().BoolVar(&journalsDeleteDryRun, "dry-run", false, "show request without executing")

	journalsCmd.AddCommand(journalsListCmd)
	journalsCmd.AddCommand(journalsGetCmd)
	journalsCmd.AddCommand(journalsCreateCmd)
	journalsCmd.AddCommand(journalsUpdateCmd)
	journalsCmd.AddCommand(journalsDeleteCmd)
	rootCmd.AddCommand(journalsCmd)
}
