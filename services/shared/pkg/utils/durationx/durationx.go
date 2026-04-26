package durationx

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	day  = 24 * time.Hour
	week = 7 * day
	year = time.Duration(float64(day) * 365.25)
)

var unitAliases = map[string]time.Duration{
	// years
	"years": year,
	"year":  year,
	"yrs":   year,
	"yr":    year,
	"y":     year,

	// weeks
	"weeks": week,
	"week":  week,
	"w":     week,

	// days
	"days": day,
	"day":  day,
	"d":    day,

	// hours
	"hours": time.Hour,
	"hour":  time.Hour,
	"hrs":   time.Hour,
	"hr":    time.Hour,
	"h":     time.Hour,

	// minutes
	"minutes": time.Minute,
	"minute":  time.Minute,
	"mins":    time.Minute,
	"min":     time.Minute,
	"m":       time.Minute,

	// seconds
	"seconds": time.Second,
	"second":  time.Second,
	"secs":    time.Second,
	"sec":     time.Second,
	"s":       time.Second,

	// milliseconds
	"milliseconds": time.Millisecond,
	"millisecond":  time.Millisecond,
	"msecs":        time.Millisecond,
	"msec":         time.Millisecond,
	"ms":           time.Millisecond,
}

// Parse parses strings like:
//
//	7d
//	7D
//	7 days
//	2 Weeks
//	1h30m
//	2 days 4 hrs 30 mins
//	1.5y
//	-3 days
//	100   -> 100ms (same spirit as Node ms)
func Parse(input string) (time.Duration, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return 0, fmt.Errorf("duration is empty")
	}

	// Try stdlib first for native Go formats like 2h45m, 300ms, -1.5h
	if d, err := time.ParseDuration(s); err == nil {
		return d, nil
	}

	normalized := normalize(input)
	if normalized == "" {
		return 0, fmt.Errorf("duration is empty")
	}

	sign := time.Duration(1)
	switch normalized[0] {
	case '-':
		sign = -1
		normalized = normalized[1:]
	case '+':
		normalized = normalized[1:]
	}

	if normalized == "" {
		return 0, fmt.Errorf("invalid duration: %q", input)
	}

	var total time.Duration
	i := 0
	foundUnit := false

	for i < len(normalized) {
		// skip spaces
		for i < len(normalized) && normalized[i] == ' ' {
			i++
		}
		if i >= len(normalized) {
			break
		}

		startNum := i
		dotSeen := false

		for i < len(normalized) {
			c := normalized[i]
			switch {
			case c >= '0' && c <= '9':
				i++
			case c == '.' && !dotSeen:
				dotSeen = true
				i++
			default:
				goto parsedNumber
			}
		}

	parsedNumber:
		if startNum == i {
			return 0, fmt.Errorf("expected number at position %d in %q", i, input)
		}

		numStr := normalized[startNum:i]
		value, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid number %q in %q: %w", numStr, input, err)
		}

		// skip spaces between number and unit
		for i < len(normalized) && normalized[i] == ' ' {
			i++
		}

		startUnit := i
		for i < len(normalized) {
			r := rune(normalized[i])
			if unicode.IsLetter(r) {
				i++
				continue
			}
			break
		}

		// No unit => treat as milliseconds if it's the only trailing token.
		if startUnit == i {
			if foundUnit || i != len(normalized) {
				return 0, fmt.Errorf("missing unit after %q in %q", numStr, input)
			}
			total += time.Duration(value * float64(time.Millisecond))
			break
		}

		unitStr := normalized[startUnit:i]
		unit, ok := unitAliases[unitStr]
		if !ok {
			return 0, fmt.Errorf("unsupported unit %q in %q", unitStr, input)
		}

		total += time.Duration(value * float64(unit))
		foundUnit = true
	}

	return sign * total, nil
}

func normalize(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(s))

	prevSpace := false
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			if !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
		default:
			b.WriteRune(unicode.ToLower(r))
			prevSpace = false
		}
	}

	return strings.TrimSpace(b.String())
}
