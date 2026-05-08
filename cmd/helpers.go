package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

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

	var buf bytes.Buffer
	if err := json.Indent(&buf, data, "", "  "); err != nil {
		fmt.Fprintln(os.Stdout, string(data))
		return
	}
	fmt.Fprintln(os.Stdout, buf.String())
}

// exitError prints an error in JSON format to stderr and exits.
func exitError(err error, code int) {
	var apiErr *api.APIError
	if errors.As(err, &apiErr) {
		output.PrintError(os.Stderr, apiErr.Error(), apiErr.StatusCode, apiErr.Operation, apiErr.Errors, apiErr.RawResponse)
	} else {
		output.PrintError(os.Stderr, err.Error(), 0, "", nil, "")
	}
	os.Exit(code)
}

func boolPtr(b bool) *bool { return &b }
func intPtr(i int) *int    { return &i }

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

// ---------------------------------------------------------------------------
// Helpers introduced for the new invoice command pattern.
//
// These accept an io.Writer and never call os.Exit, so pure runner
// functions can be unit tested with a bytes.Buffer. They live alongside
// the legacy globals-based helpers above for backwards compatibility.
// ---------------------------------------------------------------------------

// readJSONInputFrom returns JSON bytes. When jsonFlag is "-" it reads
// from r (typically a stdin handle injected via cmdDeps). Otherwise it
// returns the flag value as-is. Filename support is intentionally not
// added — users can pipe via `$(cat file.json)` on the shell.
func readJSONInputFrom(r io.Reader, jsonFlag string) ([]byte, error) {
	if jsonFlag == "-" {
		if r == nil {
			r = os.Stdin
		}
		return io.ReadAll(r)
	}
	return []byte(jsonFlag), nil
}

// readAndUnmarshalJSONUseNumber decodes JSON with UseNumber so numeric
// literals are preserved as json.Number strings rather than coerced to
// float64. Used by invoice create/update to keep monetary precision.
//
// We also reject inputs that contain extra data after the first JSON
// value. json.Decoder silently stops after the first value, so e.g.
// `{"a":1}garbage`, `{"a":1}{"b":2}`, or even a stray `]`/`}` would
// otherwise pass. dec.More() is not enough — it returns false on a
// closing delimiter — so we attempt a second Decode and require io.EOF.
func readAndUnmarshalJSONUseNumber(r io.Reader, jsonFlag string, v any) error {
	data, err := readJSONInputFrom(r, jsonFlag)
	if err != nil {
		return fmt.Errorf("reading JSON input: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	// Reject unknown fields so a typo or a field that the target
	// endpoint does not accept (e.g. `items` on UpdateBillingRequest)
	// surfaces immediately instead of being silently dropped.
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	var trailing json.RawMessage
	switch err := dec.Decode(&trailing); err {
	case io.EOF:
		// expected: nothing beyond the first value
	case nil:
		return fmt.Errorf("invalid JSON: unexpected trailing data after first value")
	default:
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return nil
}

// outputResultTo writes a JSON or table representation of data to w. It
// returns errors instead of calling os.Exit, so the caller controls
// the failure path.
//
// Behavior matches the legacy outputResult: when format=="table" and
// tableRenderer is non-nil, fields filtering is skipped (table
// renderers expect the full envelope). Otherwise --fields is applied
// and the result is pretty-printed JSON.
func outputResultTo(w io.Writer, data []byte, formatName, fields string, tableRenderer func(io.Writer, []byte) error) error {
	if formatName == "table" && tableRenderer != nil {
		return tableRenderer(w, data)
	}
	if fields != "" {
		filtered, err := api.FilterFields(data, fields)
		if err != nil {
			return err
		}
		data = filtered
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, data, "", "  "); err != nil {
		_, _ = fmt.Fprintln(w, string(data))
		return nil
	}
	_, _ = fmt.Fprintln(w, buf.String())
	return nil
}

// handleDryRunTo writes a dry-run output to w using the supplied
// builder. It is the no-os.Exit counterpart to handleDryRun and is
// intended for the new pure runners.
func handleDryRunTo(w io.Writer, builder DryRunBuilder, method, path string, body any) error {
	out, err := builder.BuildRequest(method, path, nil, body)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling dry-run output: %w", err)
	}
	_, _ = fmt.Fprintln(w, string(data))
	return nil
}

// formatInvoiceAPIError inspects err for OAuth2 insufficient_scope
// signals. When found it returns a friendly remediation message and
// replaced=true; otherwise it returns ("", false) and the caller
// should fall back to the original error message.
//
// Only an explicit `insufficient_scope` or `invalid_scope` code in an
// API error body counts. A generic 403 is left alone — that may be a
// tenant permission or resource access denial unrelated to OAuth.
func formatInvoiceAPIError(err error) (string, bool) {
	var apiErr *api.APIError
	if !errors.As(err, &apiErr) {
		return "", false
	}
	if !invoiceScopeSignal(apiErr) {
		return "", false
	}
	return "your token does not include the required invoice scope. " +
		"Run `unset MF_SCOPES && mf auth login --scopes all` to re-authenticate with both invoice scopes.", true
}

func invoiceScopeSignal(apiErr *api.APIError) bool {
	for _, e := range apiErr.Errors {
		if isInsufficientScopeCode(e.Code) {
			return true
		}
	}
	// Last resort: a quick substring check on the raw response in case
	// the OAuth body landed without a recognized code mapping.
	raw := apiErr.RawResponse
	if raw == "" {
		return false
	}
	return strings.Contains(raw, "insufficient_scope") || strings.Contains(raw, "invalid_scope")
}

func isInsufficientScopeCode(code string) bool {
	switch code {
	case "insufficient_scope", "invalid_scope":
		return true
	}
	return false
}

// exitInvoiceAPIError exits with a friendly insufficient-scope hint
// when applicable, otherwise delegates to exitError.
//
// When formatInvoiceAPIError matches, we surface the friendly message
// as the top-level error rather than wrapping the original *api.APIError
// — exitError uses APIError.Error() (which contains low-level detail
// like the raw OAuth body) when errors.As succeeds, which would bury
// the remediation hint. We still preserve the underlying status / fields
// by writing them through output.PrintError directly so agents can
// inspect them.
func exitInvoiceAPIError(err error) {
	if msg, ok := formatInvoiceAPIError(err); ok {
		var apiErr *api.APIError
		if errors.As(err, &apiErr) {
			output.PrintError(os.Stderr, msg, apiErr.StatusCode, apiErr.Operation, apiErr.Errors, apiErr.RawResponse)
		} else {
			output.PrintError(os.Stderr, msg, 0, "", nil, "")
		}
		os.Exit(1)
		return
	}
	exitError(err, 1)
}

// DryRunBuilder is the minimal interface needed by handleDryRunTo. It
// matches *api.Client.BuildRequest so the production client satisfies
// it without an adapter; tests can supply a fake.
type DryRunBuilder interface {
	BuildRequest(method, path string, query url.Values, body any) (*api.DryRunOutput, error)
}
