package model

type TBResponse struct {
	ReportType string    `json:"report_type"`
	StartDate  string    `json:"start_date"`
	EndDate    string    `json:"end_date"`
	CreatedAt  string    `json:"created_at"`
	Columns    []string  `json:"columns"`
	Rows       []TBRow   `json:"rows"`
	FiscalYear *int      `json:"fiscal_year"`
	StartMonth *int      `json:"start_month"`
	EndMonth   *int      `json:"end_month"`
}

type TBRow struct {
	Type   string     `json:"type"`
	Name   string     `json:"name"`
	Values []*float64 `json:"values"`
	Rows   []TBRow    `json:"rows"`
}

type TransitionResponse struct {
	ReportType int             `json:"report_type"`
	FiscalYear int             `json:"fiscal_year"`
	StartMonth int             `json:"start_month"`
	EndMonth   int             `json:"end_month"`
	StartDate  string          `json:"start_date"`
	EndDate    string          `json:"end_date"`
	CreatedAt  string          `json:"created_at"`
	Columns    []string        `json:"columns"`
	Rows       []TransitionRow `json:"rows"`
}

type TransitionRow struct {
	Type   string          `json:"type"`
	Name   string          `json:"name"`
	Values []*int64        `json:"values"`
	Rows   []TransitionRow `json:"rows"`
}
