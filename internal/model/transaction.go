package model

type PostTransactionsRequest struct {
	ConnectedAccountID string            `json:"connected_account_id"`
	Transactions       []TransactionItem `json:"transactions"`
}

type TransactionItem struct {
	Date    string  `json:"date"`
	Value   int     `json:"value"`
	Side    string  `json:"side"`
	Content string  `json:"content"`
	Memo    *string `json:"memo"`
}

type PostTransactionsResponse struct {
	ConnectedAccountID string                    `json:"connected_account_id"`
	Transactions       []TransactionResponseItem `json:"transactions"`
}

type TransactionResponseItem struct {
	ID      string  `json:"id"`
	Date    string  `json:"date"`
	Value   int     `json:"value"`
	Side    string  `json:"side"`
	Content string  `json:"content"`
	Memo    *string `json:"memo"`
}
