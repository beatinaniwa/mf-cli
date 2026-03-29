package model

type ConnectedAccount struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ConnectedAccountsResponse struct {
	ConnectedAccounts []ConnectedAccount `json:"connected_accounts"`
}
