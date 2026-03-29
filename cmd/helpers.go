package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/beatinaniwa/mf-cli/internal/output"
)

// readJSONInput reads JSON from the --json flag value or stdin (when value is "-").
func readJSONInput(jsonFlag string) ([]byte, error) {
	if jsonFlag == "-" {
		return io.ReadAll(os.Stdin)
	}
	return []byte(jsonFlag), nil
}

// outputResult handles field filtering and format-based output.
// data is the raw JSON bytes from the API.
// tableRenderer receives (possibly filtered) data and is called when format is "table".
func outputResult(data []byte, tableRenderer func([]byte)) {
	if format == "table" && tableRenderer != nil {
		tableRenderer(data)
		return
	}

	if fields != "" {
		filtered, err := api.FilterFields(data, fields)
		if err != nil {
			output.PrintError(os.Stderr, err.Error(), 0, "", nil, "")
			os.Exit(1)
		}
		data = filtered
	}

	// Write raw JSON to stdout.
	var indented json.RawMessage
	if err := json.Unmarshal(data, &indented); err != nil {
		// If it's not valid JSON, write as-is.
		fmt.Fprintln(os.Stdout, string(data))
		return
	}
	pretty, err := json.MarshalIndent(indented, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stdout, string(data))
		return
	}
	fmt.Fprintln(os.Stdout, string(pretty))
}

// exitError prints an error in JSON format to stderr and exits.
func exitError(err error, code int) {
	apiErr, ok := err.(*api.APIError)
	if ok {
		output.PrintError(os.Stderr, apiErr.Error(), apiErr.StatusCode, apiErr.Operation, apiErr.Errors, apiErr.RawResponse)
	} else {
		output.PrintError(os.Stderr, err.Error(), 0, "", nil, "")
	}
	os.Exit(code)
}

func boolPtr(b bool) *bool  { return &b }
func intPtr(i int) *int     { return &i }

func readAndUnmarshalJSON(jsonFlag string, v any) error {
	data, err := readJSONInput(jsonFlag)
	if err != nil {
		return fmt.Errorf("reading JSON input: %w", err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return nil
}

func handleDryRun(client *api.Client, method, path string, body any) {
	dryRun, err := client.BuildRequest(method, path, nil, body)
	if err != nil {
		exitError(err, 1)
	}
	data, err := json.MarshalIndent(dryRun, "", "  ")
	if err != nil {
		exitError(fmt.Errorf("marshaling dry-run output: %w", err), 1)
	}
	fmt.Fprintln(os.Stdout, string(data))
}

func unmarshalOrExit(data []byte, v any) {
	if err := json.Unmarshal(data, v); err != nil {
		output.PrintError(os.Stderr, fmt.Sprintf("failed to parse response: %s", err), 0, "", nil, "")
		os.Exit(1)
	}
}
