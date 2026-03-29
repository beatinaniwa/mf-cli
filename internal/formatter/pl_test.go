package formatter_test

import (
	"testing"

	"github.com/beatinaniwa/mf-cli/internal/formatter"
)

func TestFormatPL_BasicResponse(t *testing.T) {
	input := []byte(`{
		"report_type": "trial_balance_pl",
		"start_date": "2024-01-01",
		"end_date": "2024-12-31",
		"columns": ["opening_balance", "debit_amount", "credit_amount", "closing_balance"],
		"rows": [
			{
				"type": "category",
				"name": "売上高",
				"values": [0, 1000000, 0, 1000000],
				"rows": [
					{
						"type": "account",
						"name": "売上",
						"values": [0, 1000000, 0, 1000000],
						"rows": []
					}
				]
			}
		]
	}`)

	headers, rows, err := formatter.FormatPL(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantHeaders := []string{"NAME", "OPENING_BALANCE", "DEBIT_AMOUNT", "CREDIT_AMOUNT", "CLOSING_BALANCE"}
	if len(headers) != len(wantHeaders) {
		t.Fatalf("headers len = %d, want %d", len(headers), len(wantHeaders))
	}
	for i, h := range headers {
		if h != wantHeaders[i] {
			t.Errorf("headers[%d] = %q, want %q", i, h, wantHeaders[i])
		}
	}

	if len(rows) != 2 {
		t.Fatalf("rows len = %d, want 2", len(rows))
	}

	// Category row (top-level)
	if rows[0][0] != "売上高" {
		t.Errorf("rows[0][0] = %q, want %q", rows[0][0], "売上高")
	}

	// Account row (indented)
	if rows[1][0] != "  売上" {
		t.Errorf("rows[1][0] = %q, want %q", rows[1][0], "  売上")
	}
}

func TestFormatPL_NilValues(t *testing.T) {
	input := []byte(`{
		"columns": ["opening_balance", "closing_balance"],
		"rows": [
			{
				"type": "account",
				"name": "雑収入",
				"values": [null, 500],
				"rows": []
			}
		]
	}`)

	_, rows, err := formatter.FormatPL(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("rows len = %d, want 1", len(rows))
	}
	// nil value should render as "-"
	if rows[0][1] != "-" {
		t.Errorf("rows[0][1] = %q, want %q", rows[0][1], "-")
	}
	if rows[0][2] != "500" {
		t.Errorf("rows[0][2] = %q, want %q", rows[0][2], "500")
	}
}

func TestFormatPL_EmptyRows(t *testing.T) {
	input := []byte(`{
		"columns": ["closing_balance"],
		"rows": []
	}`)

	headers, rows, err := formatter.FormatPL(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(headers) != 2 {
		t.Fatalf("headers len = %d, want 2", len(headers))
	}
	if len(rows) != 0 {
		t.Errorf("rows len = %d, want 0", len(rows))
	}
}

func TestFormatPL_InvalidJSON(t *testing.T) {
	_, _, err := formatter.FormatPL([]byte(`{invalid`))
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestFormatPL_FormatsLargeNumbers(t *testing.T) {
	input := []byte(`{
		"columns": ["closing_balance"],
		"rows": [
			{
				"type": "account",
				"name": "売上",
				"values": [1234567.5],
				"rows": []
			}
		]
	}`)

	_, rows, err := formatter.FormatPL(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Large floats should be formatted without scientific notation
	got := rows[0][1]
	if got != "1234567.5" {
		t.Errorf("rows[0][1] = %q, want %q", got, "1234567.5")
	}
}
