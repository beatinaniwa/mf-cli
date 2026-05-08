package schema

import (
	"strings"
	"testing"
)

// Minimal OpenAPI spec YAML for testing. Contains two paths:
// - /api/v3/offices (GET with parameters and security)
// - /api/v3/journals (GET list), /api/v3/journals/{id} (GET single, DELETE)
const testSpecYAML = `
openapi: "3.0.0"
info:
  title: Test API
  version: "1.0"
paths:
  /api/v3/offices:
    get:
      operationId: getOffice
      summary: Get office info
      description: "<p>Returns the <b>office</b> details.</p>\n\nWith extra info."
      parameters:
        - name: office_id
          in: query
          required: true
          schema:
            type: integer
            format: int64
        - name: fields
          in: query
          required: false
          schema:
            type: array
            items:
              type: string
      security:
        - OAuth2:
            - office:read
      requestBody:
        content:
          application/json:
            schema:
              type: object
  /api/v3/journals:
    get:
      operationId: listJournals
      summary: List journals
      description: "Get all journals"
      parameters:
        - name: page
          in: query
          required: false
          schema:
            type: integer
    post:
      operationId: createJournal
      summary: Create a journal
      description: ""
      requestBody:
        content:
          application/json:
            schema:
              type: object
      security:
        - OAuth2:
            - journal:write
  /api/v3/journals/{id}:
    get:
      operationId: getJournal
      summary: Get a journal
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: string
    delete:
      operationId: deleteJournal
      summary: Delete a journal
      security:
        - BasicAuth: []
        - OAuth2:
            - journal:write
`

func mustNewSchema(t *testing.T, yaml string) *Schema {
	t.Helper()
	s, err := New([]byte(yaml))
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}
	return s
}

// --- New ---

func TestNew_ValidYAML(t *testing.T) {
	t.Parallel()
	s, err := New([]byte(testSpecYAML))
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}
	if s == nil {
		t.Fatal("New() returned nil schema")
	}
	if s.spec == nil {
		t.Fatal("New() returned schema with nil spec")
	}
}

func TestNew_InvalidYAML(t *testing.T) {
	t.Parallel()
	_, err := New([]byte("{{invalid yaml"))
	if err == nil {
		t.Fatal("New() expected error for invalid YAML, got nil")
	}
	if !strings.Contains(err.Error(), "failed to parse OpenAPI spec") {
		t.Errorf("error should mention 'failed to parse OpenAPI spec', got: %s", err.Error())
	}
}

func TestNew_EmptyYAML(t *testing.T) {
	t.Parallel()
	s, err := New([]byte(""))
	if err != nil {
		t.Fatalf("New() returned error for empty YAML: %v", err)
	}
	// Empty YAML unmarshals to nil map; Describe should fail gracefully.
	if s == nil {
		t.Fatal("New() returned nil schema for empty YAML")
	}
}

// --- ListResources ---

func TestListResources_ReturnsSortedList(t *testing.T) {
	t.Parallel()
	s := mustNewSchema(t, testSpecYAML)
	resources := s.ListResources()

	if len(resources) != len(accountingResourcePathMap) {
		t.Fatalf("ListResources() returned %d items, want %d", len(resources), len(accountingResourcePathMap))
	}

	// Verify sorted order.
	for i := 1; i < len(resources); i++ {
		if resources[i] < resources[i-1] {
			t.Errorf("ListResources() not sorted: %q appears after %q", resources[i], resources[i-1])
		}
	}
}

func TestListResources_ContainsKnownResources(t *testing.T) {
	t.Parallel()
	s := mustNewSchema(t, testSpecYAML)
	resources := s.ListResources()

	expected := []string{"office", "journals", "reports", "accounts"}
	resSet := make(map[string]bool)
	for _, r := range resources {
		resSet[r] = true
	}
	for _, e := range expected {
		if !resSet[e] {
			t.Errorf("ListResources() missing expected resource %q", e)
		}
	}
}

// --- Describe ---

