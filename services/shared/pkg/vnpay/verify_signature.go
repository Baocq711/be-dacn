package vnpay

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// VerifySignature verifies the HMAC-SHA512 signature from Vnpay callback parameters.
// Returns true if the signature is valid.
func (c *Client) VerifySignature(params map[string]string) bool {
	receivedHash, ok := params["vnp_SecureHash"]
	if !ok {
		return false
	}

	// Remove hash fields from params before computing
	signParams := make(map[string]string)
	for k, v := range params {
		if k != "vnp_SecureHash" && k != "vnp_SecureHashType" {
			signParams[k] = v
		}
	}

	// Sort keys alphabetically
	keys := make([]string, 0, len(signParams))
	for k := range signParams {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build query string for signing
	var signParts []string
	for _, k := range keys {
		signParts = append(signParts, fmt.Sprintf("%s=%s", k, url.QueryEscape(signParams[k])))
	}
	signData := strings.Join(signParts, "&")

	// Compute and compare
	computedHash := computeHMACSHA512(c.cfg.HashSecret, signData)
	return strings.EqualFold(computedHash, receivedHash)
}
