package model

type Office struct {
	Name              string             `json:"name"`
	Code              string             `json:"code"`
	Type              string             `json:"type"`
	AccountingPeriods []AccountingPeriod `json:"accounting_periods"`
}

type AccountingPeriod struct {
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	FiscalYear int    `json:"fiscal_year"`
}
