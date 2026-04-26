package vnpay

// Config holds VNPay merchant configuration.
type Config struct {
	TmnCode    string // Merchant terminal code
	HashSecret string // HMAC-SHA512 secret key
	PayURL     string // VNPay payment gateway URL
	ReturnURL  string // Return URL after payment
	IPNURL     string // IPN notification URL
	APIURL     string // VNPay API URL for refunds
}

// Client is a stateless VNPay client for creating payment URLs and verifying signatures.
type Client struct {
	cfg Config
}

// New creates a new VNPay client.
func New(cfg Config) *Client {
	return &Client{cfg: cfg}
}
