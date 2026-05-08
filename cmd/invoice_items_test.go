package cmd

import (
	"testing"

	"github.com/beatinaniwa/mf-cli/internal/api"
)

func TestRunInvoiceItemsList_PassesFilters(t *testing.T) {
	client := &fakeInvoiceClient{listResp: []byte(`{"data":[]}`)}
	deps, _, _ := invoiceTestDeps(client, nil, readScopes(), "")
	opts := invoiceItemsListOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		Name:                 "Consult", Code: "C-1",
	}
	if err := runInvoiceItemsList(deps, opts); err != nil {
		t.Fatalf("err = %v", err)
	}
	got := client.gotListParams.(api.ItemListParams)
	if got.Name != "Consult" || got.Code != "C-1" {
		t.Errorf("filters not propagated: %+v", got)
	}
}

func TestRunInvoiceItemsGet_BlankID(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{}, nil, readScopes(), "")
	if err := runInvoiceItemsGet(deps, invoiceItemsGetOptions{}); err == nil {
		t.Error("expected blank id error")
	}
}
