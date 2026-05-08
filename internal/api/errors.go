package api

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/beatinaniwa/mf-cli/internal/model"
)

// APIError represents an error response from the MoneyForward API.
type APIError struct {
	StatusCode  int
	Operation   string
	Errors      []model.ErrorDetail
	RawResponse string
}

func (e *APIError) Error() string {
	if len(e.Errors) > 0 {
		msgs := make([]string, len(e.Errors))
		for i, detail := range e.Errors {
			msgs[i] = fmt.Sprintf("[%s] %s", detail.Code, detail.Message)
		}
		prefix := fmt.Sprintf("API error %d", e.StatusCode)
		if e.Operation != "" {
			prefix = fmt.Sprintf("API error %d (%s)", e.StatusCode, e.Operation)
		}
		return fmt.Sprintf("%s: %s", prefix, strings.Join(msgs, "; "))
	}
	if e.RawResponse != "" {
		return fmt.Sprintf("API error %d: %s", e.StatusCode, e.RawResponse)
	}
	return fmt.Sprintf("API error %d", e.StatusCode)
}

// ParseErrorResponse parses an API error response body into an APIError.
//
// It tries the MoneyForward shape (`{"errors":[{"code":..,"message":..}]}`)
// first and falls back to the OAuth-style shape used by 401/403 token
// errors (`{"error":"insufficient_scope","error_description":"...",
// "error_uri":"..."}`). Anything else is preserved verbatim in
// RawResponse.
func ParseErrorResponse(statusCode int, body []byte) *APIError {
	apiErr := &APIError{
		StatusCode: statusCode,
	}

	var errResp model.ErrorResponse
	if err := json.Unmarshal(body, &errResp); err == nil && len(errResp.Errors) > 0 {
		apiErr.Errors = errResp.Errors
		return apiErr
	}

	if detail, ok := parseOAuthErrorResponse(body); ok {
		apiErr.Errors = []model.ErrorDetail{*detail}
		// Preserve the original body so formatInvoiceAPIError can also
		// detect the signal via raw substring matching.
		apiErr.RawResponse = string(body)
		return apiErr
	}

	apiErr.RawResponse = string(body)
	return apiErr
}

// parseOAuthErrorResponse decodes an OAuth 2.0 RFC 6749 error body. It
// returns (nil, false) when the body is not parseable JSON or has
// neither an `error` nor `error_description` field. error_uri, when
// present, is appended to the message in parentheses.
func parseOAuthErrorResponse(body []byte) (*model.ErrorDetail, bool) {
	var oauth struct {
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
		ErrorURI         string `json:"error_uri"`
	}
	if err := json.Unmarshal(body, &oauth); err != nil {
		return nil, false
	}
	if oauth.Error == "" && oauth.ErrorDescription == "" {
		return nil, false
	}
	msg := oauth.ErrorDescription
	if oauth.ErrorURI != "" {
		if msg != "" {
			msg = fmt.Sprintf("%s (see %s)", msg, oauth.ErrorURI)
		} else {
			msg = fmt.Sprintf("see %s", oauth.ErrorURI)
		}
	}
	return &model.ErrorDetail{Code: oauth.Error, Message: msg}, true
}
