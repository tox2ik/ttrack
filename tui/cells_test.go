package tui

import (
	"strings"
	"testing"
	"time"
)

func wantLine(t *testing.T, f *fixture, i int, mark string, when time.Time, tail string) {
	t.Helper()
	want := strings.TrimSpace(recLine(mark, when)) + tail
	if r := f.records(); r[i] != want {
		t.Errorf("line %d\n got %q\nwant %q", i, r[i], want)
	}
}

func TestStepCells(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.press("l", "5", "ctrl+a", "alt+x") // in: +5 min, -1 hour
	f.press("l", "ctrl+x")               // out: -1 min
	f.wantView(">* 2025-12-01   08:05 - 10:29    2:24")
	wantLine(t, f, 0, "in", at(1, "09:00"), "") // not written yet
	f.press(":", "w", "enter")
	wantLine(t, f, 0, "in", at(1, "08:05"), "") // the unix stamp follows
	wantLine(t, f, 1, "out", at(1, "10:29"), "")
}

func TestStepDateAndUndo(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.press("ctrl+a", "ctrl+shift+a")
	f.wantView("2026-01-02   09:00 - 10:30    1:30")
	f.press("u")
	f.wantView("2025-12-02   09:00")
	if !f.press("Z", "Q") {
		t.Fatalf("ZQ quits")
	}
	wantLine(t, f, 0, "in", at(1, "09:00"), "")
	if !f.press("q") {
		t.Fatalf("q writes and quits")
	}
	wantLine(t, f, 0, "in", at(2, "09:00"), "")
	wantLine(t, f, 1, "out", at(2, "10:30"), "")
}

func TestTypeCells(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.press("enter")
	f.wantView("2025-12-01   09:00") // typing a cell does not shift the row
	f.press("ctrl+u")
	f.typeText("2024-11-30")
	f.press("enter", "$", "enter", "ctrl+u")
	f.typeText("08:00")
	f.press("enter") // before in: refused, stays open
	if f.m.mode != modeCell {
		t.Fatalf("out before in must not be taken")
	}
	f.press("ctrl+u")
	f.typeText("11:45")
	f.press("enter", "e")
	f.typeText("old #x")
	f.press("enter", "w")
	y := func(h, min int) time.Time { return time.Date(2024, 11, 30, h, min, 0, 0, time.Local) }
	wantLine(t, f, 0, "in", y(9, 0), "")
	wantLine(t, f, 1, "out", y(11, 45), " old #x")
}

func TestNoteIsTypedInItsRow(t *testing.T) {
	f := setup(t, "09:00-10:30", "11:00-12:00")
	f.press("k", "l", "l", "e")
	f.typeText("here")
	if want := "09:00 - 10:30    1:30  here"; !strings.Contains(f.view(), want) {
		t.Errorf("view lacks %q:\n%s", want, f.view())
	}
}

func TestAddMonthsKeepsMonthEnd(t *testing.T) {
	got := addMonths(time.Date(2025, 1, 31, 9, 0, 0, 0, time.UTC), 1)
	if got.Format(dayLayout) != "2025-02-28" {
		t.Errorf("got %v", got)
	}
}
