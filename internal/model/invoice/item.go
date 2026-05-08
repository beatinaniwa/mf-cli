package invoice

// Item mirrors `components.schemas.Item`. price and quantity are
// strings on the API response (decimal-preserving).
type Item struct {
	ID                     string `json:"id"`
	Name                   string `json:"name"`
	Code                   string `json:"code"`
	Detail                 string `json:"detail,omitempty"`
	Unit                   string `json:"unit,omitempty"`
	Price                  string `json:"price,omitempty"`
	Quantity               string `json:"quantity,omitempty"`
	IsDeductWithholdingTax *bool  `json:"is_deduct_withholding_tax,omitempty"`
	Excise                 string `json:"excise,omitempty"`
	CreatedAt              string `json:"created_at"`
	UpdatedAt              string `json:"updated_at"`
}

// ListItemsResponse wraps the paginated `GET /items` response.
type ListItemsResponse struct {
	Data       []Item     `json:"data"`
	Pagination Pagination `json:"pagination"`
}
