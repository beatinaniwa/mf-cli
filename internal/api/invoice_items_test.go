package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetItems_Filters(t *testing.T) {
	var seen string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[],"pagination":{"total_count":0,"total_pages":0,"per_page":100,"current_page":1}}`)
	}))
	defer srv.Close()

	c := invoiceTestClient(t, srv.URL)
	if _, err := c.GetItems(context.Background(), ItemListParams{Name: "x", Code: "y"}); err != nil {
		t.Fatalf("GetItems: %v", err)
	}
	if !strings.Contains(seen, "name=x") || !strings.Contains(seen, "code=y") {
		t.Errorf("query missing filters: %s", seen)
	}
}

func TestGetItem_BlankIDRejected(t *testing.T) {
	c := invoiceTestClient(t, "https://invoice.test")
	if _, err := c.GetItem(context.Background(), "  "); err == nil {
		t.Fatal("expected error for blank id")
	}
}
