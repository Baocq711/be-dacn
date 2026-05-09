package vnpay

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// CreatePaymentUrlParams holds parameters for creating a Vnpay payment Url.
type CreatePaymentUrlParams struct {
	Amount    int64   // Amount in VND, not multiplied
	OrderId   string  // Order reference for display
	TxnRef    string  // Unique transaction reference
	IpAddr    string  // Client IP address
	Locale    string  // "vn" or "en"
	OrderInfo string  // Order description
	ReturnUrl *string // URL to return after payment
}

// CreatePaymentUrl generates a Vnpay redirect Url with HMAC-SHA512 signature.
func (c *Client) CreatePaymentUrl(params CreatePaymentUrlParams) string {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		loc = time.FixedZone("GMT+7", 7*60*60)
	}

	now := time.Now().In(loc)

	locale := strings.ToLower(strings.TrimSpace(params.Locale))
	if locale != "vn" && locale != "en" {
		locale = "vn"
	}

	txnRef := normalizeVnpTxnRef(params.TxnRef)
	if txnRef == "" {
		txnRef = normalizeVnpTxnRef(params.OrderId)
	}

	if txnRef == "" {
		txnRef = now.Format("20060102150405")
	}

	orderInfo := normalizeVnpOrderInfo(params.OrderInfo)
	if orderInfo == "" {
		orderInfo = "Thanh toan don hang " + txnRef
	}

	ipAddr := strings.TrimSpace(params.IpAddr)
	if ipAddr == "" {
		ipAddr = "127.0.0.1"
	}

	vnpParams := url.Values{}

	vnpParams.Set("vnp_Version", "2.1.0")
	vnpParams.Set("vnp_Command", "pay")
	vnpParams.Set("vnp_TmnCode", strings.TrimSpace(c.cfg.TmnCode))
	vnpParams.Set("vnp_Amount", fmt.Sprintf("%d", params.Amount*100))
	vnpParams.Set("vnp_CurrCode", "VND")
	vnpParams.Set("vnp_TxnRef", txnRef)
	vnpParams.Set("vnp_OrderInfo", orderInfo)
	vnpParams.Set("vnp_OrderType", "other")
	vnpParams.Set("vnp_Locale", locale)
	vnpParams.Set("vnp_IpAddr", ipAddr)
	vnpParams.Set("vnp_CreateDate", now.Format("20060102150405"))
	vnpParams.Set("vnp_ExpireDate", now.Add(15*time.Minute).Format("20060102150405"))

	if params.ReturnUrl == nil || *params.ReturnUrl == "" {
		params.ReturnUrl = &c.cfg.ReturnUrl
	}
	vnpParams.Set("vnp_ReturnUrl", strings.TrimSpace(*params.ReturnUrl))

	signData := vnpParams.Encode()
	secureHash := computeHMACSHA512(strings.TrimSpace(c.cfg.HashSecret), signData)

	vnpParams.Set("vnp_SecureHash", secureHash)

	return strings.TrimRight(c.cfg.PayUrl, "?") + "?" + vnpParams.Encode()
}

func computeHMACSHA512(key, data string) string {
	hash := hmac.New(sha512.New, []byte(key))

	_, _ = hash.Write([]byte(data))

	return hex.EncodeToString(hash.Sum(nil))
}

func normalizeVnpTxnRef(value string) string {
	value = strings.TrimSpace(value)

	re := regexp.MustCompile(`[^a-zA-Z0-9]`)

	return re.ReplaceAllString(value, "")
}

func normalizeVnpOrderInfo(value string) string {
	value = strings.TrimSpace(value)

	re := regexp.MustCompile(`[^a-zA-Z0-9 ]`)

	value = re.ReplaceAllString(value, " ")

	return strings.Join(strings.Fields(value), " ")
}
