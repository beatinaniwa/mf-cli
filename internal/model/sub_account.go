package model

type SubAccount struct {
	AccountID string  `json:"account_id"`
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	SearchKey *string `json:"search_key"`
	TaxID     string  `json:"tax_id"`
}

type SubAccountResponse struct {
	SubAccounts []SubAccount `json:"sub_accounts"`
}
