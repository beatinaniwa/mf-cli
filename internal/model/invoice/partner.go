package invoice

// Partner mirrors `components.schemas.Partner`. payment_deadline_setting
// is nullable in the spec so it is held as a pointer.
type Partner struct {
	ID                     string                  `json:"id"`
	Code                   string                  `json:"code,omitempty"`
	Name                   string                  `json:"name"`
	NameKana               string                  `json:"name_kana,omitempty"`
	NameSuffix             string                  `json:"name_suffix,omitempty"`
	Memo                   string                  `json:"memo,omitempty"`
	CreatedAt              string                  `json:"created_at"`
	UpdatedAt              string                  `json:"updated_at"`
	Departments            []Department            `json:"departments"`
	PaymentDeadlineSetting *PaymentDeadlineSetting `json:"payment_deadline_setting,omitempty"`
}

// PaymentDeadlineSetting mirrors `components.schemas.PaymentDeadlineSetting`.
type PaymentDeadlineSetting struct {
	DueMonth       string `json:"due_month"`
	DueDate        int    `json:"due_date"`
	ContingencyDay string `json:"contingency_day"`
}

// ListPartnersResponse wraps the paginated `GET /partners` response.
type ListPartnersResponse struct {
	Data       []Partner  `json:"data"`
	Pagination Pagination `json:"pagination"`
}
