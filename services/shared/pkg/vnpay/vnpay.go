package vnpay

// Config holds Vnpay merchant configuration.
type Config struct {
	TmnCode    string // Merchant terminal code
	HashSecret string // HMAC-SHA512 secret key
	PayUrl     string // Vnpay payment gateway Url
	ReturnUrl  string // Return Url after payment
	IpnUrl     string // Ipn notification Url
	APIUrl     string // Vnpay API Url for refunds
}

// Client is a stateless Vnpay client for creating payment Urls and verifying signatures.
type Client struct {
	cfg Config
}

// New creates a new Vnpay client.
func New(cfg Config) *Client {
	return &Client{cfg: cfg}
}
