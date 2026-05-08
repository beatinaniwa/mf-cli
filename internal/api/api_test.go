package api

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/beatinaniwa/mf-cli/internal/config"
	"github.com/beatinaniwa/mf-cli/internal/model"
)

// ---------------------------------------------------------------------------
// APIError.Error()
// ---------------------------------------------------------------------------

func TestAPIError_Error_WithErrors(t *testing.T) {
	tests := []struct {
		name    string
		apiErr  APIError
		wantSub string
	}{
		{
			name: "single error detail",
			apiErr: APIError{
				StatusCode: 400,
				Errors: []model.ErrorDetail{
					{Code: "invalid_param", Message: "name is required"},
				},
			},
			wantSub: "API error 400: [invalid_param] name is required",
		},
		{
			name: "multiple error details",
			apiErr: APIError{
				StatusCode: 422,
				Errors: []model.ErrorDetail{
					{Code: "invalid", Message: "field A"},
					{Code: "missing", Message: "field B"},
				},
			},
			wantSub: "API error 422: [invalid] field A; [missing] field B",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.apiErr.Error()
			if got != tt.wantSub {
				t.Errorf("Error() = %q, want %q", got, tt.wantSub)
			}
		})
	}
}

func TestAPIError_Error_WithErrorsAndOperation(t *testing.T) {
	apiErr := &APIError{
		StatusCode: 429,
		Operation:  "rate limited (429)",
		Errors: []model.ErrorDetail{
			{Code: "rate_limit", Message: "too many requests"},
		},
	}

	got := apiErr.Error()
	want := "API error 429 (rate limited (429)): [rate_limit] too many requests"
	if got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestAPIError_Error_RawResponseOnly(t *testing.T) {
	apiErr := &APIError{
		StatusCode:  500,
		RawResponse: "Internal Server Error",
	}

	got := apiErr.Error()
	want := "API error 500: Internal Server Error"
	if got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestAPIError_Error_StatusCodeOnly(t *testing.T) {
	apiErr := &APIError{
		StatusCode: 503,
	}

	got := apiErr.Error()
	want := "API error 503"
	if got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestAPIError_Error_OperationWithoutErrors(t *testing.T) {
	// When there are no Errors but Operation is set, the code falls through
	// to RawResponse / bare status code paths (Operation is only used when Errors exist).
	apiErr := &APIError{
		StatusCode:  404,
		Operation:   "get account",
		RawResponse: "not found",
	}

	got := apiErr.Error()
	// Operation is ignored when Errors slice is empty.
	want := "API error 404: not found"
	if got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

// ---------------------------------------------------------------------------
// ParseErrorResponse
// ---------------------------------------------------------------------------

func TestParseErrorResponse_ValidJSON(t *testing.T) {
	body := []byte(`{"errors":[{"code":"not_found","message":"resource not found"}]}`)
	apiErr := ParseErrorResponse(404, body)

	if apiErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", apiErr.StatusCode)
	}
	if len(apiErr.Errors) != 1 {
		t.Fatalf("len(Errors) = %d, want 1", len(apiErr.Errors))
	}
	if apiErr.Errors[0].Code != "not_found" {
		t.Errorf("Errors[0].Code = %q, want %q", apiErr.Errors[0].Code, "not_found")
	}
	if apiErr.Errors[0].Message != "resource not found" {
		t.Errorf("Errors[0].Message = %q, want %q", apiErr.Errors[0].Message, "resource not found")
	}
	if apiErr.RawResponse != "" {
		t.Errorf("RawResponse should be empty when errors are parsed, got %q", apiErr.RawResponse)
	}
}

func TestParseErrorResponse_MultipleErrors(t *testing.T) {
	body := []byte(`{"errors":[{"code":"a","message":"msg a"},{"code":"b","message":"msg b"}]}`)
	apiErr := ParseErrorResponse(422, body)

	if len(apiErr.Errors) != 2 {
		t.Fatalf("len(Errors) = %d, want 2", len(apiErr.Errors))
	}
	if apiErr.Errors[1].Code != "b" {
		t.Errorf("Errors[1].Code = %q, want %q", apiErr.Errors[1].Code, "b")
	}
}

func TestParseErrorResponse_InvalidJSON(t *testing.T) {
	body := []byte(`this is not json`)
	apiErr := ParseErrorResponse(500, body)

	if apiErr.StatusCode != 500 {
		t.Errorf("StatusCode = %d, want 500", apiErr.StatusCode)
	}
	if len(apiErr.Errors) != 0 {
		t.Errorf("len(Errors) = %d, want 0", len(apiErr.Errors))
	}
	if apiErr.RawResponse != "this is not json" {
		t.Errorf("RawResponse = %q, want %q", apiErr.RawResponse, "this is not json")
	}
}

func TestParseErrorResponse_EmptyErrorsArray(t *testing.T) {
	// Valid JSON but empty errors array falls through to RawResponse.
	body := []byte(`{"errors":[]}`)
	apiErr := ParseErrorResponse(400, body)

	if len(apiErr.Errors) != 0 {
		t.Errorf("len(Errors) = %d, want 0", len(apiErr.Errors))
	}
	if apiErr.RawResponse != `{"errors":[]}` {
		t.Errorf("RawResponse = %q, want %q", apiErr.RawResponse, `{"errors":[]}`)
	}
}

func TestParseErrorResponse_EmptyBody(t *testing.T) {
	apiErr := ParseErrorResponse(502, []byte(""))

	if apiErr.StatusCode != 502 {
		t.Errorf("StatusCode = %d, want 502", apiErr.StatusCode)
	}
	if apiErr.RawResponse != "" {
		t.Errorf("RawResponse = %q, want empty", apiErr.RawResponse)
	}
}

// ---------------------------------------------------------------------------
// FilterFields
// ---------------------------------------------------------------------------

func TestFilterFields_EmptyFields(t *testing.T) {
	data := []byte(`{"id":1,"name":"test"}`)
	result, err := FilterFields(data, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(result) != string(data) {
		t.Errorf("result = %s, want %s", result, data)
	}
}

func TestFilterFields_SingleField(t *testing.T) {
	data := []byte(`{"id":1,"name":"test","extra":"value"}`)
	result, err := FilterFields(data, "name")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	if _, ok := got["name"]; !ok {
		t.Error("expected 'name' field in result")
	}
	if _, ok := got["id"]; ok {
		t.Error("unexpected 'id' field in result")
	}
	if _, ok := got["extra"]; ok {
		t.Error("unexpected 'extra' field in result")
	}
}

func TestFilterFields_MultipleFields(t *testing.T) {
	data := []byte(`{"id":1,"name":"test","extra":"value"}`)
	result, err := FilterFields(data, "id,name")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 fields, got %d", len(got))
	}
	if _, ok := got["id"]; !ok {
		t.Error("expected 'id' in result")
	}
	if _, ok := got["name"]; !ok {
		t.Error("expected 'name' in result")
	}
}

func TestFilterFields_NestedFields(t *testing.T) {
	data := []byte(`{"account":{"id":1,"name":"checking","balance":1000},"meta":"info"}`)
	result, err := FilterFields(data, "account.id,account.name")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}

	acct, ok := got["account"].(map[string]any)
	if !ok {
		t.Fatal("expected 'account' to be an object")
	}
	if _, ok := acct["id"]; !ok {
		t.Error("expected 'account.id' in result")
	}
	if _, ok := acct["name"]; !ok {
		t.Error("expected 'account.name' in result")
	}
	if _, ok := acct["balance"]; ok {
		t.Error("unexpected 'account.balance' in result")
	}
	if _, ok := got["meta"]; ok {
		t.Error("unexpected 'meta' in result")
	}
}

func TestFilterFields_ArrayFiltering(t *testing.T) {
	data := []byte(`[{"id":1,"name":"a","extra":"x"},{"id":2,"name":"b","extra":"y"}]`)
	result, err := FilterFields(data, "id,name")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got []map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(got))
	}
	for i, item := range got {
		if _, ok := item["id"]; !ok {
			t.Errorf("element %d: expected 'id'", i)
		}
		if _, ok := item["name"]; !ok {
			t.Errorf("element %d: expected 'name'", i)
		}
		if _, ok := item["extra"]; ok {
			t.Errorf("element %d: unexpected 'extra'", i)
		}
	}
}

