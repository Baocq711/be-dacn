package vnpay

import (
	"fmt"
	"net/url"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Return struct {
	Amount            int64     `vnp:"vnp_Amount"`
	BankCode          string    `vnp:"vnp_BankCode"`
	BankTranNo        string    `vnp:"vnp_BankTranNo"`
	CardType          string    `vnp:"vnp_CardType"`
	OrderInfo         string    `vnp:"vnp_OrderInfo"`
	PayDate           time.Time `vnp:"vnp_PayDate"`
	ResponseCode      int64     `vnp:"vnp_ResponseCode"`
	SecureHash        string    `vnp:"-"`
	TmnCode           string    `vnp:"vnp_TmnCode"`
	TransactionNo     int64     `vnp:"vnp_TransactionNo"`
	TransactionStatus int64     `vnp:"vnp_TransactionStatus"`
	TxnRef            string    `vnp:"vnp_TxnRef"`
}

// VerifySignature verifies the HMAC-SHA512 signature from Vnpay callback parameters.
// Returns true if the signature is valid.
func (c *Client) VerifySignature(params Return) bool {
	if params.SecureHash == "" {
		return false
	}

	paramsValue := reflect.ValueOf(params)
	paramsType := paramsValue.Type()

	signParts := make([]string, 0, paramsValue.NumField())

	for i := 0; i < paramsValue.NumField(); i++ {
		fieldType := paramsType.Field(i)
		fieldValue := paramsValue.Field(i)

		key := fieldType.Tag.Get("vnp")
		if key == "" || key == "-" {
			continue
		}

		var value string

		switch fieldValue.Kind() {
		case reflect.String:
			value = fieldValue.String()
			if value == "" {
				continue
			}

		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if fieldValue.Int() == 0 {
				continue
			}

			value = strconv.FormatInt(fieldValue.Int(), 10)

		case reflect.Struct:
			timeValue, ok := fieldValue.Interface().(time.Time)
			if !ok || timeValue.IsZero() {
				continue
			}

			value = timeValue.Format("20060102150405")

		default:
			continue
		}

		signParts = append(signParts, fmt.Sprintf("%s=%s", key, url.QueryEscape(value)))
	}

	sort.Strings(signParts)

	signData := strings.Join(signParts, "&")
	computedHash := computeHMACSHA512(c.cfg.HashSecret, signData)

	return strings.EqualFold(computedHash, params.SecureHash)
}
