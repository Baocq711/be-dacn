package v2

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

type Client interface {
	CalculateShippingFee(context.Context, *CalculateShippingFeeRequest) (int64, error)
}

type client struct {
	url    string
	token  string
	shopId string
}

type ClientDeps struct {
	Url    string
	Token  string
	ShopId string
}

func NewClient(deps ClientDeps) Client {
	return &client{
		url:    deps.Url,
		token:  deps.Token,
		shopId: deps.ShopId,
	}
}

func (c *client) CalculateShippingFee(ctx context.Context, req *CalculateShippingFeeRequest) (int64, error) {
	url := c.url
	method := "POST"
	payload, _ := json.Marshal(map[string]any{
		"service_type_id": 2,
		"to_district_id":  req.DistrictCode,
		"to_ward_code":    req.WardCode,
		"weight":          3000,
	})

	client := &http.Client{}
	request, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(string(payload)))
	if err != nil {
		return 0, ErrCalculateShippingFeeFailed
	}

	request.Header.Add("Token", c.token)
	request.Header.Add("ShopId", c.shopId)
	request.Header.Add("Content-Type", "application/json")

	res, err := client.Do(request)
	if err != nil {
		return 0, ErrCalculateShippingFeeFailed
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return 0, ErrCalculateShippingFeeFailed
	}
	var response struct {
		Code    int64                        `json:"code"`
		Message string                       `json:"message"`
		Data    CalculateShippingFeeResponse `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return 0, ErrCalculateShippingFeeFailed
	}
	if response.Code != 200 {
		return 0, ErrCalculateShippingFeeFailed
	}
	return response.Data.Total, nil
}