func TestFilterFields_NestedArrayFiltering(t *testing.T) {
	data := []byte(`{"accounts":[{"id":1,"name":"a","extra":"x"},{"id":2,"name":"b","extra":"y"}]}`)
	result, err := FilterFields(data, "accounts.id,accounts.name")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	arr, ok := got["accounts"].([]any)
	if !ok {
		t.Fatal("expected 'accounts' to be an array")
	}
	if len(arr) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(arr))
	}
	for i, elem := range arr {
		item, ok := elem.(map[string]any)
		if !ok {
			t.Fatalf("element %d is not an object", i)
		}
		if _, ok := item["id"]; !ok {
			t.Errorf("element %d: expected 'id'", i)
		}
		if _, ok := item["name"]; !ok {
			t.Errorf("element %d: expected 'name'", i)
		}
		if _, ok := item["extra"]; ok {
			t.Errorf("element %d: unexpected 'extra'", i)
		}
	}
}

func TestFilterFields_MissingField(t *testing.T) {
	data := []byte(`{"id":1,"name":"test"}`)
	result, err := FilterFields(data, "nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty object, got %v", got)
	}
}

func TestFilterFields_WhitespaceInFieldList(t *testing.T) {
	data := []byte(`{"id":1,"name":"test","extra":"v"}`)
	result, err := FilterFields(data, " id , name ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 fields, got %d", len(got))
	}
}

