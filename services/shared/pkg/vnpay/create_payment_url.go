package vnpay

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

// CreatePaymentUrlParams holds parameters for creating a Vnpay payment Url.
type CreatePaymentUrlParams struct {
	Amount    int64  // Amount in VND (not multiplied)
	OrderID   string // Order reference for display
	TxnRef    string // Unique transaction reference
	IPAddr    string // Client IP address
	Locale    string // "vn" or "en"
	OrderInfo string // Order description
}

// CreatePaymentUrl generates a Vnpay redirect Url with HMAC-SHA512 signature.
func (c *Client) CreatePaymentUrl(params CreatePaymentUrlParams) string {
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	now := time.Now().In(loc)

	vnpParams := map[string]string{
		"vnp_Version":    "2.1.0",
		"vnp_Command":    "pay",
		"vnp_TmnCode":    c.cfg.TmnCode,
		"vnp_Amount":     fmt.Sprintf("%d", params.Amount*100), // Vnpay requires amount * 100
		"vnp_CurrCode":   "VND",
		"vnp_TxnRef":     params.TxnRef,
		"vnp_OrderInfo":  params.OrderInfo,
		"vnp_OrderType":  "other",
		"vnp_Locale":     params.Locale,
		"vnp_ReturnUrl":  c.cfg.ReturnUrl,
		"vnp_IpAddr":     params.IPAddr,
		"vnp_CreateDate": now.Format("20060102150405"),
		"vnp_ExpireDate": now.Add(15 * time.Minute).Format("20060102150405"),
	}

	// Sort keys alphabetically
	keys := make([]string, 0, len(vnpParams))
	for k := range vnpParams {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build query string for signing
	var signParts []string
	for _, k := range keys {
		signParts = append(signParts, fmt.Sprintf("%s=%s", k, url.QueryEscape(vnpParams[k])))
	}
	signData := strings.Join(signParts, "&")

	// Compute HMAC-SHA512
	hash := computeHMACSHA512(c.cfg.HashSecret, signData)

	// Build final Url
	return fmt.Sprintf("%s?%s&vnp_SecureHash=%s", c.cfg.PayUrl, signData, hash)
}

func computeHMACSHA512(key, data string) string {
	h := hmac.New(sha512.New, []byte(key))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}
