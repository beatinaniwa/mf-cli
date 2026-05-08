package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"
	"strings"

	"github.com/beatinaniwa/mf-cli/internal/api"
	"github.com/beatinaniwa/mf-cli/internal/auth"
	"github.com/beatinaniwa/mf-cli/internal/config"
	invoicemodel "github.com/beatinaniwa/mf-cli/internal/model/invoice"
)

// fakeInvoiceClient implements every invoice client interface so it
// can be passed in via cmdDeps.newClient. Each method records the
// inputs and returns canned bytes/errors set by the test.
type fakeInvoiceClient struct {
	// observable
	gotPartnerID    string
	gotDepartmentID string
	gotID           string
	gotListParams   any
	gotCreateReq    *invoicemodel.CreateBillingRequest
	gotUpdateReq    *invoicemodel.UpdateBillingRequest

	// programmable
	listResp   []byte
	getResp    []byte
	createResp []byte
	updateResp []byte
	err        error
	deleteErr  error
}

func (f *fakeInvoiceClient) GetBillings(_ context.Context, p api.BillingListParams) ([]byte, error) {
	f.gotListParams = p
	return f.listResp, f.err
}
func (f *fakeInvoiceClient) GetBilling(_ context.Context, id string) ([]byte, error) {
	f.gotID = id
	return f.getResp, f.err
}
func (f *fakeInvoiceClient) CreateBilling(_ context.Context, req *invoicemodel.CreateBillingRequest) ([]byte, error) {
	f.gotCreateReq = req
	return f.createResp, f.err
}
func (f *fakeInvoiceClient) UpdateBilling(_ context.Context, id string, req *invoicemodel.UpdateBillingRequest) ([]byte, error) {
	f.gotID = id
	f.gotUpdateReq = req
	return f.updateResp, f.err
}
func (f *fakeInvoiceClient) DeleteBilling(_ context.Context, id string) error {
	f.gotID = id
	return f.deleteErr
}

func (f *fakeInvoiceClient) GetPartners(_ context.Context, p api.PartnerListParams) ([]byte, error) {
	f.gotListParams = p
	return f.listResp, f.err
}
func (f *fakeInvoiceClient) GetPartner(_ context.Context, id string) ([]byte, error) {
	f.gotID = id
	return f.getResp, f.err
}
func (f *fakeInvoiceClient) GetPartnerDepartments(_ context.Context, partnerID string, p api.DepartmentListParams) ([]byte, error) {
	f.gotPartnerID = partnerID
	f.gotListParams = p
	return f.listResp, f.err
}
func (f *fakeInvoiceClient) GetPartnerDepartment(_ context.Context, partnerID, deptID string) ([]byte, error) {
	f.gotPartnerID = partnerID
	f.gotDepartmentID = deptID
	return f.getResp, f.err
}
func (f *fakeInvoiceClient) GetItems(_ context.Context, p api.ItemListParams) ([]byte, error) {
	f.gotListParams = p
	return f.listResp, f.err
}
func (f *fakeInvoiceClient) GetItem(_ context.Context, id string) ([]byte, error) {
	f.gotID = id
	return f.getResp, f.err
}

// fakeDryRunBuilder satisfies DryRunBuilder for command-level dry-run
// tests without needing a real *api.Client (which requires a token
// file).
type fakeDryRunBuilder struct {
	gotMethod string
	gotPath   string
	gotBody   any
}

func (f *fakeDryRunBuilder) BuildRequest(method, path string, _ url.Values, body any) (*api.DryRunOutput, error) {
	f.gotMethod = method
	f.gotPath = path
	f.gotBody = body
	var raw json.RawMessage
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		raw = b
	}
	return &api.DryRunOutput{Method: method, URL: "https://invoice.test" + path, Body: raw}, nil
}

// invoiceTestDeps returns a deps wired with the supplied fakes.
// scopes controls what the fake token reports (nil → "unknown" path).
func invoiceTestDeps(client InvoiceClient, builder DryRunBuilder, scopes []string, stdinBody string) (cmdDeps, *bytes.Buffer, *bytes.Buffer) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	deps := cmdDeps{
		loadConfig: func() (*config.Config, error) {
			return &config.Config{InvoiceBaseURL: "https://invoice.test"}, nil
		},
		newClient: func(_ *config.Config) (InvoiceClient, error) { return client, nil },
		newDryRunBuilder: func(_ *config.Config) (DryRunBuilder, error) {
			if builder == nil {
				return &fakeDryRunBuilder{}, nil
			}
			return builder, nil
		},
		loadToken: func(_ *config.Config) (*auth.Token, error) {
			return &auth.Token{Scopes: scopes}, nil
		},
		stdin:  strings.NewReader(stdinBody),
		stdout: stdout,
		stderr: stderr,
	}
	return deps, stdout, stderr
}
