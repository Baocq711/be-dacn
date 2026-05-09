package vnpay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// RefundParams holds parameters for a Vnpay refund request.
type RefundParams struct {
	TxnRef        string // Original transaction reference
	TransactionNo int64  // Vnpay transaction number
	Amount        int64  // Refund amount in VND
	OrderInfo     string // Refund description
	IpAddr        string // Admin IP address
	TransDate     string // Original transaction date (yyyyMMddHHmmss)
}

// RefundResponse represents Vnpay refund API response.
type RefundResponse struct {
	ResponseCode int64  `json:"vnp_ResponseCode"`
	Message      string `json:"vnp_Message"`
	TxnRef       string `json:"vnp_TxnRef"`
}

// Refund calls Vnpay refund API to process a refund.
func (c *Client) Refund(params RefundParams) (*RefundResponse, error) {
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	now := time.Now().In(loc)
	createDate := now.Format("20060102150405")

	// Build request body
	requestData := map[string]string{
		"vnp_RequestId":       fmt.Sprintf("RF%s", createDate),
		"vnp_Version":         "2.1.0",
		"vnp_Command":         "refund",
		"vnp_TmnCode":         c.cfg.TmnCode,
		"vnp_TransactionType": "02", // Full refund
		"vnp_TxnRef":          params.TxnRef,
		"vnp_Amount":          fmt.Sprintf("%d", params.Amount*100),
		"vnp_OrderInfo":       params.OrderInfo,
		"vnp_TransactionNo":   fmt.Sprintf("%d", params.TransactionNo),
		"vnp_TransactionDate": params.TransDate,
		"vnp_CreateDate":      createDate,
		"vnp_CreateBy":        "system",
		"vnp_IpAddr":          params.IpAddr,
	}

	// Compute secure hash for request
	signData := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s",
		requestData["vnp_RequestId"],
		requestData["vnp_Version"],
		requestData["vnp_Command"],
		requestData["vnp_TmnCode"],
		requestData["vnp_TransactionType"],
		requestData["vnp_TxnRef"],
		requestData["vnp_Amount"],
		requestData["vnp_TransactionNo"],
		requestData["vnp_TransactionDate"],
		requestData["vnp_CreateBy"],
		requestData["vnp_CreateDate"],
		requestData["vnp_IpAddr"],
		requestData["vnp_OrderInfo"],
	)
	requestData["vnp_SecureHash"] = computeHMACSHA512(c.cfg.HashSecret, signData)

	// Send HTTP POST
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return nil, fmt.Errorf("vnpay refund: marshal error: %w", err)
	}

	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Post(c.cfg.ApiUrl, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("vnpay refund: request error: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("vnpay refund: read response error: %w", err)
	}

	var refundResp RefundResponse
	if err := json.Unmarshal(body, &refundResp); err != nil {
		return nil, fmt.Errorf("vnpay refund: unmarshal error: %w", err)
	}

	return &refundResp, nil
}
