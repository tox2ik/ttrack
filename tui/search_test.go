package tui

import (
	"strings"
	"testing"
)

func TestSearchNarrowsAndPicks(t *testing.T) {
	f := setup(t, "09:00-10:00", "13:15-14:00", "13:45-15:00")
	f.press("/", "1", "3", ":")
	if n := len(f.m.rows()); n != 2 || f.m.mode != modeSearch {
		t.Fatalf("narrowed to %d rows, mode %d", n, f.m.mode)
	}
	if strings.Contains(f.view(), "2025-12-01") {
		t.Errorf("non-matching row shown:\n%s", f.view())
	}
	f.press("down", "enter")
	if f.m.mode != modeList || f.m.cursor != 2 || f.m.col != colIn || len(f.m.rows()) != 3 {
		t.Errorf("pick: mode %d cursor %d col %d", f.m.mode, f.m.cursor, f.m.col)
	}
}

func TestSearchSingleMatchIsPicked(t *testing.T) {
	f := setup(t, "09:00-10:00", "13:15-14:27", "13:45-15:00")
	f.press("/", "1", "4", ":", "2")
	if f.m.mode != modeList || f.m.cursor != 1 || f.m.col != colOut {
		t.Fatalf("mode %d cursor %d col %d", f.m.mode, f.m.cursor, f.m.col)
	}
	f.press("7", "enter") // the rest of what was being typed
	if f.m.mode != modeList || f.m.count != 0 || f.m.cursor != 1 {
		t.Errorf("rest of the word ran as a command: mode %d count %d", f.m.mode, f.m.count)
	}
}

func TestSearchEscRestores(t *testing.T) {
	f := setup(t, "09:00-10:00", "13:15-14:00", "13:45-15:00")
	f.press("/", "z")
	f.wantView("no match")
	if f.press("esc") || f.m.cursor != 2 || len(f.m.rows()) != 3 {
		t.Errorf("esc: cursor %d", f.m.cursor)
	}
}

func TestHelpToggles(t *testing.T) {
	f := setup(t, "09:00-10:00")
	for _, k := range []string{"?", "f1"} {
		f.press(k)
		f.wantView("closes this help")
		if f.press(k) || strings.Contains(f.view(), "closes this help") {
			t.Errorf("%s should close the help", k)
		}
	}
	f.press("?")
	if f.press("esc") || f.m.help {
		t.Errorf("esc closes the help without quitting")
	}
	if k := names(parseKeys([]byte("\x1bOP\x1b[11~"))); len(k) != 2 || k[0] != "f1" || k[1] != "f1" {
		t.Errorf("F1 sequences: %q", k)
	}
}
