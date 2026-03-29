package model

type Account struct {
	ID                     string       `json:"id"`
	FinancialStatementType string       `json:"financial_statement_type"`
	Name                   string       `json:"name"`
	Available              bool         `json:"available"`
	TaxID                  string       `json:"tax_id"`
	SearchKey              *string      `json:"search_key"`
	SubAccounts            []SubAccount `json:"sub_accounts"`
	AccountGroup           string       `json:"account_group"`
	Category               string       `json:"category"`
}

type AccountResponse struct {
	Accounts []Account `json:"accounts"`
}
