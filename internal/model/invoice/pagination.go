// Package invoice contains request and response models for the
// MoneyForward Cloud Invoice API v3.
//
// Field names and JSON tags are derived from the committed iv_openapi.yaml
// (see repo root). The package is kept separate from the accounting
// model package because resources of the same name (Partner, Department,
// Item) carry different shapes between the two APIs.
package invoice

// Pagination mirrors `components.schemas.PaginationData` from
// iv_openapi.yaml. The Invoice API uses this pagination wrapper for
// every list response.
type Pagination struct {
	TotalCount  int `json:"total_count"`
	TotalPages  int `json:"total_pages"`
	PerPage     int `json:"per_page"`
	CurrentPage int `json:"current_page"`
}
