package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetPartnerDepartments_Path(t *testing.T) {
	var seenPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[],"pagination":{"total_count":0,"total_pages":0,"per_page":100,"current_page":1}}`)
	}))
	defer srv.Close()

	c := invoiceTestClient(t, srv.URL)
	if _, err := c.GetPartnerDepartments(context.Background(), "p1", DepartmentListParams{}); err != nil {
		t.Fatalf("GetPartnerDepartments: %v", err)
	}
	if seenPath != "/api/v3/partners/p1/departments" {
		t.Errorf("path = %q", seenPath)
	}
}

func TestGetPartnerDepartments_BlankPartnerIDRejected(t *testing.T) {
	c := invoiceTestClient(t, "https://invoice.test")
	if _, err := c.GetPartnerDepartments(context.Background(), "", DepartmentListParams{}); err == nil {
		t.Fatal("expected error for blank partner_id")
	}
}

func TestGetPartnerDepartment_NestedPathEscaped(t *testing.T) {
	var seenURI string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenURI = r.RequestURI
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"d"}`)
	}))
	defer srv.Close()

	c := invoiceTestClient(t, srv.URL)
	if _, err := c.GetPartnerDepartment(context.Background(), "p/1", "d?2"); err != nil {
		t.Fatalf("GetPartnerDepartment: %v", err)
	}
	want := "/api/v3/partners/p%2F1/departments/d%3F2"
	if !strings.HasPrefix(seenURI, want) {
		t.Errorf("URI = %q, want prefix %q", seenURI, want)
	}
}

func TestGetPartnerDepartment_BlankIDsRejected(t *testing.T) {
	c := invoiceTestClient(t, "https://invoice.test")
	if _, err := c.GetPartnerDepartment(context.Background(), "p1", ""); err == nil {
		t.Fatal("expected error for blank department_id")
	}
	if _, err := c.GetPartnerDepartment(context.Background(), "", "d1"); err == nil {
		t.Fatal("expected error for blank partner_id")
	}
}
