package api

import (
	"context"
	"net/url"
	"strconv"

	"github.com/beatinaniwa/mf-cli/internal/model"
)

func (c *Client) GetTradePartners(ctx context.Context, available *bool) ([]byte, error) {
	query := url.Values{}
	if available != nil {
		query.Set("available", strconv.FormatBool(*available))
	}
	return c.Get(ctx, "/api/v3/trade_partners", query)
}

func (c *Client) CreateTradePartners(ctx context.Context, req *model.PostTradePartnersRequest) ([]byte, error) {
	return c.Post(ctx, "/api/v3/trade_partners", req)
}
