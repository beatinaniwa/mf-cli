package cmd

import (
	"strings"
	"testing"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/beatinaniwa/mf-cli/internal/auth"
)

func writeScopes() []string { return []string{auth.ScopeInvoiceWrite} }
func readScopes() []string  { return []string{auth.ScopeInvoiceRead} }

func TestRunInvoicesList_HappyPath(t *testing.T) {
	client := &fakeInvoiceClient{listResp: []byte(`{"data":[],"pagination":{}}`)}
	deps, stdout, _ := invoiceTestDeps(client, nil, readScopes(), "")
	page, perPage := 2, 50
	opts := invoicesListOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		Page:                 &page,
		PerPage:              &perPage,
		RangeKey:             "billing_date",
		From:                 "2024-04-01",
		To:                   "2024-04-30",
	}
	if err := runInvoicesList(deps, opts); err != nil {
		t.Fatalf("err = %v", err)
	}
	got := client.gotListParams.(api.BillingListParams)
	if got.RangeKey != "billing_date" || got.From != "2024-04-01" || got.To != "2024-04-30" {
		t.Errorf("params not propagated: %+v", got)
	}
	if !strings.Contains(stdout.String(), `"data"`) {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestRunInvoicesList_RejectsBadRangeKey(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{}, nil, readScopes(), "")
	opts := invoicesListOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		RangeKey:             "bogus",
	}
	err := runInvoicesList(deps, opts)
	if err == nil || !strings.Contains(err.Error(), "--range-key") {
		t.Errorf("expected range-key error, got %v", err)
	}
}

func TestRunInvoicesList_RejectsQWithFilters(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{}, nil, readScopes(), "")
	opts := invoicesListOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		Q:                    "needle",
		Status:               "下書き",
	}
	err := runInvoicesList(deps, opts)
	if err == nil || !strings.Contains(err.Error(), "--q") {
		t.Errorf("expected q exclusion error, got %v", err)
	}
}

func TestRunInvoicesList_AllowsQWithDateAndPartner(t *testing.T) {
	// Spec only documents document_number / status / partner_name /
	// tags as ignored when q is set. --from / --to / --partner-id /
	// --range-key remain effective.
	client := &fakeInvoiceClient{listResp: []byte(`{"data":[]}`)}
	deps, _, _ := invoiceTestDeps(client, nil, readScopes(), "")
	opts := invoicesListOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		Q:                    "needle",
		From:                 "2024-04-01",
		To:                   "2024-04-30",
		PartnerID:            "p1",
		RangeKey:             "billing_date",
	}
	if err := runInvoicesList(deps, opts); err != nil {
		t.Errorf("q + date/partner combo should be allowed, got %v", err)
	}
}

func TestRunInvoicesList_RejectsBadPage(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{}, nil, readScopes(), "")
	zero := 0
	opts := invoicesListOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		Page:                 &zero,
	}
	if err := runInvoicesList(deps, opts); err == nil {
		t.Error("expected error for page=0")
	}
}

func TestRunInvoicesGet_BlankIDRejected(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{}, nil, readScopes(), "")
	if err := runInvoicesGet(deps, invoicesGetOptions{}); err == nil {
		t.Fatal("expected error for blank id")
	}
}

func TestRunInvoicesGet_HappyPath(t *testing.T) {
	client := &fakeInvoiceClient{getResp: []byte(`{"id":"abc"}`)}
	deps, stdout, _ := invoiceTestDeps(client, nil, readScopes(), "")
	opts := invoicesGetOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		ID:                   "abc",
	}
	if err := runInvoicesGet(deps, opts); err != nil {
		t.Fatalf("err = %v", err)
	}
	if client.gotID != "abc" {
		t.Errorf("id not passed: %q", client.gotID)
	}
	if !strings.Contains(stdout.String(), `"id"`) {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestRunInvoicesCreate_DryRunSkipsScopeAndAPI(t *testing.T) {
	client := &fakeInvoiceClient{}
	builder := &fakeDryRunBuilder{}
	// No token scopes — preflight is skipped and dry-run runs first.
	deps, stdout, _ := invoiceTestDeps(client, builder, nil, "")
	opts := invoicesCreateOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		JSONInput:            `{"department_id":"d","billing_date":"2024-04-01","items":[{"name":"x","price":10000.25,"excise":"ten_percent"}]}`,
		DryRun:               true,
	}
	if err := runInvoicesCreate(deps, opts); err != nil {
		t.Fatalf("err = %v", err)
	}
	if builder.gotPath != "/api/v3/invoice_template_billings" {
		t.Errorf("builder path = %q", builder.gotPath)
	}
	if client.gotCreateReq != nil {
		t.Error("API client should not be called during dry-run")
	}
	if !strings.Contains(stdout.String(), `"method": "POST"`) {
		t.Errorf("stdout missing dry-run JSON: %s", stdout.String())
	}
}

