package invoice

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixturePath returns the absolute path to a fixture file under
// internal/api/testdata, which is shared between the api and model packages.
func fixturePath(t *testing.T, name string) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	// internal/model/invoice → internal/api/testdata
	return filepath.Join(wd, "..", "..", "api", "testdata", name)
}

func TestBilling_UnmarshalListFixture(t *testing.T) {
	data, err := os.ReadFile(fixturePath(t, "billings_list.json"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var resp ListBillingsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(resp.Data) != 1 {
		t.Fatalf("Data length = %d, want 1", len(resp.Data))
	}
	b := resp.Data[0]
	if b.ID != "dLyLiVH5XrNW9OdUw4aYHQ" {
		t.Errorf("ID = %q", b.ID)
	}
	if b.PaymentStatus != "未入金" {
		t.Errorf("PaymentStatus = %q", b.PaymentStatus)
	}
	if b.PostingStatus != "未郵送" {
		t.Errorf("PostingStatus = %q", b.PostingStatus)
	}
	if b.TotalPrice != "11000" {
		t.Errorf("TotalPrice = %q", b.TotalPrice)
	}
	if !b.UseInvoiceTemplate {
		t.Error("UseInvoiceTemplate should be true")
	}
	if resp.Pagination.PerPage != 100 {
		t.Errorf("Pagination.PerPage = %d", resp.Pagination.PerPage)
	}
}

func TestBilling_UnmarshalGetFixture(t *testing.T) {
	data, err := os.ReadFile(fixturePath(t, "billing_get.json"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var b Billing
	if err := json.Unmarshal(data, &b); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(b.Items) != 1 {
		t.Fatalf("Items length = %d", len(b.Items))
	}
	if b.Items[0].Price != "10000" {
		t.Errorf("Items[0].Price = %q", b.Items[0].Price)
	}
	if b.Items[0].Excise != "ten_percent" {
		t.Errorf("Items[0].Excise = %q", b.Items[0].Excise)
	}
}

func TestCreateBillingRequest_MarshalPreservesNumberLiterals(t *testing.T) {
	// Build a request whose price uses a literal that float64 would
	// rewrite (e.g. 10000.25). json.Number must keep it verbatim.
	dec := func(s string) *json.Number { n := json.Number(s); return &n }
	str := func(s string) *string { return &s }
	req := CreateBillingRequest{
		DepartmentID: "dept-1",
		BillingDate:  "2024-04-01",
		Title:        str("April invoice"),
		Items: []CreateBillingItem{
			{
				Name:     str("Consulting"),
				Price:    dec("10000.25"),
				Quantity: dec("0.10"),
				Excise:   str("ten_percent"),
			},
		},
	}
	out, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	s := string(out)
	for _, want := range []string{
		`"price":10000.25`,
		`"quantity":0.10`,
		`"department_id":"dept-1"`,
		`"billing_date":"2024-04-01"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("output missing %q: %s", want, s)
		}
	}
	// Optional pointer fields that were not set must be omitted.
	for _, mustNotContain := range []string{"memo", "due_date", "sales_date"} {
		if strings.Contains(s, mustNotContain) {
			t.Errorf("output unexpectedly contains optional field %q: %s", mustNotContain, s)
		}
	}
}

func TestCreateBillingRequest_TagNamesEmptySliceEmitted(t *testing.T) {
	tags := []string{}
	req := CreateBillingRequest{
		DepartmentID: "d",
		BillingDate:  "2024-04-01",
		TagNames:     &tags,
	}
	out, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"tag_names":[]`) {
		t.Errorf("expected explicit empty tag_names array, got: %s", out)
	}
}

func TestCreateBillingRequest_TagNamesNilOmitted(t *testing.T) {
	req := CreateBillingRequest{
		DepartmentID: "d",
		BillingDate:  "2024-04-01",
	}
	out, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "tag_names") {
		t.Errorf("nil TagNames should be omitted, got: %s", out)
	}
}

func TestUpdateBillingRequest_OmitsItems(t *testing.T) {
	// PUT /billings/{id} does not accept an `items` field. The marshal
	// shape must therefore not contain it, even if a future change
	// accidentally adds an Items field to the struct.
	req := UpdateBillingRequest{}
	out, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out); got != `{}` {
		t.Errorf("empty UpdateBillingRequest = %q, want {}", got)
	}
}

func TestCreateBillingRequest_FixtureMatchesModel(t *testing.T) {
	data, err := os.ReadFile(fixturePath(t, "create_billing_request.json"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.UseNumber()
	var req CreateBillingRequest
	if err := dec.Decode(&req); err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if req.DepartmentID == "" || req.BillingDate == "" {
		t.Errorf("required fields missing: %+v", req)
	}
	if len(req.Items) != 1 {
		t.Fatalf("Items length = %d", len(req.Items))
	}
	if req.Items[0].Price == nil || string(*req.Items[0].Price) != "10000.25" {
		t.Errorf("price not preserved: %+v", req.Items[0].Price)
	}
}