func TestFilterFields_InvalidJSON(t *testing.T) {
	_, err := FilterFields([]byte(`not json`), "id")
	if err == nil {
		t.Error("expected error for invalid JSON input")
	}
}

func TestFilterFields_WholeNestedObject(t *testing.T) {
	data := []byte(`{"account":{"id":1,"name":"a"},"other":"b"}`)
	result, err := FilterFields(data, "account")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	if _, ok := got["account"]; !ok {
		t.Error("expected 'account' in result")
	}
	if _, ok := got["other"]; ok {
		t.Error("unexpected 'other' in result")
	}
	acct := got["account"].(map[string]any)
	if _, ok := acct["id"]; !ok {
		t.Error("expected 'account.id' preserved when selecting whole object")
	}
}

func TestFilterFields_ScalarRootValue(t *testing.T) {
	// Filtering a scalar JSON value with paths returns null.
	data := []byte(`"hello"`)
	result, err := FilterFields(data, "id")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(result) != "null" {
		t.Errorf("result = %s, want null", result)
	}
}

// ---------------------------------------------------------------------------
// BuildRequest (dry-run)
// ---------------------------------------------------------------------------

func TestBuildRequest_BasicGET(t *testing.T) {
	cfg := &config.Config{BaseURL: "https://api.example.com"}
	client := NewClient(cfg, false)

	out, err := client.BuildRequest("GET", "/v1/accounts", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Method != "GET" {
		t.Errorf("Method = %q, want %q", out.Method, "GET")
	}
	if out.URL != "https://api.example.com/v1/accounts" {
		t.Errorf("URL = %q, want %q", out.URL, "https://api.example.com/v1/accounts")
	}
	if out.Body != nil {
		t.Errorf("Body should be nil for GET, got %s", string(out.Body))
	}
}

func TestBuildRequest_WithQueryParams(t *testing.T) {
	cfg := &config.Config{BaseURL: "https://api.example.com"}
	client := NewClient(cfg, false)

	q := url.Values{}
	q.Set("page", "2")
	q.Set("per_page", "10")

	out, err := client.BuildRequest("GET", "/v1/accounts", q, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	parsedURL, err := url.Parse(out.URL)
	if err != nil {
		t.Fatalf("cannot parse URL: %v", err)
	}
	if parsedURL.Query().Get("page") != "2" {
		t.Errorf("query param 'page' = %q, want %q", parsedURL.Query().Get("page"), "2")
	}
	if parsedURL.Query().Get("per_page") != "10" {
		t.Errorf("query param 'per_page' = %q, want %q", parsedURL.Query().Get("per_page"), "10")
	}
}

func TestBuildRequest_WithBody(t *testing.T) {
	cfg := &config.Config{BaseURL: "https://api.example.com"}
	client := NewClient(cfg, false)

	body := map[string]any{
		"name":  "Test Account",
		"value": 42,
	}

	out, err := client.BuildRequest("POST", "/v1/accounts", nil, body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Method != "POST" {
		t.Errorf("Method = %q, want %q", out.Method, "POST")
	}
	if out.Body == nil {
		t.Fatal("Body should not be nil for POST with body")
	}

	var parsedBody map[string]any
	if err := json.Unmarshal(out.Body, &parsedBody); err != nil {
		t.Fatalf("cannot unmarshal Body: %v", err)
	}
	if parsedBody["name"] != "Test Account" {
		t.Errorf("body.name = %v, want %q", parsedBody["name"], "Test Account")
	}
	if parsedBody["value"] != float64(42) {
		t.Errorf("body.value = %v, want 42", parsedBody["value"])
	}
}

func TestBuildRequest_BodyWithFileDataTruncated(t *testing.T) {
	cfg := &config.Config{BaseURL: "https://api.example.com"}
	client := NewClient(cfg, false)

	longData := strings.Repeat("A", 200)
	body := map[string]any{
		"name":      "receipt.pdf",
		"file_data": longData,
	}

	out, err := client.BuildRequest("POST", "/v1/receipts", nil, body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsedBody map[string]any
	if err := json.Unmarshal(out.Body, &parsedBody); err != nil {
		t.Fatalf("cannot unmarshal Body: %v", err)
	}

	fileData, ok := parsedBody["file_data"].(string)
	if !ok {
		t.Fatal("expected file_data to be a string")
	}
	if !strings.HasSuffix(fileData, "...(truncated)") {
		t.Errorf("file_data should be truncated, got %q", fileData)
	}
	// 64 chars prefix + "...(truncated)"
	expectedLen := 64 + len("...(truncated)")
	if len(fileData) != expectedLen {
		t.Errorf("file_data len = %d, want %d", len(fileData), expectedLen)
	}
}

func TestBuildRequest_URLParsing(t *testing.T) {
	cfg := &config.Config{BaseURL: "https://api.example.com"}
	client := NewClient(cfg, false)

	out, err := client.BuildRequest("PUT", "/v1/accounts/abc-123", nil, map[string]string{"name": "updated"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.URL != "https://api.example.com/v1/accounts/abc-123" {
		t.Errorf("URL = %q, want %q", out.URL, "https://api.example.com/v1/accounts/abc-123")
	}
}

// ---------------------------------------------------------------------------
// truncateFileData
// ---------------------------------------------------------------------------

func TestTruncateFileData_NoFileDataKey(t *testing.T) {
	data := []byte(`{"name":"test","value":123}`)
	result := truncateFileData(data)
	if string(result) != string(data) {
		t.Errorf("result = %s, want %s (unchanged)", result, data)
	}
}

func TestTruncateFileData_ShortFileData(t *testing.T) {
	data := []byte(`{"file_data":"short"}`)
	result := truncateFileData(data)

	var got map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	if got["file_data"] != "short" {
		t.Errorf("file_data = %v, want %q (should not be truncated)", got["file_data"], "short")
	}
}

func TestTruncateFileData_ExactlyAtThreshold(t *testing.T) {
	// 64 characters exactly should NOT be truncated (only > 64).
	exact64 := strings.Repeat("X", 64)
	data, _ := json.Marshal(map[string]string{"file_data": exact64})
	result := truncateFileData(data)

	var got map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	if got["file_data"] != exact64 {
		t.Errorf("file_data of exactly 64 chars should not be truncated")
	}
}

func TestTruncateFileData_LongFileData(t *testing.T) {
	longData := strings.Repeat("B", 200)
	data, _ := json.Marshal(map[string]string{"file_data": longData})
	result := truncateFileData(data)

	var got map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	fileData := got["file_data"].(string)
	if !strings.HasSuffix(fileData, "...(truncated)") {
		t.Errorf("file_data should end with '...(truncated)', got %q", fileData)
	}
	if len(fileData) != 64+len("...(truncated)") {
		t.Errorf("truncated file_data len = %d, want %d", len(fileData), 64+len("...(truncated)"))
	}
}

func TestTruncateFileData_NestedFileData(t *testing.T) {
	data := []byte(`{"receipt":{"file_data":"` + strings.Repeat("C", 100) + `","name":"test.pdf"}}`)
	result := truncateFileData(data)

	var got map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	receipt := got["receipt"].(map[string]any)
	fileData := receipt["file_data"].(string)
	if !strings.HasSuffix(fileData, "...(truncated)") {
		t.Errorf("nested file_data should be truncated, got %q", fileData)
	}
	if receipt["name"] != "test.pdf" {
		t.Errorf("other fields should be preserved, name = %v", receipt["name"])
	}
}

func TestTruncateFileData_ArrayWithFileData(t *testing.T) {
	long := strings.Repeat("D", 100)
	data := []byte(`[{"file_data":"` + long + `"},{"file_data":"short"}]`)
	result := truncateFileData(data)

	var got []map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(got))
	}
	if !strings.HasSuffix(got[0]["file_data"].(string), "...(truncated)") {
		t.Errorf("first element file_data should be truncated")
	}
	if got[1]["file_data"] != "short" {
		t.Errorf("second element file_data should be unchanged, got %v", got[1]["file_data"])
	}
}

func TestTruncateFileData_OtherFieldsPreserved(t *testing.T) {
	long := strings.Repeat("E", 100)
	data, _ := json.Marshal(map[string]any{
		"file_data":   long,
		"name":        "doc.pdf",
		"description": "a description",
		"count":       42.0,
	})
	result := truncateFileData(data)

	var got map[string]any
	if err := json.Unmarshal(result, &got); err != nil {
		t.Fatalf("cannot unmarshal result: %v", err)
	}
	if got["name"] != "doc.pdf" {
		t.Errorf("name = %v, want %q", got["name"], "doc.pdf")
	}
	if got["description"] != "a description" {
		t.Errorf("description = %v, want %q", got["description"], "a description")
	}
	if got["count"] != 42.0 {
		t.Errorf("count = %v, want 42", got["count"])
	}
}

func TestTruncateFileData_InvalidJSON(t *testing.T) {
	// If the data contains "file_data" but is not valid JSON, return as-is.
	data := []byte(`not json but has "file_data" in it`)
	result := truncateFileData(data)
	if string(result) != string(data) {
		t.Errorf("invalid JSON should be returned unchanged")
	}
}

// ---------------------------------------------------------------------------
// NewClient
// ---------------------------------------------------------------------------

func TestNewClient_SetsBaseURL(t *testing.T) {
	cfg := &config.Config{BaseURL: "https://custom.example.com"}
	client := NewClient(cfg, true)

	if client.baseURL != "https://custom.example.com" {
		t.Errorf("baseURL = %q, want %q", client.baseURL, "https://custom.example.com")
	}
	if !client.debug {
		t.Error("debug should be true")
	}
	if client.httpClient == nil {
		t.Error("httpClient should not be nil")
	}
}

func TestParseErrorResponse_OAuthInsufficientScope(t *testing.T) {
	body := []byte(`{"error":"insufficient_scope","error_description":"need invoice scope","error_uri":"https://docs.example.test/oauth"}`)
	apiErr := ParseErrorResponse(403, body)
	if len(apiErr.Errors) != 1 {
		t.Fatalf("expected 1 error detail, got %d", len(apiErr.Errors))
	}
	if apiErr.Errors[0].Code != "insufficient_scope" {
		t.Errorf("Code = %q", apiErr.Errors[0].Code)
	}
	if !strings.Contains(apiErr.Errors[0].Message, "need invoice scope") {
		t.Errorf("Message = %q", apiErr.Errors[0].Message)
	}
	if !strings.Contains(apiErr.Errors[0].Message, "https://docs.example.test/oauth") {
		t.Errorf("Message missing error_uri: %q", apiErr.Errors[0].Message)
	}
}

func TestParseErrorResponse_OAuthErrorOnly(t *testing.T) {
	body := []byte(`{"error":"invalid_scope"}`)
	apiErr := ParseErrorResponse(403, body)
	if len(apiErr.Errors) != 1 || apiErr.Errors[0].Code != "invalid_scope" {
		t.Errorf("Errors = %+v", apiErr.Errors)
	}
}

func TestParseErrorResponse_NonOAuthBodyFallsBackToRaw(t *testing.T) {
	body := []byte(`{"unrelated":"value"}`)
	apiErr := ParseErrorResponse(500, body)
	if len(apiErr.Errors) != 0 {
		t.Errorf("Errors should be empty: %+v", apiErr.Errors)
	}
	if apiErr.RawResponse != string(body) {
		t.Errorf("RawResponse = %q", apiErr.RawResponse)
	}
}
