package model

type JournalItem struct {
	ID              string        `json:"id"`
	Number          uint64        `json:"number"`
	TermPeriod      uint64        `json:"term_period"`
	TransactionDate string        `json:"transaction_date"`
	IsRealized      bool          `json:"is_realized"`
	JournalType     string        `json:"journal_type"`
	CreateTime      string        `json:"create_time"`
	UpdateTime      string        `json:"update_time"`
	Branches        []JournalLine `json:"branches"`
	Tags            []string      `json:"tags"`
	Memo            *string       `json:"memo"`
	VoucherFileIDs  []string      `json:"voucher_file_ids"`
	EnteredBy       string        `json:"entered_by"`
}

type JournalLine struct {
	Remark   *string             `json:"remark"`
	Creditor *JournalLineDetails `json:"creditor"`
	Debitor  *JournalLineDetails `json:"debitor"`
}

type JournalLineDetails struct {
	Value            int64   `json:"value"`
	TaxValue         *int64  `json:"tax_value"`
	AccountID        string  `json:"account_id"`
	AccountName      string  `json:"account_name"`
	SubAccountID     *string `json:"sub_account_id"`
	SubAccountName   *string `json:"sub_account_name"`
	TaxLongName      *string `json:"tax_long_name"`
	TaxID            *string `json:"tax_id"`
	TaxName          *string `json:"tax_name"`
	DepartmentID     *string `json:"department_id"`
	DepartmentName   *string `json:"department_name"`
	TradePartnerName *string `json:"trade_partner_name"`
	TradePartnerCode *string `json:"trade_partner_code"`
	InvoiceKind      *string `json:"invoice_kind"`
}

type GetJournalsResponse struct {
	Metadata Metadata      `json:"metadata"`
	Journals []JournalItem `json:"journals"`
}

type CRUDJournalResponse struct {
	Journal JournalItem `json:"journal"`
}

type CRUDJournalRequest struct {
	Journal CRUDJournalRequestJournal `json:"journal"`
}

type CRUDJournalRequestJournal struct {
	TransactionDate string            `json:"transaction_date"`
	JournalType     string            `json:"journal_type"`
	Branches        []CRUDJournalLine `json:"branches"`
	Memo            *string           `json:"memo"`
	Tags            []string          `json:"tags"`
}

type CRUDJournalLine struct {
	Remark   *string                 `json:"remark"`
	Creditor *CRUDJournalLineDetails `json:"creditor"`
	Debitor  *CRUDJournalLineDetails `json:"debitor"`
}

type CRUDJournalLineDetails struct {
	Value            int64   `json:"value"`
	AccountID        string  `json:"account_id"`
	TaxID            *string `json:"tax_id"`
	SubAccountID     *string `json:"sub_account_id"`
	DepartmentID     *string `json:"department_id"`
	TradePartnerCode *string `json:"trade_partner_code"`
	InvoiceKind      *string `json:"invoice_kind"`
}
