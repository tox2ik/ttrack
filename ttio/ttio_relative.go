package ttio

import (
	"strconv"
	"strings"
	"time"
	"unicode"
)

var relUnits = map[string]time.Duration{
	"s": time.Second, "sec": time.Second, "secs": time.Second, "second": time.Second, "seconds": time.Second,
	"m": time.Minute, "min": time.Minute, "mins": time.Minute, "minute": time.Minute, "minutes": time.Minute,
	"h": time.Hour, "hr": time.Hour, "hrs": time.Hour, "hour": time.Hour, "hours": time.Hour,
	"d": 24 * time.Hour, "day": 24 * time.Hour, "days": 24 * time.Hour,
	"w": 7 * 24 * time.Hour, "week": 7 * 24 * time.Hour, "weeks": 7 * 24 * time.Hour,
}

// parseRelative understands the relative dates people type most, without
// GNU date (missing on macOS and plain Windows):
//
//	3 min ago   20 minutes ago   -20 minutes   -10m   +1h   1 hour   90s ago
func parseRelative(in string, now time.Time) (time.Time, bool) {
	s := strings.ToLower(strings.TrimSpace(in))
	sign := time.Duration(1)
	if strings.HasSuffix(s, " ago") {
		s = strings.TrimSpace(strings.TrimSuffix(s, " ago"))
		sign = -1
	}
	if strings.HasPrefix(s, "-") {
		sign, s = -sign, s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	i := strings.IndexFunc(s, func(r rune) bool { return !unicode.IsDigit(r) })
	if i <= 0 {
		return time.Time{}, false
	}
	n, err := strconv.Atoi(s[:i])
	if err != nil {
		return time.Time{}, false
	}
	unit, ok := relUnits[strings.TrimSpace(s[i:])]
	if !ok {
		return time.Time{}, false
	}
	return now.Add(sign * time.Duration(n) * unit), true
}
