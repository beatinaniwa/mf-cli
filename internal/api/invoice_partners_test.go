package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetPartners_Filters(t *testing.T) {
	var seen string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/partners" {
			t.Errorf("path = %q", r.URL.Path)
		}
		seen = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[],"pagination":{"total_count":0,"total_pages":0,"per_page":100,"current_page":1}}`)
	}))
	defer srv.Close()

	page := 1
	c := invoiceTestClient(t, srv.URL)
	_, err := c.GetPartners(context.Background(), PartnerListParams{
		Name: "Acme", Code: "A1", NameKana: "アクメ",
		PartnerPic: "Tanaka", OfficePic: "Sato",
		Page: &page,
	})
	if err != nil {
		t.Fatalf("GetPartners: %v", err)
	}
	for _, want := range []string{"name=Acme", "code=A1", "name_kana=", "partner_pic=Tanaka", "office_pic=Sato", "page=1"} {
		if !strings.Contains(seen, want) {
			t.Errorf("query missing %q: %s", want, seen)
		}
	}
}

func TestGetPartner_BlankIDRejected(t *testing.T) {
	c := invoiceTestClient(t, "https://invoice.test")
	if _, err := c.GetPartner(context.Background(), ""); err == nil {
		t.Fatal("expected error for blank id")
	}
}

func TestGetPartner_PathEscaped(t *testing.T) {
	var seenURI string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenURI = r.RequestURI
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"p"}`)
	}))
	defer srv.Close()

	c := invoiceTestClient(t, srv.URL)
	if _, err := c.GetPartner(context.Background(), "p/1"); err != nil {
		t.Fatalf("GetPartner: %v", err)
	}
	if !strings.HasPrefix(seenURI, "/api/v3/partners/p%2F1") {
		t.Errorf("path not escaped: %s", seenURI)
	}
}
