package ttio

import (
	"testing"
	"time"
)

func TestParseRelative(t *testing.T) {
	now := time.Date(2026, 12, 5, 16, 0, 0, 0, time.Local)
	cases := map[string]time.Duration{
		"3 min ago":      -3 * time.Minute,
		"20 minutes ago": -20 * time.Minute,
		"-20 minutes":    -20 * time.Minute,
		"-10m":           -10 * time.Minute,
		"+1h":            time.Hour,
		"1 hour":         time.Hour,
		"90s ago":        -90 * time.Second,
		"2 days ago":     -48 * time.Hour,
		" 5 MIN AGO ":    -5 * time.Minute,
	}
	for in, d := range cases {
		got, ok := parseRelative(in, now)
		if !ok || !got.Equal(now.Add(d)) {
			t.Errorf("%q: got %v %v, want %v", in, got, ok, now.Add(d))
		}
	}
	for _, in := range []string{"", "ago", "min ago", "3 fortnights ago", "12:30", "yesterday"} {
		if _, ok := parseRelative(in, now); ok {
			t.Errorf("%q should not parse as relative", in)
		}
	}
}
