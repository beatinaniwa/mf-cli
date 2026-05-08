package cmd

import (
	"testing"
)

func TestRunInvoiceDepartmentsList_RequiresPartnerID(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{}, nil, readScopes(), "")
	if err := runInvoiceDepartmentsList(deps, invoiceDepartmentsListOptions{}); err == nil {
		t.Error("expected --partner-id required error")
	}
}

func TestRunInvoiceDepartmentsList_HappyPath(t *testing.T) {
	client := &fakeInvoiceClient{listResp: []byte(`{"data":[]}`)}
	deps, _, _ := invoiceTestDeps(client, nil, readScopes(), "")
	opts := invoiceDepartmentsListOptions{
		invoiceCommonOptions: invoiceCommonOptions{Format: "json"},
		PartnerID:            "p1",
	}
	if err := runInvoiceDepartmentsList(deps, opts); err != nil {
		t.Fatalf("err = %v", err)
	}
	if client.gotPartnerID != "p1" {
		t.Errorf("partner id = %q", client.gotPartnerID)
	}
}

func TestRunInvoiceDepartmentsGet_RequiresBoth(t *testing.T) {
	deps, _, _ := invoiceTestDeps(&fakeInvoiceClient{}, nil, readScopes(), "")
	if err := runInvoiceDepartmentsGet(deps, invoiceDepartmentsGetOptions{DepartmentID: "d"}); err == nil {
		t.Error("expected partner_id required error")
	}
	if err := runInvoiceDepartmentsGet(deps, invoiceDepartmentsGetOptions{PartnerID: "p"}); err == nil {
		t.Error("expected department_id required error")
	}
}
