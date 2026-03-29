package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestPrintJSON_ValidData(t *testing.T) {
	var buf bytes.Buffer
	data := map[string]string{"name": "test", "value": "123"}
	PrintJSON(&buf, data)

	got := buf.String()

	// Verify it's valid JSON
	var parsed map[string]string
	if err := json.Unmarshal([]byte(got), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v\ngot: %s", err, got)
	}

	if parsed["name"] != "test" {
		t.Errorf("parsed[\"name\"] = %q, want %q", parsed["name"], "test")
	}
	if parsed["value"] != "123" {
		t.Errorf("parsed[\"value\"] = %q, want %q", parsed["value"], "123")
	}

	// Verify indentation (2 spaces)
	if !strings.Contains(got, "  \"name\"") {
		t.Errorf("output should be indented with 2 spaces, got:\n%s", got)
	}

	// Verify trailing newline
	if !strings.HasSuffix(got, "\n") {
		t.Error("output should end with a newline")
	}
}

func TestPrintJSON_UnmarshalableData(t *testing.T) {
	var buf bytes.Buffer
	ch := make(chan int) // channels cannot be marshaled to JSON
	PrintJSON(&buf, ch)

	got := buf.String()
	if !strings.Contains(got, "error") {
		t.Errorf("output should contain error message, got: %s", got)
	}
	if !strings.Contains(got, "failed to marshal JSON") {
		t.Errorf("output should contain 'failed to marshal JSON', got: %s", got)
	}
}

func TestPrintError_StructuredOutput(t *testing.T) {
	var buf bytes.Buffer
	PrintError(&buf, "api_error", 401, "get_office", nil, "unauthorized")

	got := buf.String()

	var parsed ErrorResponse
	if err := json.Unmarshal([]byte(got), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v\ngot: %s", err, got)
	}

	if parsed.Error != "api_error" {
		t.Errorf("Error = %q, want %q", parsed.Error, "api_error")
	}
	if parsed.HTTPStatus != 401 {
		t.Errorf("HTTPStatus = %d, want %d", parsed.HTTPStatus, 401)
	}
	if parsed.Operation != "get_office" {
		t.Errorf("Operation = %q, want %q", parsed.Operation, "get_office")
	}
	if parsed.RawResponse != "unauthorized" {
		t.Errorf("RawResponse = %q, want %q", parsed.RawResponse, "unauthorized")
	}
}

func TestPrintTable_FormatsHeadersAndRows(t *testing.T) {
	var buf bytes.Buffer
	headers := []string{"ID", "Name", "Amount"}
	rows := [][]string{
		{"1", "Alice", "1000"},
		{"2", "Bob", "2000"},
	}
	PrintTable(&buf, headers, rows)

	got := buf.String()
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")

	if len(lines) != 3 {
		t.Fatalf("expected 3 lines (1 header + 2 rows), got %d:\n%s", len(lines), got)
	}

	// Verify header line contains all headers
	for _, h := range headers {
		if !strings.Contains(lines[0], h) {
			t.Errorf("header line should contain %q, got: %q", h, lines[0])
		}
	}

	// Verify data rows contain the expected values
	if !strings.Contains(lines[1], "Alice") || !strings.Contains(lines[1], "1000") {
		t.Errorf("first row should contain Alice and 1000, got: %q", lines[1])
	}
	if !strings.Contains(lines[2], "Bob") || !strings.Contains(lines[2], "2000") {
		t.Errorf("second row should contain Bob and 2000, got: %q", lines[2])
	}

	// Verify tab alignment: columns should be aligned with at least 2-space padding
	// The tabwriter uses minwidth=0, tabwidth=0, padding=2
	if !strings.Contains(lines[0], "  ") {
		t.Errorf("header should have at least 2-space padding between columns, got: %q", lines[0])
	}
}