func TestDescribe_ValidResource_Office(t *testing.T) {
	t.Parallel()
	s := mustNewSchema(t, testSpecYAML)

	info, err := s.Describe("office")
	if err != nil {
		t.Fatalf("Describe(office) returned error: %v", err)
	}
	if info.Resource != "office" {
		t.Errorf("Resource = %q, want %q", info.Resource, "office")
	}
	if len(info.Operations) != 1 {
		t.Fatalf("expected 1 operation for office, got %d", len(info.Operations))
	}

	op := info.Operations[0]
	if op.Name != "getOffice" {
		t.Errorf("Name = %q, want %q", op.Name, "getOffice")
	}
	if op.Method != "GET" {
		t.Errorf("Method = %q, want %q", op.Method, "GET")
	}
	if op.Path != "/api/v3/offices" {
		t.Errorf("Path = %q, want %q", op.Path, "/api/v3/offices")
	}
	if op.Summary != "Get office info" {
		t.Errorf("Summary = %q, want %q", op.Summary, "Get office info")
	}
	if op.RequiredScope != "office:read" {
		t.Errorf("RequiredScope = %q, want %q", op.RequiredScope, "office:read")
	}
	if !op.HasRequestBody {
		t.Error("HasRequestBody = false, want true")
	}
	// Description should have HTML stripped.
	if strings.Contains(op.Description, "<p>") || strings.Contains(op.Description, "<b>") {
		t.Errorf("Description still contains HTML tags: %q", op.Description)
	}
	// Parameters.
	if len(op.Parameters) != 2 {
		t.Fatalf("expected 2 parameters, got %d", len(op.Parameters))
	}
	p0 := op.Parameters[0]
	if p0.Name != "office_id" || p0.In != "query" || !p0.Required || p0.Type != "integer(int64)" {
		t.Errorf("parameter[0] = %+v, unexpected values", p0)
	}
	p1 := op.Parameters[1]
	if p1.Name != "fields" || p1.Type != "array[string]" {
		t.Errorf("parameter[1] = %+v, unexpected values", p1)
	}
}

func TestDescribe_ValidResource_Journals(t *testing.T) {
	t.Parallel()
	s := mustNewSchema(t, testSpecYAML)

	info, err := s.Describe("journals")
	if err != nil {
		t.Fatalf("Describe(journals) returned error: %v", err)
	}
	if info.Resource != "journals" {
		t.Errorf("Resource = %q, want %q", info.Resource, "journals")
	}
	// journals maps to two paths: /api/v3/journals (GET, POST) + /api/v3/journals/{id} (GET, DELETE)
	if len(info.Operations) != 4 {
		t.Fatalf("expected 4 operations for journals, got %d", len(info.Operations))
	}

	// Verify operation IDs are present.
	opIDs := make(map[string]bool)
	for _, op := range info.Operations {
		opIDs[op.Name] = true
	}
	for _, expected := range []string{"listJournals", "createJournal", "getJournal", "deleteJournal"} {
		if !opIDs[expected] {
			t.Errorf("missing expected operation %q", expected)
		}
	}
}

func TestDescribe_CaseInsensitive(t *testing.T) {
	t.Parallel()
	s := mustNewSchema(t, testSpecYAML)

	info, err := s.Describe("OFFICE")
	if err != nil {
		t.Fatalf("Describe(OFFICE) returned error: %v", err)
	}
	if info.Resource != "OFFICE" {
		t.Errorf("Resource should preserve original case, got %q", info.Resource)
	}
	if len(info.Operations) == 0 {
		t.Error("expected operations for case-insensitive lookup")
	}
}

