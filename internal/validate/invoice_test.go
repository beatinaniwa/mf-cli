package validate

import (
	"encoding/json"
	"strings"
	"testing"

	invoicemodel "github.com/beatinaniwa/mf-cli/internal/model/invoice"
)

func TestValidateInvoiceDate(t *testing.T) {
	cases := []struct {
		in      string
		wantErr bool
	}{
		{"2024-04-01", false},
		{"2024/04/01", false},
		{"2024-4-1", true},
		{"April 1", true},
		{"", true},
	}
	for _, c := range cases {
		err := ValidateInvoiceDate(c.in)
		if (err != nil) != c.wantErr {
			t.Errorf("ValidateInvoiceDate(%q) err=%v wantErr=%v", c.in, err, c.wantErr)
		}
	}
}

func strPtr(s string) *string { return &s }
func numPtr(s string) *json.Number {
	n := json.Number(s)
	return &n
}

func TestValidateInvoiceCreateRequest_Required(t *testing.T) {
	cases := []struct {
		name string
		req  *invoicemodel.CreateBillingRequest
		want string
	}{
		{"nil", nil, "create request is nil"},
		{"missing department_id", &invoicemodel.CreateBillingRequest{BillingDate: "2024-04-01"}, "department_id"},
		{"missing billing_date", &invoicemodel.CreateBillingRequest{DepartmentID: "d"}, "billing_date"},
		{"bad billing_date", &invoicemodel.CreateBillingRequest{DepartmentID: "d", BillingDate: "tomorrow"}, "billing_date"},
	}
	for _, c := range cases {
		err := ValidateInvoiceCreateRequest(c.req)
		if err == nil {
			t.Errorf("%s: expected error", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error = %q, want substring %q", c.name, err.Error(), c.want)
		}
	}
}

func TestValidateInvoiceCreateRequest_OK(t *testing.T) {
	req := &invoicemodel.CreateBillingRequest{
		DepartmentID: "d",
		BillingDate:  "2024-04-01",
		Title:        strPtr("April"),
		Items: []invoicemodel.CreateBillingItem{
			{Name: strPtr("Consult"), Price: numPtr("10000.25"), Quantity: numPtr("1"), Excise: strPtr("ten_percent")},
		},
	}
	if err := ValidateInvoiceCreateRequest(req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateInvoiceCreateRequest_TitleMaxLen(t *testing.T) {
	long := strings.Repeat("x", 201)
	req := &invoicemodel.CreateBillingRequest{
		DepartmentID: "d",
		BillingDate:  "2024-04-01",
		Title:        &long,
	}
	err := ValidateInvoiceCreateRequest(req)
	if err == nil || !strings.Contains(err.Error(), "title exceeds") {
		t.Errorf("expected title length error, got: %v", err)
	}
}

func TestValidateInvoiceCreateRequest_MultibyteTitleAllowed(t *testing.T) {
	// 200 Japanese characters = 600 UTF-8 bytes. The spec's maxLength
	// counts code points, not bytes, so this must be accepted.
	jp := strings.Repeat("請", 200)
	req := &invoicemodel.CreateBillingRequest{
		DepartmentID: "d",
		BillingDate:  "2024-04-01",
		Title:        &jp,
		Items: []invoicemodel.CreateBillingItem{
			{Name: strPtr("x"), Excise: strPtr("ten_percent")},
		},
	}
	if err := ValidateInvoiceCreateRequest(req); err != nil {
		t.Errorf("200 multibyte chars should be accepted, got: %v", err)
	}
}

func TestValidateInvoiceCreateRequest_MultibyteTitleOverLimit(t *testing.T) {
	jp := strings.Repeat("請", 201)
	req := &invoicemodel.CreateBillingRequest{
		DepartmentID: "d",
		BillingDate:  "2024-04-01",
		Title:        &jp,
	}
	if err := ValidateInvoiceCreateRequest(req); err == nil {
		t.Errorf("201 multibyte chars should be rejected")
	}
}

func TestValidateInvoiceCreateRequest_ItemsExciseEnum(t *testing.T) {
	req := &invoicemodel.CreateBillingRequest{
		DepartmentID: "d",
		BillingDate:  "2024-04-01",
		Items: []invoicemodel.CreateBillingItem{
			{Name: strPtr("x"), Excise: strPtr("foo")},
		},
	}
	err := ValidateInvoiceCreateRequest(req)
	if err == nil || !strings.Contains(err.Error(), "excise") {
		t.Errorf("expected excise enum error, got: %v", err)
	}
}

func TestValidateInvoiceCreateRequest_ItemsExciseRequiredWithoutItemID(t *testing.T) {
	req := &invoicemodel.CreateBillingRequest{
		DepartmentID: "d",
		BillingDate:  "2024-04-01",
		Items: []invoicemodel.CreateBillingItem{
			{Name: strPtr("x")},
		},
	}
	err := ValidateInvoiceCreateRequest(req)
	if err == nil || !strings.Contains(err.Error(), "excise is required") {
		t.Errorf("expected excise required error, got: %v", err)
	}
}

func TestValidateInvoiceCreateRequest_ItemsBadNumber(t *testing.T) {
	req := &invoicemodel.CreateBillingRequest{
		DepartmentID: "d",
		BillingDate:  "2024-04-01",
		Items: []invoicemodel.CreateBillingItem{
			{Name: strPtr("x"), Excise: strPtr("ten_percent"), Price: numPtr("not-a-number")},
		},
	}
	err := ValidateInvoiceCreateRequest(req)
	if err == nil || !strings.Contains(err.Error(), "price") {
		t.Errorf("expected numeric error, got: %v", err)
	}
}

func TestValidateInvoiceUpdateRequest_OptionalFieldsOnly(t *testing.T) {
	if err := ValidateInvoiceUpdateRequest(&invoicemodel.UpdateBillingRequest{}); err != nil {
		t.Fatalf("update with no fields should succeed, got: %v", err)
	}
}

func TestValidateInvoiceUpdateRequest_BadDate(t *testing.T) {
	bad := "tomorrow"
	err := ValidateInvoiceUpdateRequest(&invoicemodel.UpdateBillingRequest{BillingDate: &bad})
	if err == nil || !strings.Contains(err.Error(), "billing_date") {
		t.Errorf("expected billing_date error, got: %v", err)
	}
}
