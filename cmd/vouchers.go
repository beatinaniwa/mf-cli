package cmd

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/beatinaniwa/mf-cli/internal/config"
	"github.com/beatinaniwa/mf-cli/internal/model"
	"github.com/beatinaniwa/mf-cli/internal/validate"
	"github.com/spf13/cobra"
)

const (
	maxFileSize  = 10 * 1024 * 1024  // 10 MB per file
	maxTotalSize = 50 * 1024 * 1024  // 50 MB total
)

var vouchersCmd = &cobra.Command{
	Use:   "vouchers",
	Short: "Voucher file commands",
}

// vouchers create flags
var (
	vouchersCreateFiles     []string
	vouchersCreateJournalID string
	vouchersCreateDryRun    bool
	vouchersCreateJSON      string
)

var vouchersCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Upload voucher files",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		var req model.PostVouchersRequest

		if vouchersCreateJSON != "" {
			// Use raw JSON as the request body.
			jsonData, err := readJSONInput(vouchersCreateJSON)
			if err != nil {
				exitError(fmt.Errorf("reading JSON input: %w", err), 1)
			}
			if err := json.Unmarshal(jsonData, &req); err != nil {
				exitError(fmt.Errorf("invalid JSON: %w", err), 1)
			}
		} else if len(vouchersCreateFiles) > 0 {
			// Build request from files.
			if vouchersCreateJournalID != "" {
				req.JournalID = &vouchersCreateJournalID
			}

			var totalSize int64
			for _, filePath := range vouchersCreateFiles {
				if err := validate.ValidateFilePath(filePath); err != nil {
					exitError(err, 1)
				}

				info, err := os.Stat(filePath)
				if err != nil {
					exitError(fmt.Errorf("accessing file %q: %w", filePath, err), 1)
				}
				if info.Size() > maxFileSize {
					exitError(fmt.Errorf("file %q exceeds maximum size of 10MB (%d bytes)", filePath, info.Size()), 1)
				}
				totalSize += info.Size()
				if totalSize > maxTotalSize {
					exitError(fmt.Errorf("total file size exceeds maximum of 50MB"), 1)
				}

				data, err := os.ReadFile(filePath)
				if err != nil {
					exitError(fmt.Errorf("reading file %q: %w", filePath, err), 1)
				}

				req.VoucherFiles = append(req.VoucherFiles, model.VoucherFile{
					FileName: filepath.Base(filePath),
					FileData: base64.StdEncoding.EncodeToString(data),
				})
			}
		} else {
			exitError(fmt.Errorf("either --file or --json is required"), 1)
		}

		if vouchersCreateDryRun {
			handleDryRun(client, http.MethodPost, "/api/v3/vouchers", &req)
			return
		}

		data, err := client.CreateVouchers(ctx, &req)
		if err != nil {
			exitError(err, 2)
		}

		outputResult(data, nil)
	},
}

// vouchers delete flags
var (
	vouchersDeleteJournalID     string
	vouchersDeleteVoucherFileID string
	vouchersDeleteDryRun        bool
)

var vouchersDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a voucher file",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		client := api.NewClient(cfg, debug)
		ctx := context.Background()

		req := &model.DeleteVouchersRequest{
			JournalID:     vouchersDeleteJournalID,
			VoucherFileID: vouchersDeleteVoucherFileID,
		}

		if vouchersDeleteDryRun {
			handleDryRun(client, http.MethodDelete, "/api/v3/vouchers", req)
			return
		}

		if err := client.DeleteVouchers(ctx, req); err != nil {
			exitError(err, 2)
		}

		fmt.Fprintln(os.Stdout, `{"ok": true}`)
	},
}

func init() {
	vouchersCreateCmd.Flags().StringArrayVar(&vouchersCreateFiles, "file", nil, "file path to upload (can be repeated)")
	vouchersCreateCmd.Flags().StringVar(&vouchersCreateJournalID, "journal-id", "", "journal ID to attach vouchers to")
	vouchersCreateCmd.Flags().BoolVar(&vouchersCreateDryRun, "dry-run", false, "show request without executing")
	vouchersCreateCmd.Flags().StringVar(&vouchersCreateJSON, "json", "", "JSON body (use \"-\" for stdin)")

	vouchersDeleteCmd.Flags().StringVar(&vouchersDeleteJournalID, "journal-id", "", "journal ID")
	vouchersDeleteCmd.MarkFlagRequired("journal-id")
	vouchersDeleteCmd.Flags().StringVar(&vouchersDeleteVoucherFileID, "voucher-file-id", "", "voucher file ID")
	vouchersDeleteCmd.MarkFlagRequired("voucher-file-id")
	vouchersDeleteCmd.Flags().BoolVar(&vouchersDeleteDryRun, "dry-run", false, "show request without executing")

	vouchersCmd.AddCommand(vouchersCreateCmd)
	vouchersCmd.AddCommand(vouchersDeleteCmd)
	rootCmd.AddCommand(vouchersCmd)
}