func TestDescribe_UnknownResource(t *testing.T) {
	t.Parallel()
	s := mustNewSchema(t, testSpecYAML)

	_, err := s.Describe("nonexistent")
	if err == nil {
		t.Fatal("Describe(nonexistent) expected error, got nil")
	}
	if !strings.Contains(err.Error(), "unknown resource") {
		t.Errorf("error should contain 'unknown resource', got: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "available resources") {
		t.Errorf("error should list available resources, got: %s", err.Error())
	}
}

func TestDescribe_NoPaths(t *testing.T) {
	t.Parallel()
	s := mustNewSchema(t, `openapi: "3.0.0"`)

	_, err := s.Describe("office")
	if err == nil {
		t.Fatal("Describe() expected error when spec has no paths, got nil")
	}
	if !strings.Contains(err.Error(), "no paths section") {
		t.Errorf("error should mention 'no paths section', got: %s", err.Error())
	}
}

func TestDescribe_PathExistsButNoOperations(t *testing.T) {
	t.Parallel()
	// Spec has the path key but no HTTP methods defined under it.
	s := mustNewSchema(t, `
openapi: "3.0.0"
paths:
  /api/v3/offices: {}
`)

	_, err := s.Describe("office")
	if err == nil {
		t.Fatal("Describe() expected error when path has no operations, got nil")
	}
	if !strings.Contains(err.Error(), "no operations found") {
		t.Errorf("error should mention 'no operations found', got: %s", err.Error())
	}
}

// --- extractParameters ---

func TestExtractParameters_NoParameters(t *testing.T) {
	t.Parallel()
	opData := map[string]any{
		"operationId": "test",
	}
	params := extractParameters(opData)
	if params != nil {
		t.Errorf("extractParameters() = %v, want nil", params)
	}
}

func TestExtractParameters_WithParameters(t *testing.T) {
	t.Parallel()
	opData := map[string]any{
		"parameters": []any{
			map[string]any{
				"name":     "page",
				"in":       "query",
				"required": false,
				"schema": map[string]any{
					"type": "integer",
				},
			},
			map[string]any{
				"name":     "id",
				"in":       "path",
				"required": true,
				"schema": map[string]any{
					"type": "string",
				},
			},
		},
	}
	params := extractParameters(opData)
	if len(params) != 2 {
		t.Fatalf("extractParameters() returned %d params, want 2", len(params))
	}
	if params[0].Name != "page" || params[0].In != "query" || params[0].Required != false || params[0].Type != "integer" {
		t.Errorf("params[0] = %+v, unexpected", params[0])
	}
	if params[1].Name != "id" || params[1].In != "path" || params[1].Required != true || params[1].Type != "string" {
		t.Errorf("params[1] = %+v, unexpected", params[1])
	}
}

func TestExtractParameters_SkipsNonMapEntries(t *testing.T) {
	t.Parallel()
	opData := map[string]any{
		"parameters": []any{
			"not a map",
			42,
			map[string]any{
				"name": "valid",
				"in":   "query",
			},
		},
	}
	params := extractParameters(opData)
	if len(params) != 1 {
		t.Fatalf("extractParameters() returned %d params, want 1", len(params))
	}
	if params[0].Name != "valid" {
		t.Errorf("params[0].Name = %q, want %q", params[0].Name, "valid")
	}
}

// --- extractParamType ---

func TestExtractParamType_NoSchema(t *testing.T) {
	t.Parallel()
	p := map[string]any{"name": "test"}
	got := extractParamType(p)
	if got != "string" {
		t.Errorf("extractParamType() = %q, want %q", got, "string")
	}
}

func TestExtractParamType_EmptyType(t *testing.T) {
	t.Parallel()
	p := map[string]any{
		"schema": map[string]any{},
	}
	got := extractParamType(p)
	if got != "string" {
		t.Errorf("extractParamType() = %q, want %q", got, "string")
	}
}

func TestExtractParamType_SimpleType(t *testing.T) {
	t.Parallel()
	p := map[string]any{
		"schema": map[string]any{"type": "integer"},
	}
	got := extractParamType(p)
	if got != "integer" {
		t.Errorf("extractParamType() = %q, want %q", got, "integer")
	}
}

func TestExtractParamType_WithFormat(t *testing.T) {
	t.Parallel()
	p := map[string]any{
		"schema": map[string]any{"type": "integer", "format": "int64"},
	}
	got := extractParamType(p)
	if got != "integer(int64)" {
		t.Errorf("extractParamType() = %q, want %q", got, "integer(int64)")
	}
}

func TestExtractParamType_ArrayWithItems(t *testing.T) {
	t.Parallel()
	p := map[string]any{
		"schema": map[string]any{
			"type":  "array",
			"items": map[string]any{"type": "string"},
		},
	}
	got := extractParamType(p)
	if got != "array[string]" {
		t.Errorf("extractParamType() = %q, want %q", got, "array[string]")
	}
}

func TestExtractParamType_ArrayWithoutItems(t *testing.T) {
	t.Parallel()
	p := map[string]any{
		"schema": map[string]any{"type": "array"},
	}
	got := extractParamType(p)
	if got != "array" {
		t.Errorf("extractParamType() = %q, want %q", got, "array")
	}
}

func TestExtractParamType_ArrayItemsNoType(t *testing.T) {
	t.Parallel()
	p := map[string]any{
		"schema": map[string]any{
			"type":  "array",
			"items": map[string]any{},
		},
	}
	got := extractParamType(p)
	if got != "array" {
		t.Errorf("extractParamType() = %q, want %q", got, "array")
	}
}

// --- extractScope ---

func TestExtractScope_NoSecurity(t *testing.T) {
	t.Parallel()
	opData := map[string]any{}
	got := extractScope(opData, nil, "")
	if got != "" {
		t.Errorf("extractScope() = %q, want empty", got)
	}
}

func TestExtractScope_OAuth2WithScope(t *testing.T) {
	t.Parallel()
	opData := map[string]any{
		"security": []any{
			map[string]any{
				"OAuth2": []any{"read:accounts"},
			},
		},
	}
	got := extractScope(opData, nil, "")
	if got != "read:accounts" {
		t.Errorf("extractScope() = %q, want %q", got, "read:accounts")
	}
}

func TestExtractScope_NonOAuth2First(t *testing.T) {
	t.Parallel()
	// First entry has no OAuth2 key; second does.
	opData := map[string]any{
		"security": []any{
			map[string]any{
				"BasicAuth": []any{},
			},
			map[string]any{
				"OAuth2": []any{"write:data"},
			},
		},
	}
	got := extractScope(opData, nil, "")
	if got != "write:data" {
		t.Errorf("extractScope() = %q, want %q", got, "write:data")
	}
}

func TestExtractScope_OAuth2EmptyScopes(t *testing.T) {
	t.Parallel()
	opData := map[string]any{
		"security": []any{
			map[string]any{
				"OAuth2": []any{},
			},
		},
	}
	got := extractScope(opData, nil, "")
	if got != "" {
		t.Errorf("extractScope() = %q, want empty", got)
	}
}

func TestExtractScope_SecurityEntryNotMap(t *testing.T) {
	t.Parallel()
	opData := map[string]any{
		"security": []any{
			"not a map",
		},
	}
	got := extractScope(opData, nil, "")
	if got != "" {
		t.Errorf("extractScope() = %q, want empty", got)
	}
}

// --- hasRequestBody ---

func TestHasRequestBody_Present(t *testing.T) {
	t.Parallel()
	opData := map[string]any{
		"requestBody": map[string]any{},
	}
	if !hasRequestBody(opData) {
		t.Error("hasRequestBody() = false, want true")
	}
}

func TestHasRequestBody_Absent(t *testing.T) {
	t.Parallel()
	opData := map[string]any{}
	if hasRequestBody(opData) {
		t.Error("hasRequestBody() = true, want false")
	}
}

// --- getString ---

func TestGetString_Exists(t *testing.T) {
	t.Parallel()
	m := map[string]any{"key": "value"}
	if got := getString(m, "key"); got != "value" {
		t.Errorf("getString() = %q, want %q", got, "value")
	}
}

func TestGetString_MissingKey(t *testing.T) {
	t.Parallel()
	m := map[string]any{"key": "value"}
	if got := getString(m, "missing"); got != "" {
		t.Errorf("getString() = %q, want empty", got)
	}
}

func TestGetString_NonStringValue(t *testing.T) {
	t.Parallel()
	m := map[string]any{"key": 42}
	if got := getString(m, "key"); got != "" {
		t.Errorf("getString() = %q, want empty for non-string value", got)
	}
}

// --- getBool ---

func TestGetBool_True(t *testing.T) {
	t.Parallel()
	m := map[string]any{"flag": true}
	if got := getBool(m, "flag"); !got {
		t.Error("getBool() = false, want true")
	}
}

func TestGetBool_False(t *testing.T) {
	t.Parallel()
	m := map[string]any{"flag": false}
	if got := getBool(m, "flag"); got {
		t.Error("getBool() = true, want false")
	}
}

func TestGetBool_MissingKey(t *testing.T) {
	t.Parallel()
	m := map[string]any{}
	if got := getBool(m, "flag"); got {
		t.Error("getBool() = true for missing key, want false")
	}
}

func TestGetBool_NonBoolValue(t *testing.T) {
	t.Parallel()
	m := map[string]any{"flag": "true"}
	if got := getBool(m, "flag"); got {
		t.Error("getBool() = true for string value, want false")
	}
}

// --- cleanDescription ---

func TestCleanDescription_StripHTMLTags(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"paragraph tags", "<p>Hello</p>", "Hello"},
		{"bold tags", "<b>bold</b> text", "bold text"},
		{"self-closing", "line<br/>break", "linebreak"},
		{"nested tags", "<div><span>inner</span></div>", "inner"},
		{"no tags", "plain text", "plain text"},
		{"empty string", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := cleanDescription(tt.input)
			if got != tt.want {
				t.Errorf("cleanDescription(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestCleanDescription_RemovesBlankLines(t *testing.T) {
	t.Parallel()
	input := "line1\n\n\nline2\n   \nline3"
	got := cleanDescription(input)
	want := "line1\nline2\nline3"
	if got != want {
		t.Errorf("cleanDescription(%q) = %q, want %q", input, got, want)
	}
}

func TestCleanDescription_TrimsWhitespace(t *testing.T) {
	t.Parallel()
	input := "  leading\n  trailing  \n  both  "
	got := cleanDescription(input)
	want := "leading\ntrailing\nboth"
	if got != want {
		t.Errorf("cleanDescription(%q) = %q, want %q", input, got, want)
	}
}

func TestCleanDescription_CombinedHTMLAndBlankLines(t *testing.T) {
	t.Parallel()
	input := "<p>Returns the <b>office</b> details.</p>\n\nWith extra info."
	got := cleanDescription(input)
	want := "Returns the office details.\nWith extra info."
	if got != want {
		t.Errorf("cleanDescription(%q) = %q, want %q", input, got, want)
	}
}

// ---------------------------------------------------------------------------
// Invoice + path-item parameter merge + requestBody $ref tests
// ---------------------------------------------------------------------------

const invoiceSpecYAML = `
openapi: 3.1.0
info:
  title: Invoice API
  version: 1.0.0
servers:
  - url: /api/v3
paths:
  /billings:
    get:
      operationId: get-billings
      summary: Get billings
      parameters:
        - schema:
            type: integer
            minimum: 1
          in: query
          name: page
        - schema:
            type: string
          in: query
          name: q
      security:
        - AccessToken:
            - mfc/invoice/data.read
  /invoice_template_billings:
    post:
      operationId: post-invoice-template-billings
      summary: Create new invoice template billing
      requestBody:
        $ref: '#/components/requestBodies/BillingNewTemplateCreateRequest'
      security:
        - AccessToken:
            - mfc/invoice/data.write
  /partners/{partner_id}/departments/{department_id}:
    parameters:
      - schema:
          type: string
        name: partner_id
        in: path
        required: true
      - schema:
          type: string
        name: department_id
        in: path
        required: true
    get:
      operationId: get-partner-department
      summary: Get a department
      security:
        - AccessToken:
            - mfc/invoice/data.read
components:
  requestBodies:
    BillingNewTemplateCreateRequest:
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/BillingNewTemplate'
  schemas:
    BillingNewTemplate:
      type: object
`

func TestNewInvoice_ListsInvoiceResources(t *testing.T) {
	t.Parallel()
	s, err := NewInvoice([]byte(invoiceSpecYAML))
	if err != nil {
		t.Fatalf("NewInvoice() error: %v", err)
	}
	got := s.ListResources()
	want := []string{"invoice-departments", "invoice-items", "invoice-partners", "invoices"}
	if len(got) != len(want) {
		t.Fatalf("ListResources() = %v, want %v", got, want)
	}
	for i, name := range want {
		if got[i] != name {
			t.Errorf("ListResources()[%d] = %q, want %q", i, got[i], name)
		}
	}
}

func TestSchema_Independent_Accounting_And_Invoice(t *testing.T) {
	t.Parallel()
	a, err := NewAccounting([]byte(testSpecYAML))
	if err != nil {
		t.Fatalf("NewAccounting error: %v", err)
	}
	b, err := NewInvoice([]byte(invoiceSpecYAML))
	if err != nil {
		t.Fatalf("NewInvoice error: %v", err)
	}
	accounting := a.ListResources()
	invoice := b.ListResources()

	for _, r := range accounting {
		if strings.HasPrefix(r, "invoice") {
			t.Errorf("accounting schema unexpectedly contains %q", r)
		}
	}
	for _, r := range invoice {
		if !strings.HasPrefix(r, "invoice") {
			t.Errorf("invoice schema unexpectedly contains %q", r)
		}
	}
}

func TestDescribe_InvoicesShowsCreatePathAndScope(t *testing.T) {
	t.Parallel()
	s, err := NewInvoice([]byte(invoiceSpecYAML))
	if err != nil {
		t.Fatalf("NewInvoice error: %v", err)
	}
	info, err := s.Describe("invoices")
	if err != nil {
		t.Fatalf("Describe error: %v", err)
	}
	var foundCreate bool
	for _, op := range info.Operations {
		if op.Path == "/invoice_template_billings" && op.Method == "POST" {
			foundCreate = true
			if op.RequiredScope != "mfc/invoice/data.write" {
				t.Errorf("RequiredScope = %q, want mfc/invoice/data.write", op.RequiredScope)
			}
			if op.RequestBodySchemaRef != "BillingNewTemplate" {
				t.Errorf("RequestBodySchemaRef = %q, want BillingNewTemplate", op.RequestBodySchemaRef)
			}
		}
	}
	if !foundCreate {
		t.Error("did not find POST /invoice_template_billings in describe output")
	}
}

func TestDescribe_InvoiceDepartments_PathParametersMerged(t *testing.T) {
	t.Parallel()
	s, err := NewInvoice([]byte(invoiceSpecYAML))
	if err != nil {
		t.Fatalf("NewInvoice error: %v", err)
	}
	info, err := s.Describe("invoice-departments")
	if err != nil {
		t.Fatalf("Describe error: %v", err)
	}
	// Find the get operation on the nested path and verify both
	// path parameters appear after the path-level merge.
	var op *OperationInfo
	for i := range info.Operations {
		if info.Operations[i].Path == "/partners/{partner_id}/departments/{department_id}" && info.Operations[i].Method == "GET" {
			op = &info.Operations[i]
			break
		}
	}
	if op == nil {
		t.Fatal("did not find nested department GET operation")
	}
	want := map[string]bool{"partner_id": false, "department_id": false}
	for _, p := range op.Parameters {
		if p.In != "path" {
			continue
		}
		if _, ok := want[p.Name]; ok {
			want[p.Name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("path parameter %q not found after merge; got: %+v", name, op.Parameters)
		}
	}
}

func TestExtractScope_AccessTokenKey(t *testing.T) {
	t.Parallel()
	op := map[string]any{
		"security": []any{
			map[string]any{
				"AccessToken": []any{"mfc/invoice/data.write"},
			},
		},
	}
	got := extractScope(op, nil, "")
	if got != "mfc/invoice/data.write" {
		t.Errorf("extractScope = %q, want mfc/invoice/data.write", got)
	}
}

func TestExtractScope_FallsBackToTopLevel(t *testing.T) {
	t.Parallel()
	op := map[string]any{} // no operation-level security
	spec := map[string]any{
		"security": []any{
			map[string]any{
				"AccessToken": []any{"mfc/invoice/data.read", "mfc/invoice/data.write"},
			},
		},
	}
	got := extractScope(op, spec, "GET")
	if got != "mfc/invoice/data.read" {
		t.Errorf("extractScope = %q, want top-level fallback mfc/invoice/data.read", got)
	}
}

func TestExtractScope_OperationOverridesTopLevel(t *testing.T) {
	t.Parallel()
	op := map[string]any{
		"security": []any{
			map[string]any{"AccessToken": []any{"override.scope"}},
		},
	}
	spec := map[string]any{
		"security": []any{
			map[string]any{"AccessToken": []any{"top-level.scope"}},
		},
	}
	got := extractScope(op, spec, "GET")
	if got != "override.scope" {
		t.Errorf("extractScope = %q, operation should override", got)
	}
}

func TestExtractScope_OperationEmptySecurityOptsOut(t *testing.T) {
	t.Parallel()
	op := map[string]any{"security": []any{}}
	spec := map[string]any{
		"security": []any{
			map[string]any{"AccessToken": []any{"top-level.scope"}},
		},
	}
	if got := extractScope(op, spec, "GET"); got != "" {
		t.Errorf("explicit empty security should opt out, got %q", got)
	}
}

func TestExtractScope_GETPrefersReadOverWrite(t *testing.T) {
	t.Parallel()
	// Mirrors the invoice spec global security: write listed first.
	spec := map[string]any{
		"security": []any{
			map[string]any{"AccessToken": []any{"mfc/invoice/data.write", "mfc/invoice/data.read"}},
		},
	}
	op := map[string]any{} // no operation-level security
	if got := extractScope(op, spec, "GET"); got != "mfc/invoice/data.read" {
		t.Errorf("GET should prefer .read scope, got %q", got)
	}
}

func TestExtractScope_POSTPrefersWriteOverRead(t *testing.T) {
	t.Parallel()
	spec := map[string]any{
		"security": []any{
			map[string]any{"AccessToken": []any{"mfc/invoice/data.read", "mfc/invoice/data.write"}},
		},
	}
	op := map[string]any{}
	if got := extractScope(op, spec, "POST"); got != "mfc/invoice/data.write" {
		t.Errorf("POST should prefer .write scope, got %q", got)
	}
}

func TestExtractScope_FallsBackToFirstWhenNoSuffixMatches(t *testing.T) {
	t.Parallel()
	op := map[string]any{
		"security": []any{
			map[string]any{"OAuth2": []any{"custom-scope"}},
		},
	}
	if got := extractScope(op, nil, "GET"); got != "custom-scope" {
		t.Errorf("got %q, want fallback to first scope", got)
	}
}

func TestMergeParameters_OperationOverridesPathLevel(t *testing.T) {
	t.Parallel()
	pathLevel := []ParameterInfo{
		{Name: "id", In: "path", Required: true, Type: "string"},
	}
	opLevel := []ParameterInfo{
		{Name: "id", In: "path", Required: true, Type: "integer"},
	}
	merged := mergeParameters(pathLevel, opLevel)
	if len(merged) != 1 {
		t.Fatalf("merged length = %d, want 1", len(merged))
	}
	if merged[0].Type != "integer" {
		t.Errorf("operation override lost: type = %q, want integer", merged[0].Type)
	}
}
