package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/beatinaniwa/mf-cli/internal/output"
	"github.com/beatinaniwa/mf-cli/internal/schema"
	"github.com/spf13/cobra"
)

// EmbeddedSpec holds the OpenAPI YAML bytes, set by main before Execute().
var EmbeddedSpec []byte

var describeCmd = &cobra.Command{
	Use:   "describe <resource>",
	Short: "Describe API operations for a resource",
	Long: `Show detailed API information for a resource, including available operations,
parameters, required scopes, and endpoint paths.

Use "mf describe --list" to see all available resources.`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		s, err := schema.New(EmbeddedSpec)
		if err != nil {
			exitError(fmt.Errorf("failed to load API schema: %w", err), 1)
		}

		listFlag, _ := cmd.Flags().GetBool("list")
		if listFlag {
			resources := s.ListResources()
			if format == "json" {
				data, err := json.MarshalIndent(resources, "", "  ")
				if err != nil {
					exitError(err, 1)
				}
				fmt.Fprintln(os.Stdout, string(data))
			} else {
				headers := []string{"RESOURCE"}
				var rows [][]string
				for _, r := range resources {
					rows = append(rows, []string{r})
				}
				output.PrintTable(os.Stdout, headers, rows)
			}
			return
		}

		if len(args) == 0 {
			exitError(fmt.Errorf("resource name is required; use --list to see available resources"), 1)
		}

		info, err := s.Describe(args[0])
		if err != nil {
			exitError(err, 1)
		}

		if format == "table" {
			printDescribeTable(info)
			return
		}

		data, err := json.MarshalIndent(info, "", "  ")
		if err != nil {
			exitError(fmt.Errorf("failed to marshal result: %w", err), 1)
		}
		fmt.Fprintln(os.Stdout, string(data))
	},
}

func printDescribeTable(info *schema.ResourceInfo) {
	fmt.Fprintf(os.Stdout, "Resource: %s\n\n", info.Resource)

	for i, op := range info.Operations {
		if i > 0 {
			fmt.Fprintln(os.Stdout)
		}
		fmt.Fprintf(os.Stdout, "  %s %s\n", op.Method, op.Path)
		if op.Summary != "" {
			fmt.Fprintf(os.Stdout, "  Summary: %s\n", op.Summary)
		}
		if op.RequiredScope != "" {
			fmt.Fprintf(os.Stdout, "  Scope:   %s\n", op.RequiredScope)
		}
		if op.HasRequestBody {
			fmt.Fprintf(os.Stdout, "  Body:    required\n")
		}
		if len(op.Parameters) > 0 {
			fmt.Fprintf(os.Stdout, "  Parameters:\n")
			headers := []string{"NAME", "IN", "REQUIRED", "TYPE"}
			var rows [][]string
			for _, p := range op.Parameters {
				rows = append(rows, []string{
					p.Name,
					p.In,
					fmt.Sprintf("%t", p.Required),
					p.Type,
				})
			}
			// Print as aligned columns.
			printParamTable(os.Stdout, headers, rows)
		}
	}
}

// printParamTable prints a simple aligned table indented for parameter display.
func printParamTable(w *os.File, headers []string, rows [][]string) {
	// Calculate column widths.
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Print header.
	var headerParts []string
	for i, h := range headers {
		headerParts = append(headerParts, fmt.Sprintf("%-*s", widths[i], h))
	}
	fmt.Fprintf(w, "    %s\n", strings.Join(headerParts, "  "))

	// Print separator.
	var sepParts []string
	for _, width := range widths {
		sepParts = append(sepParts, strings.Repeat("-", width))
	}
	fmt.Fprintf(w, "    %s\n", strings.Join(sepParts, "  "))

	// Print rows.
	for _, row := range rows {
		var parts []string
		for i, cell := range row {
			if i < len(widths) {
				parts = append(parts, fmt.Sprintf("%-*s", widths[i], cell))
			}
		}
		fmt.Fprintf(w, "    %s\n", strings.Join(parts, "  "))
	}
}

func init() {
	describeCmd.Flags().Bool("list", false, "list all available resources")
	rootCmd.AddCommand(describeCmd)
}
