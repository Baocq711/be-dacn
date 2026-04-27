package utils

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// đ/Đ không thể xử lý bằng NFD decompose nên cần replace thủ công
var dReplacer = strings.NewReplacer("đ", "d", "Đ", "D")

// RemoveDiacritics chuyển ký tự có dấu thành không dấu, giữ nguyên nội dung
func RemoveDiacritics(s string) string {
	s = dReplacer.Replace(s)
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	result, _, _ := transform.String(t, s)
	return result
}

// NormalizeSku chuẩn hóa Sku: bỏ dấu, lowercase, giữ nguyên nội dung
func NormalizeSku(s string) string {
	sku := RemoveDiacritics(s)
	sku = strings.ToLower(sku)
	sku = strings.TrimSpace(sku)
	return sku
}
