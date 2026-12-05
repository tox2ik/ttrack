package ttio

import (
	"os/exec"
	"strings"
	"testing"
)

// skipWithoutGnuDate skips when GNU date (used by parseGnuDate) is not on PATH.
func skipWithoutGnuDate(t *testing.T) {
	t.Helper()
	out, err := exec.Command("date", "--version").Output()
	if err != nil || !strings.Contains(string(out), "GNU") {
		t.Skip("GNU date not on PATH: parseGnuDate runs `date -d`")
	}
}

func TestParseDate(t *testing.T) {
	skipWithoutGnuDate(t)
	inputs := []string{
		"today 17:10",
		"yesterday 10:00",
		"13:00",
		"23:59:59",
	}
	for _, inp := range inputs {
		gnu, _ := parseGnuDate(inp)
		go_, _ := parseGo(inp)
		if gnu.Unix() != go_.Unix() {
			t.Errorf("%s yields different stamps (time.Parse vs date -d)", inp)
		}
	}
}
