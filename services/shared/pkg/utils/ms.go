package utils

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Định nghĩa các hằng số thời gian mở rộng
const (
	Millisecond = int64(time.Millisecond)
	Second      = 1000 * Millisecond
	Minute      = 60 * Second
	Hour        = 60 * Minute
	Day         = 24 * Hour
	Week        = 7 * Day
	Year        = 365 * Day // Quy ước chung: 1 năm = 365 ngày
)

// Regex để tách giá trị số và đơn vị từ chuỗi
var rgx = regexp.MustCompile(`^(-?(?:\d+)?\.?\d+) *(milliseconds?|msecs?|ms|seconds?|secs?|s|minutes?|mins?|m|hours?|hrs?|h|days?|d|weeks?|w|years?|yrs?|y)$`)

// Parse chuyển đổi chuỗi thời gian (vd: "2 days", "1h") thành time.Duration
func Parse(str string) (time.Duration, error) {
	str = strings.ToLower(str)

	// Kiểm tra độ dài để tránh xử lý chuỗi quá dài không cần thiết
	if len(str) > 100 {
		return 0, errors.New("string too long")
	}

	// Match regex
	matches := rgx.FindStringSubmatch(str)
	if len(matches) != 3 {
		return 0, errors.New("invalid format")
	}

	valueStr := matches[1]
	unitStr := matches[2]

	// Parse phần số (hỗ trợ số thực, vd: 1.5)
	n, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return 0, err
	}

	// Tính toán dựa trên đơn vị
	var multiplier int64
	switch unitStr {
	case "years", "year", "yrs", "yr", "y":
		multiplier = Year
	case "weeks", "week", "w":
		multiplier = Week
	case "days", "day", "d":
		multiplier = Day
	case "hours", "hour", "hrs", "hr", "h":
		multiplier = Hour
	case "minutes", "minute", "mins", "min", "m":
		multiplier = Minute
	case "seconds", "second", "secs", "sec", "s":
		multiplier = Second
	case "milliseconds", "millisecond", "msecs", "msec", "ms":
		multiplier = Millisecond
	default:
		return 0, fmt.Errorf("unknown unit: %s", unitStr)
	}

	// Kết quả = số lượng * hệ số đơn vị (tính bằng nanosecond của Go)
	return time.Duration(n * float64(multiplier)), nil
}

// Format chuyển đổi time.Duration thành chuỗi ngắn (vd: "1d") hoặc dài (vd: "1 day")
func Format(d time.Duration, long bool) string {
	ms := int64(d / time.Millisecond)
	absMs := ms
	if ms < 0 {
		absMs = -ms
	}

	if absMs >= Year {
		return formatUnit(ms, Year, "y", "year", long)
	}
	if absMs >= Week {
		return formatUnit(ms, Week, "w", "week", long)
	}
	if absMs >= Day {
		return formatUnit(ms, Day, "d", "day", long)
	}
	if absMs >= Hour {
		return formatUnit(ms, Hour, "h", "hour", long)
	}
	if absMs >= Minute {
		return formatUnit(ms, Minute, "m", "minute", long)
	}
	if absMs >= Second {
		return formatUnit(ms, Second, "s", "second", long)
	}

	return formatUnit(ms, Millisecond, "ms", "millisecond", long)
}

// Hàm phụ trợ để format text
func formatUnit(ms int64, unitVal int64, shortUnit, longUnit string, long bool) string {
	// Làm tròn giá trị
	val := float64(ms) / float64(unitVal/Millisecond)

	// Nếu không cần long format, trả về dạng ngắn (vd: 1.5h)
	if !long {
		// Làm tròn để hiển thị gọn gàng nếu là số nguyên
		if math.Mod(val, 1) == 0 {
			return fmt.Sprintf("%.0f%s", val, shortUnit)
		}
		return fmt.Sprintf("%.1f%s", val, shortUnit)
	}

	// Logic format dài (Pluralization - số nhiều)
	roundedVal := math.Round(val) // Format dài thường làm tròn số
	plural := ""
	if int64(math.Abs(roundedVal)) != 1 {
		plural = "s"
	}
	return fmt.Sprintf("%.0f %s%s", roundedVal, longUnit, plural)
}
