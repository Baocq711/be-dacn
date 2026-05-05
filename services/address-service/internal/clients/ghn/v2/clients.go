package v2

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
)

type Client interface {
	CalculateShippingFee(context.Context, *CalculateShippingFeeRequest) (int64, error)
}

type client struct {
	url        string
	token      string
	shopId     string
	httpClient *http.Client
}

type ClientDeps struct {
	Url    string
	Token  string
	ShopId string
}

func NewClient(deps ClientDeps) Client {
	return &client{
		url:        deps.Url,
		token:      deps.Token,
		shopId:     deps.ShopId,
		httpClient: &http.Client{},
	}
}

func (c *client) CalculateShippingFee(ctx context.Context, req *CalculateShippingFeeRequest) (int64, error) {
	payload, err := json.Marshal(map[string]any{
		"service_type_id": 2,
		"to_district_id":  req.DistrictCode,
		"to_ward_code":    req.WardCode,
		"weight":          3000,
	})
	if err != nil {
		return 0, ErrCalculateShippingFeeFailed
	}

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(payload))
	if err != nil {
		return 0, ErrCalculateShippingFeeFailed
	}

	httpRequest.Header.Set("Token", c.token)
	httpRequest.Header.Set("ShopId", c.shopId)
	httpRequest.Header.Set("Content-Type", "application/json")

	res, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return 0, ErrCalculateShippingFeeFailed
	}
	defer res.Body.Close()

	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return 0, ErrCalculateShippingFeeFailed
	}

	var response struct {
		Code    int64                        `json:"code"`
		Message string                       `json:"message"`
		Data    CalculateShippingFeeResponse `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
		return 0, ErrCalculateShippingFeeFailed
	}
	if response.Code != 200 {
		return 0, ErrCalculateShippingFeeFailed
	}

	return response.Data.Total, nil
}
