package output

import (
	"encoding/json"
	"fmt"
	"io"
)

func PrintJSON(w io.Writer, data any) {
	out, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Fprintf(w, `{"error": "failed to marshal JSON: %s"}`+"\n", err)
		return
	}
	fmt.Fprintln(w, string(out))
}

type ErrorResponse struct {
	Error       string `json:"error"`
	HTTPStatus  int    `json:"http_status,omitempty"`
	Operation   string `json:"operation,omitempty"`
	Errors      any    `json:"errors,omitempty"`
	RawResponse string `json:"raw_response,omitempty"`
}

func PrintError(w io.Writer, errType string, httpStatus int, operation string, errors any, rawResponse string) {
	resp := ErrorResponse{
		Error:       errType,
		HTTPStatus:  httpStatus,
		Operation:   operation,
		Errors:      errors,
		RawResponse: rawResponse,
	}
	PrintJSON(w, resp)
}
