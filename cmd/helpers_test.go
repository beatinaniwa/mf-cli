package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"strings"
	"testing"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/beatinaniwa/mf-cli/internal/model"
)

func TestReadJSONInputFrom_DirectJSON(t *testing.T) {
	got, err := readJSONInputFrom(nil, `{"a":1}`)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"a":1}` {
		t.Errorf("got %s", got)
	}
}

func TestReadJSONInputFrom_StdinSentinel(t *testing.T) {
	got, err := readJSONInputFrom(strings.NewReader(`{"b":2}`), "-")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"b":2}` {
		t.Errorf("got %s", got)
	}
}

func TestReadAndUnmarshalJSONUseNumber_PreservesPrecision(t *testing.T) {
	type item struct {
		Price json.Number `json:"price"`
	}
	var v item
	err := readAndUnmarshalJSONUseNumber(nil, `{"price":10000.25}`, &v)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if string(v.Price) != "10000.25" {
		t.Errorf("price = %q, want 10000.25", v.Price)
	}
}

func TestReadAndUnmarshalJSONUseNumber_InvalidJSON(t *testing.T) {
	var v map[string]any
	err := readAndUnmarshalJSONUseNumber(nil, `{nope`, &v)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestReadAndUnmarshalJSONUseNumber_RejectsTrailingData(t *testing.T) {
	cases := []string{
		`{"a":1}{"b":2}`,   // concatenated objects
		`{"a":1}garbage`,   // garbage after value
		`{"a":1}]`,         // stray closing delimiter
		`{"a":1}}`,         // stray closing brace
		`{"a":1} extra`,    // text after whitespace
	}
	for _, in := range cases {
		var v map[string]any
		err := readAndUnmarshalJSONUseNumber(nil, in, &v)
		if err == nil {
			t.Errorf("expected error for trailing data in %q", in)
		}
	}
}

func TestReadAndUnmarshalJSONUseNumber_RejectsUnknownFields(t *testing.T) {
	// e.g. supplying "items" to UpdateBillingRequest must error rather
	// than be silently dropped, otherwise users think they updated
	// line items when nothing happened.
	type withTitleOnly struct {
		Title *string `json:"title,omitempty"`
	}
	var v withTitleOnly
	err := readAndUnmarshalJSONUseNumber(nil, `{"title":"x","items":[]}`, &v)
	if err == nil {
		t.Fatal("expected error for unknown field")
	}
	if !strings.Contains(err.Error(), "items") {
		t.Errorf("error should mention the unknown field, got: %v", err)
	}
}

func TestReadAndUnmarshalJSONUseNumber_AcceptsTrailingWhitespace(t *testing.T) {
	var v map[string]any
	if err := readAndUnmarshalJSONUseNumber(nil, "{\"a\":1}\n  \t", &v); err != nil {
		t.Errorf("trailing whitespace should be allowed, got: %v", err)
	}
}

func TestOutputResultTo_JSONIndent(t *testing.T) {
	var buf bytes.Buffer
	if err := outputResultTo(&buf, []byte(`{"a":1}`), "json", "", nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "\"a\": 1") {
		t.Errorf("not pretty-printed: %s", buf.String())
	}
}

func TestOutputResultTo_TableSkipsFields(t *testing.T) {
	var buf bytes.Buffer
	called := false
	renderer := func(w io.Writer, data []byte) error {
		called = true
		_, _ = w.Write([]byte("TABLE"))
		return nil
	}
	err := outputResultTo(&buf, []byte(`{"x":1}`), "table", "x", renderer)
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Error("renderer not invoked")
	}
	if buf.String() != "TABLE" {
		t.Errorf("buf = %q", buf.String())
	}
}

func TestFormatInvoiceAPIError_InsufficientScopeCode(t *testing.T) {
	apiErr := &api.APIError{
		StatusCode: 403,
		Errors:     []model.ErrorDetail{{Code: "insufficient_scope", Message: "missing scope"}},
	}
	msg, ok := formatInvoiceAPIError(apiErr)
	if !ok {
		t.Fatal("expected replacement")
	}
	if !strings.Contains(msg, "mf auth login --scopes all") {
		t.Errorf("msg = %q", msg)
	}
}

func TestFormatInvoiceAPIError_RawResponseInsufficientScope(t *testing.T) {
	apiErr := &api.APIError{
		StatusCode:  403,
		RawResponse: `{"error":"insufficient_scope"}`,
	}
	if _, ok := formatInvoiceAPIError(apiErr); !ok {
		t.Error("expected replacement from raw response")
	}
}

func TestFormatInvoiceAPIError_GenericForbiddenNotReplaced(t *testing.T) {
	apiErr := &api.APIError{
		StatusCode: 403,
		Errors:     []model.ErrorDetail{{Code: "forbidden", Message: "permission denied"}},
	}
	if _, ok := formatInvoiceAPIError(apiErr); ok {
		t.Error("generic 403 should not be replaced")
	}
}

func TestFormatInvoiceAPIError_NotAnAPIError(t *testing.T) {
	if _, ok := formatInvoiceAPIError(errors.New("plain")); ok {
		t.Error("non-APIError should not be replaced")
	}
}

// fakeBuilder satisfies DryRunBuilder for testing handleDryRunTo.
type fakeBuilder struct {
	gotMethod string
	gotPath   string
	gotBody   any
}

func (f *fakeBuilder) BuildRequest(method, path string, _ url.Values, body any) (*api.DryRunOutput, error) {
	f.gotMethod = method
	f.gotPath = path
	f.gotBody = body
	return &api.DryRunOutput{Method: method, URL: "https://test" + path}, nil
}

func TestHandleDryRunTo_WritesJSON(t *testing.T) {
	var buf bytes.Buffer
	b := &fakeBuilder{}
	if err := handleDryRunTo(&buf, b, "POST", "/api/v3/invoice_template_billings", map[string]string{"x": "y"}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, `"method": "POST"`) {
		t.Errorf("missing method: %s", out)
	}
	if b.gotMethod != "POST" || b.gotPath != "/api/v3/invoice_template_billings" {
		t.Errorf("builder not called correctly: %+v", b)
	}
}
