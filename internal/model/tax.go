package model

type Tax struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Abbreviation string   `json:"abbreviation"`
	TaxRate      *float64 `json:"tax_rate"`
	SearchKey    *string  `json:"search_key"`
	Available    bool     `json:"available"`
}

type TaxResponse struct {
	Taxes []Tax `json:"taxes"`
}