func TestRunInvoicesCreate_PreservesNumberPrecision(t *testing.T) {
	client := &fakeInvoiceClient{createResp: []byte(`{"id":"new"}`)}
	deps, _, _ := invoiceTestDeps(client, nil, writeScopes(), "")
	opts := invoicesCreateOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		JSONInput:            `{"department_id":"d","billing_date":"2024-04-01","items":[{"name":"x","price":10000.25,"excise":"ten_percent"}]}`,
	}
	if err := runInvoicesCreate(deps, opts); err != nil {
		t.Fatalf("err = %v", err)
	}
	if client.gotCreateReq == nil {
		t.Fatal("createReq not captured")
	}
	if got := string(*client.gotCreateReq.Items[0].Price); got != "10000.25" {
		t.Errorf("price round-tripped to %q", got)
	}
}

func TestRunInvoicesCreate_MissingJSON(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{}, nil, writeScopes(), "")
	if err := runInvoicesCreate(deps, invoicesCreateOptions{}); err == nil {
		t.Error("expected error for missing --json")
	}
}

func TestRunInvoicesCreate_ScopeMissingRejected(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{createResp: []byte(`{}`)}, nil, []string{"unrelated.scope"}, "")
	opts := invoicesCreateOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		JSONInput:            `{"department_id":"d","billing_date":"2024-04-01","items":[{"name":"x","excise":"ten_percent"}]}`,
	}
	err := runInvoicesCreate(deps, opts)
	if err == nil || !strings.Contains(err.Error(), "invoice scope") {
		t.Errorf("expected invoice scope error, got %v", err)
	}
}

func TestRunInvoicesCreate_EmptyScopesAllowed(t *testing.T) {
	// Empty Scopes is "unknown", preflight skips.
	client := &fakeInvoiceClient{createResp: []byte(`{"id":"abc"}`)}
	deps, _, _ := invoiceTestDeps(client, nil, []string{}, "")
	opts := invoicesCreateOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		JSONInput:            `{"department_id":"d","billing_date":"2024-04-01","items":[{"name":"x","excise":"ten_percent"}]}`,
	}
	if err := runInvoicesCreate(deps, opts); err != nil {
		t.Fatalf("expected to proceed, got %v", err)
	}
	if client.gotCreateReq == nil {
		t.Error("expected API to be called")
	}
}

func TestRunInvoicesCreate_StdinJSON(t *testing.T) {
	client := &fakeInvoiceClient{createResp: []byte(`{}`)}
	deps, _, _ := invoiceTestDeps(client, nil, writeScopes(),
		`{"department_id":"d","billing_date":"2024-04-01","items":[{"name":"x","excise":"ten_percent"}]}`)
	opts := invoicesCreateOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		JSONInput:            "-",
	}
	if err := runInvoicesCreate(deps, opts); err != nil {
		t.Fatalf("err = %v", err)
	}
	if client.gotCreateReq == nil || client.gotCreateReq.DepartmentID != "d" {
		t.Errorf("stdin JSON not parsed: %+v", client.gotCreateReq)
	}
}

func TestRunInvoicesUpdate_BlankIDRejected(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{}, nil, writeScopes(), "")
	if err := runInvoicesUpdate(deps, invoicesUpdateOptions{JSONInput: `{}`}); err == nil {
		t.Error("expected error for blank id")
	}
}

func TestRunInvoicesUpdate_HappyPath(t *testing.T) {
	client := &fakeInvoiceClient{updateResp: []byte(`{"id":"abc"}`)}
	deps, stdout, _ := invoiceTestDeps(client, nil, writeScopes(), "")
	opts := invoicesUpdateOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		ID:                   "abc",
		JSONInput:            `{"title":"updated"}`,
	}
	if err := runInvoicesUpdate(deps, opts); err != nil {
		t.Fatalf("err = %v", err)
	}
	if client.gotID != "abc" || client.gotUpdateReq == nil {
		t.Errorf("update not invoked: id=%q req=%+v", client.gotID, client.gotUpdateReq)
	}
	if !strings.Contains(stdout.String(), `"id"`) {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestRunInvoicesDelete_NoContentEmitsOk(t *testing.T) {
	client := &fakeInvoiceClient{}
	deps, stdout, _ := invoiceTestDeps(client, nil, writeScopes(), "")
	opts := invoicesDeleteOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		ID:                   "abc",
	}
	if err := runInvoicesDelete(deps, opts); err != nil {
		t.Fatalf("err = %v", err)
	}
	if client.gotID != "abc" {
		t.Errorf("delete id = %q", client.gotID)
	}
	if !strings.Contains(stdout.String(), `"ok": true`) {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestRunInvoicesDelete_BlankID(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{}, nil, writeScopes(), "")
	if err := runInvoicesDelete(deps, invoicesDeleteOptions{}); err == nil {
		t.Error("expected error for blank id")
	}
}

func TestRunInvoicesCreate_ValidationCatchesBadRequest(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{}, nil, writeScopes(), "")
	opts := invoicesCreateOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		JSONInput:            `{"billing_date":"2024-04-01","items":[{"name":"x","excise":"ten_percent"}]}`,
	}
	err := runInvoicesCreate(deps, opts)
	if err == nil || !strings.Contains(err.Error(), "department_id") {
		t.Errorf("expected department_id required error, got %v", err)
	}
}

