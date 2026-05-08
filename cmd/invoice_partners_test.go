package cmd

import (
	"strings"
	"testing"

	"github.com/beatinaniwa/mf-cli/internal/api"
)

func TestRunInvoicePartnersList_PassesFilters(t *testing.T) {
	client := &fakeInvoiceClient{listResp: []byte(`{"data":[]}`)}
	deps, _, _ := invoiceTestDeps(client, nil, readScopes(), "")
	opts := invoicePartnersListOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		Name:                 "Acme", Code: "A1", PartnerPic: "Tanaka",
	}
	if err := runInvoicePartnersList(deps, opts); err != nil {
		t.Fatalf("err = %v", err)
	}
	got := client.gotListParams.(api.PartnerListParams)
	if got.Name != "Acme" || got.Code != "A1" || got.PartnerPic != "Tanaka" {
		t.Errorf("filters not propagated: %+v", got)
	}
}

func TestRunInvoicePartnersGet_BlankID(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{}, nil, readScopes(), "")
	if err := runInvoicePartnersGet(deps, invoicePartnersGetOptions{}); err == nil {
		t.Error("expected error for blank id")
	}
}

func TestRunInvoicePartnersGet_HappyPath(t *testing.T) {
	client := &fakeInvoiceClient{getResp: []byte(`{"id":"p1"}`)}
	deps, stdout, _ := invoiceTestDeps(client, nil, readScopes(), "")
	opts := invoicePartnersGetOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		ID:                   "p1",
	}
	if err := runInvoicePartnersGet(deps, opts); err != nil {
		t.Fatalf("err = %v", err)
	}
	if client.gotID != "p1" {
		t.Errorf("id = %q", client.gotID)
	}
	if !strings.Contains(stdout.String(), `"id"`) {
		t.Errorf("stdout = %q", stdout.String())
	}
}
