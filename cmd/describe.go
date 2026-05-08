package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/beatinaniwa/mf-cli/internal/output"
	"github.com/beatinaniwa/mf-cli/internal/schema"
	"github.com/spf13/cobra"
)

// EmbeddedSpec is preserved for backwards-compatibility with callers that
// still set a single accounting spec. New code should populate EmbeddedSpecs
// instead.
var EmbeddedSpec []byte

// EmbeddedSpecs holds the OpenAPI YAML bytes per API name, set by main
// before Execute(). Supported keys: "accounting", "invoice".
var EmbeddedSpecs = map[string][]byte{}

const (
	apiAccounting = "accounting"
	apiInvoice    = "invoice"
)

var describeCmd = &cobra.Command{
	Use:   "describe <resource>",
	Short: "Describe API operations for a resource",
	Long: `Show detailed API information for a resource, including available operations,
parameters, required scopes, and endpoint paths.

Use "mf describe --list" to see all available resources.

Use --api invoice to switch to the MoneyForward Invoice API spec instead
of the accounting one (which is the default).`,
	Args:          cobra.MaximumNArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		listFlag, _ := cmd.Flags().GetBool("list")
		apiFlag, _ := cmd.Flags().GetString("api")

		var resource string
		if len(args) > 0 {
			resource = args[0]
		}

		err := runDescribe(specsForDescribe(), apiFlag, format, listFlag, resource, os.Stdout)
		if err != nil {
			exitError(err, 1)
		}
		return nil
	},
}

// specsForDescribe returns the spec map, falling back to the legacy
// EmbeddedSpec single variable for the accounting key when callers
// have not populated EmbeddedSpecs.
func specsForDescribe() map[string][]byte {
	if len(EmbeddedSpecs) > 0 {
		return EmbeddedSpecs
	}
	if len(EmbeddedSpec) > 0 {
		return map[string][]byte{apiAccounting: EmbeddedSpec}
	}
	return nil
}

// runDescribe is the pure, testable core of `mf describe`. It does not
// call os.Exit and writes all output to stdout. Errors are returned for
// the caller to format / exit on.
func runDescribe(specs map[string][]byte, apiName, formatName string, listFlag bool, resource string, stdout io.Writer) error {
	if apiName == "" {
		apiName = apiAccounting
	}

	specBytes, ok := specs[apiName]
	if !ok {
		valid := make([]string, 0, len(specs))
		for name := range specs {
			valid = append(valid, name)
		}
		return fmt.Errorf("invalid --api %q: must be one of %v", apiName, valid)
	}
	if len(specBytes) == 0 {
		return fmt.Errorf("OpenAPI spec for %q is not embedded", apiName)
	}

	var (
		s   *schema.Schema
		err error
	)
	switch apiName {
	case apiAccounting:
		s, err = schema.NewAccounting(specBytes)
	case apiInvoice:
		s, err = schema.NewInvoice(specBytes)
	default:
		return fmt.Errorf("invalid --api %q: must be %q or %q", apiName, apiAccounting, apiInvoice)
	}
	if err != nil {
		return fmt.Errorf("failed to load API schema: %w", err)
	}

	if listFlag {
		resources := s.ListResources()
		if formatName == "json" || formatName == "" {
			data, err := json.MarshalIndent(resources, "", "  ")
			if err != nil {
				return err
			}
			fmt.Fprintln(stdout, string(data))
			return nil
		}
		headers := []string{"RESOURCE"}
		var rows [][]string
		for _, r := range resources {
			rows = append(rows, []string{r})
		}
		output.PrintTable(stdout, headers, rows)
		return nil
	}

	if resource == "" {
		return fmt.Errorf("resource name is required; use --list to see available resources")
	}

	info, err := s.Describe(resource)
	if err != nil {
		return err
	}

	if formatName == "table" {
		printDescribeTable(stdout, info)
		return nil
	}

	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal result: %w", err)
	}
	fmt.Fprintln(stdout, string(data))
	return nil
}

func printDescribeTable(w io.Writer, info *schema.ResourceInfo) {
	fmt.Fprintf(w, "Resource: %s\n\n", info.Resource)

	for i, op := range info.Operations {
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "  %s %s\n", op.Method, op.Path)
		if op.Summary != "" {
			fmt.Fprintf(w, "  Summary: %s\n", op.Summary)
		}
		if op.RequiredScope != "" {
			fmt.Fprintf(w, "  Scope:   %s\n", op.RequiredScope)
		}
		if op.HasRequestBody {
			fmt.Fprintf(w, "  Body:    required\n")
		}
		if op.RequestBodySchemaRef != "" {
			fmt.Fprintf(w, "  Body schema: %s\n", op.RequestBodySchemaRef)
		}
		if len(op.Parameters) > 0 {
			fmt.Fprintf(w, "  Parameters:\n")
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
			printParamTable(w, headers, rows)
		}
	}
}

// printParamTable prints a simple aligned table indented for parameter display.
func printParamTable(w io.Writer, headers []string, rows [][]string) {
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

	var headerParts []string
	for i, h := range headers {
		headerParts = append(headerParts, fmt.Sprintf("%-*s", widths[i], h))
	}
	fmt.Fprintf(w, "    %s\n", strings.Join(headerParts, "  "))

	var sepParts []string
	for _, width := range widths {
		sepParts = append(sepParts, strings.Repeat("-", width))
	}
	fmt.Fprintf(w, "    %s\n", strings.Join(sepParts, "  "))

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
	describeCmd.Flags().String("api", apiAccounting, "API spec to describe (accounting|invoice)")
	rootCmd.AddCommand(describeCmd)
}
