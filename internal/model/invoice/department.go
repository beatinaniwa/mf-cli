package invoice

// Department mirrors `components.schemas.Department`. Only `id` is
// guaranteed by the spec; everything else is optional.
type Department struct {
	ID               string `json:"id"`
	Zip              string `json:"zip,omitempty"`
	Tel              string `json:"tel,omitempty"`
	Prefecture       string `json:"prefecture,omitempty"`
	Address1         string `json:"address1,omitempty"`
	Address2         string `json:"address2,omitempty"`
	PersonName       string `json:"person_name,omitempty"`
	PersonTitle      string `json:"person_title,omitempty"`
	PersonDept       string `json:"person_dept,omitempty"`
	Email            string `json:"email,omitempty"`
	CcEmails         string `json:"cc_emails,omitempty"`
	PeppolID         string `json:"peppol_id,omitempty"`
	OfficeMemberID   string `json:"office_member_id,omitempty"`
	OfficeMemberName string `json:"office_member_name,omitempty"`
	CreatedAt        string `json:"created_at,omitempty"`
	UpdatedAt        string `json:"updated_at,omitempty"`
}

// ListDepartmentsResponse wraps the paginated
// `GET /partners/{partner_id}/departments` response.
type ListDepartmentsResponse struct {
	Data       []Department `json:"data"`
	Pagination Pagination   `json:"pagination"`
}
