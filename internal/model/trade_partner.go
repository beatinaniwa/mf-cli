package model

type TradePartner struct {
	Name                        string `json:"name"`
	Available                   bool   `json:"available"`
	Code                        string `json:"code"`
	InvoiceRegistrationNumber   string `json:"invoice_registration_number"`
	CorporateNumber             string `json:"corporate_number"`
	SearchKey                   string `json:"search_key"`
}

type TradePartnersResponse struct {
	TradePartners []TradePartner `json:"trade_partners"`
}

type PostTradePartnersRequest struct {
	TradePartners []PostTradePartnerItem `json:"trade_partners"`
}

type PostTradePartnerItem struct {
	Name                      string  `json:"name"`
	SearchKey                 *string `json:"search_key,omitempty"`
	InvoiceRegistrationNumber *string `json:"invoice_registration_number,omitempty"`
	CorporateNumber           *string `json:"corporate_number,omitempty"`
	Available                 *bool   `json:"available,omitempty"`
}
