package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tox2ik/ttrack/model"
	"github.com/tox2ik/ttrack/ttio"
)

// month is the month every test works in.
var month = time.Date(2025, 12, 5, 12, 0, 0, 0, time.Local)

type fixture struct {
	t   *testing.T
	dir string
	m   *Model
}

// setup writes the given sessions ("09:00-10:30" on day 1..n of month) to
// a records file in a temp TIMETRACK_DIR and opens the TUI model on it.
func setup(t *testing.T, sessions ...string) *fixture {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TIMETRACK_DIR", dir)
	var b strings.Builder
	for i, s := range sessions {
		in, out, _ := strings.Cut(s, "-")
		b.WriteString(recLine("in", at(i+1, in)))
		if out != "" {
			b.WriteString(recLine("out", at(i+1, out)))
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "dec"), []byte(b.String()), 0644); err != nil {
		t.Fatal(err)
	}
	m := New(model.Arguments{Stamp: month})
	clock := time.Date(2025, 12, 5, 8, 0, 0, 0, time.Local)
	m.now = func() time.Time { clock = clock.Add(30 * time.Minute); return clock }
	return &fixture{t: t, dir: dir, m: m}
}

func at(day int, hhmm string) time.Time {
	t, _ := time.ParseInLocation("15:04", hhmm, time.Local)
	return time.Date(2025, 12, day, t.Hour(), t.Minute(), 0, 0, time.Local)
}

func recLine(mark string, t time.Time) string {
	return fmt.Sprintf("%-4s %s %d\n", mark+":", t.Format("2006-01-02 15:04:05"), t.Unix())
}

// press sends named keys and reports whether the last one quits.
func (f *fixture) press(keys ...string) bool {
	quit := false
	for _, k := range keys {
		quit = f.m.Update(Key{Name: k})
	}
	return quit
}

// typeText sends text one rune at a time, as a terminal does.
func (f *fixture) typeText(s string) {
	for _, r := range s {
		f.m.Update(Key{Name: string(r)})
	}
}

func (f *fixture) records() []string {
	b, err := os.ReadFile(filepath.Join(f.dir, "dec"))
	if err != nil {
		f.t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func (f *fixture) file() string {
	b, _ := os.ReadFile(filepath.Join(f.dir, "dec"))
	return string(b)
}

func (f *fixture) view() string { return stripANSI(f.m.View()) }

func (f *fixture) wantView(subs ...string) {
	f.t.Helper()
	v := f.view()
	for _, s := range subs {
		if !strings.Contains(v, s) {
			f.t.Errorf("view lacks %q:\n%s", s, v)
		}
	}
}

func TestEmptyMonth(t *testing.T) {
	f := setup(t)
	f.wantView(emptyText, helpText)
	f.press("j", "k", "k", "down", "up", "d", "d", "w", "s", "l", "n", "alt+enter", "v", "v", "v")
	if f.m.cursor != 0 || f.m.mode != modeList {
		t.Errorf("cursor %d mode %d", f.m.cursor, f.m.mode)
	}
	f.wantView(emptyText)
}

func TestEnterStampsInAndOut(t *testing.T) {
	f := setup(t)
	f.press("o")
	if r := f.records(); len(r) != 1 || !strings.HasPrefix(r[0], "in:  2025-12-05 08:30:00") {
		t.Fatalf("after enter: %q", r)
	}
	f.wantView("2025-12-05   08:30 -  ... ")
	f.press("o")
	if r := f.records(); len(r) != 2 || !strings.HasPrefix(r[1], "out: 2025-12-05 09:00:00") {
		t.Fatalf("after second enter: %q", r)
	}
	f.wantView(">  2025-12-05   08:30 - 09:00    0:30")
}

func TestAtTime(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.press("O")
	if f.m.mode != modeAt {
		t.Fatalf("a should ask for a time")
	}
	f.typeText("2025-12-03 08:40")
	f.press("enter")
	r := f.records()
	if len(r) != 3 || !strings.HasPrefix(r[2], "in:  2025-12-03 08:40:00") {
		t.Fatalf("records %q", r)
	}
	if f.m.mode != modeList {
		t.Errorf("input should close")
	}
}

func TestAtTimeBadInputStaysOpen(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.press("O")
	f.typeText("zz")
	f.press("enter")
	if f.m.mode != modeAt {
		t.Errorf("input should stay open on a parse error")
	}
	f.wantView("error: failed to parse time: zz")
	f.press("esc")
	if len(f.records()) != 2 || f.m.mode != modeList {
		t.Errorf("esc must not write")
	}
}

func TestNote(t *testing.T) {
	f := setup(t, "09:00-10:30", "13:00-15:00")
	f.press("k", "e")
	if f.m.mode != modeNote || f.m.input.Value() != "" {
		t.Fatalf("l should open an empty note input, mode %d value %q", f.m.mode, f.m.input.Value())
	}
	f.wantView("hat was this for?")
	f.typeText("sprint planning")
	if f.press("enter") {
		t.Errorf("enter in a note opened with l must not quit")
	}

	want := fmt.Sprintf("out: 2025-12-01 10:30:00 %d sprint planning", at(1, "10:30").Unix())
	if r := f.records(); r[1] != want {
		t.Errorf("out-line\n got %q\nwant %q", r[1], want)
	}
	f.wantView(">  2025-12-01   09:00 - 10:30    1:30  sprint planning")

	// re-edit: prefilled, replaced on the line
	f.press("a")
	if f.m.input.Value() != "sprint planning" {
		t.Errorf("note input should be prefilled, got %q", f.m.input.Value())
	}
	f.typeText(" II")
	f.press("enter")
	f.wantView("1:30  sprint planning II")
	if r := f.records(); len(r) != 4 || !strings.HasSuffix(r[1], " sprint planning II") {
		t.Errorf("records %q", r)
	}
}

func TestNoteCtrlCCancels(t *testing.T) {
	f := setup(t, "09:00-10:30")
	before := f.file()
	f.press("e")
	f.typeText("x")
	if f.press("ctrl+c") || f.file() != before || f.m.mode != modeList {
		t.Errorf("ctrl+c must not write or quit: %q", f.file())
	}
}

func TestNoteEscSavesAndQuits(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.press("e")
	f.typeText("x")
	if !f.press("esc") {
		t.Errorf("esc in the note input should quit")
	}
	if r := f.records(); !strings.HasSuffix(r[1], " x") {
		t.Errorf("records %q", r)
	}
}

func TestEscQuits(t *testing.T) {
	f := setup(t, "09:00-10:30")
	if !f.press("esc") {
		t.Errorf("esc in the list should quit")
	}
}

func TestNewNoteAfterStampOut(t *testing.T) {
	f := setup(t, "09:00-10:30", "11:00-12:00")
	m := New(model.Arguments{Stamp: month})
	first := m.stamps.Items[0]
	f.m = NewNote(model.Arguments{}, first) // month taken from the session
	if f.m.mode != modeNote || f.m.cursor != 0 {
		t.Fatalf("NewNote: mode %d cursor %d", f.m.mode, f.m.cursor)
	}
	f.typeText("standup @ops")
	if !f.press("enter") {
		t.Errorf("enter should save and quit")
	}
	if r := f.records(); !strings.HasSuffix(r[1], " standup @ops") {
		t.Errorf("records %q", r)
	}
}

func TestNewNoteCtrlCStaysOpen(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.m = NewNote(model.Arguments{Stamp: month}, f.m.stamps.Last())
	f.press("ctrl+c")
	if f.m.mode != modeList {
		t.Fatalf("ctrl+c should close the input")
	}
	f.press("e")
	f.typeText("later")
	if f.press("enter") {
		t.Errorf("after ctrl+c, enter on a note must not quit any more")
	}
	if !f.press("q") {
		t.Errorf("q quits")
	}
}

func TestNoteMovesFromInLine(t *testing.T) {
	f := setup(t)
	in := at(1, "09:00")
	out := at(1, "10:00")
	text := fmt.Sprintf("in:  %s %d invoice export @acme\nout: %s %d\n",
		in.Format("2006-01-02 15:04:05"), in.Unix(), out.Format("2006-01-02 15:04:05"), out.Unix())
	if err := os.WriteFile(filepath.Join(f.dir, "dec"), []byte(text), 0644); err != nil {
		t.Fatal(err)
	}
	f.m = NewNote(model.Arguments{Stamp: month}, model.Tuple{})
	if v := f.m.input.Value(); v != "invoice export @acme" {
		t.Fatalf("prefill from the in-line: %q", v)
	}
	f.press("enter")
	r := f.records()
	if strings.Contains(r[0], "invoice") || !strings.HasSuffix(r[1], " invoice export @acme") {
		t.Errorf("note should move to the out-line: %q", r)
	}
}

func TestNotePasteAndEditing(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.m.Update(Key{Paste: true, Text: "x"}) // ignored in the list
	if f.m.mode != modeList {
		t.Fatalf("a paste must not run commands")
	}
	f.press("e")
	f.m.Update(Key{Paste: true, Text: "two\nlines"})
	f.press("home", "delete", "ctrl+e", "backspace")
	f.typeText("e")
	if v := f.m.input.Value(); v != "wo linee" {
		t.Errorf("input %q", v)
	}
}

func TestNoteOnlyInSessionsView(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.press("v", "e")
	if f.m.mode != modeList {
		t.Errorf("l in per-day view must not open the input")
	}
	f.wantView("notes are made in the sessions view")
}

func TestCursorBounds(t *testing.T) {
	f := setup(t, "09:00-10:00", "09:00-11:00", "09:00-12:00")
	if f.m.cursor != 2 {
		t.Fatalf("cursor should start on the last row, is %d", f.m.cursor)
	}
	f.press("j", "j", "down")
	if f.m.cursor != 2 {
		t.Errorf("cursor past the end: %d", f.m.cursor)
	}
	f.press("k", "k", "k", "up", "k")
	if f.m.cursor != 0 {
		t.Errorf("cursor before the start: %d", f.m.cursor)
	}
	f.wantView(">  2025-12-01")
}

func TestScrollKeepsCursorVisible(t *testing.T) {
	var s []string
	for i := 0; i < 20; i++ {
		s = append(s, "09:00-10:00")
	}
	f := setup(t, s...)
	f.m.Resize(60, 10)
	f.wantView(">  2025-12-20")
	f.press("g", "g")
	f.wantView(">  2025-12-01")
	if strings.Contains(f.view(), "2025-12-20") {
		t.Errorf("last row should be scrolled out:\n%s", f.view())
	}
	if n := strings.Count(f.view(), "\n") + 1; n > 10 {
		t.Errorf("view has %d lines for height 10", n)
	}
	f.press("pgdown")
	if f.m.cursor == 0 {
		t.Errorf("pgdown should move the cursor")
	}
}

func TestViewCycles(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.wantView("- sessions")
	f.press("v")
	f.wantView("- hours per day", "2025-12-01  1.50")
	f.press("v")
	f.wantView("- records", "in:  2025-12-01 09:00:00", "out: 2025-12-01 10:30:00")
	f.press("v")
	f.wantView("- sessions")
}

func TestDeleteWrite(t *testing.T) {
	f := setup(t, "09:00-10:00", "09:00-11:00")
	f.press("d", "d")
	f.wantView(">x 2025-12-02")
	if !f.press("q") {
		t.Fatalf("q should write the deletions and quit")
	}
	r := f.records()
	if len(r) != 2 || !strings.Contains(r[0], "2025-12-01") || !strings.Contains(r[1], "2025-12-01") {
		t.Fatalf("records after w: %q", r)
	}
}

func TestDeleteToggleAndDiscard(t *testing.T) {
	f := setup(t, "09:00-10:00", "09:00-11:00")
	f.press("d", "d", "u")
	if len(f.m.marked) != 0 {
		t.Errorf("u should unmark")
	}
	f.press("v", "v", "d", "d") // records view: only the last out-record
	if len(f.m.marked) != 1 {
		t.Fatalf("marked %v", f.m.marked)
	}
	if !f.press("ctrl+c") {
		t.Fatalf("ctrl+c should quit")
	}
	if len(f.records()) != 4 {
		t.Errorf("discarded deletions must not be written: %q", f.records())
	}
}

func TestSwapAndDetails(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.press("alt+enter")
	f.wantView("2025-12-01 09:00-10:30 (1.50h)")
	f.press("s")
	f.wantView("10:30 - 09:00", "not written")
	if r := f.records(); !strings.HasPrefix(r[0], "in:  2025-12-01 09:00") {
		t.Errorf("swap must not write: %q", r)
	}
}

func TestStatusToggleAndQuit(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.press("alt+enter")
	f.wantView("(1.50h)")
	f.press("t")
	if strings.Contains(f.view(), "(1.50h)") {
		t.Errorf("c should hide the status area")
	}
	f.press("ctrl+l")
	if !f.m.clearScreen {
		t.Errorf("ctrl+l should ask for a clear screen")
	}
	if !f.press("ctrl+c") {
		t.Errorf("ctrl+c should quit")
	}
}

func TestStampErrorDoesNotPanic(t *testing.T) {
	f := setup(t, "09:00-10:30")
	f.m.args.DoDry = true // AddStamp dies on dry runs
	f.press("o")
	f.wantView("error: add dry not implemented")
}

func TestNotesShownAndCut(t *testing.T) {
	f := setup(t, "09:00-10:30")
	s := f.m.stamps.Items[0]
	if err := ttio.SetNote(f.m.args, s, "a rather long note @with #tags that does not fit"); err != nil {
		t.Fatal(err)
	}
	f.m.reload()
	f.m.Resize(50, 12)
	f.wantView("1:30  a rather")
	for _, l := range strings.Split(f.view(), "\n") {
		if w := len([]rune(l)); w > 50 {
			t.Errorf("line wider than 50: %q", l)
		}
	}
	f.m.Resize(120, 12)
	if v := f.m.View(); !strings.Contains(v, sty(cyan, "@with")) || !strings.Contains(v, sty(magenta, "#tags")) {
		t.Errorf("projects and tags should be coloured:\n%q", v)
	}
}

func TestRunWithoutTerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	old := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = old }()
	if err := Run(model.Arguments{Stamp: month}); err != ErrNoTerminal {
		t.Errorf("Run without a terminal: %v", err)
	}
}

// TestKeyBytesDriveModel feeds raw terminal bytes, as a VT terminal sends
// them, through the key reader into the model.
func TestKeyBytesDriveModel(t *testing.T) {
	f := setup(t, "09:00-10:30", "11:00-12:00")
	var kr keyReader
	quit := false
	for _, chunk := range []string{"\x1b[A", "e", "standup ", "\x1b[200~@ops\n#daily\x1b[201~", "\r", "j", "q"} {
		for _, k := range kr.feed([]byte(chunk), true) {
			quit = f.m.Update(k)
		}
	}
	if !quit {
		t.Errorf("q should quit")
	}
	if !strings.Contains(f.file(), " standup @ops #daily\n") {
		t.Errorf("records %q", f.file())
	}
}

func TestRender(t *testing.T) {
	if got := render("a\nb"); got != "\x1b[Ha\x1b[K\r\nb\x1b[K\x1b[J" {
		t.Errorf("render %q", got)
	}
}

// TestDumpView prints a sample month for a look with -v.
func TestDumpView(t *testing.T) {
	f := setup(t, "08:40-12:00", "09:15-11:30", "13:00-15:00", "10:00-12:30")
	f.press("k", "k", "k", "l")
	f.typeText("sprint planning @acme #meeting")
	f.press("enter", "j", "l")
	f.typeText("invoice export review @acme/invoices")
	f.press("o", "j", "d", "d")
	f.m.Resize(80, 14)
	t.Logf("\n%s", f.view())
}

func TestVimCountsAndJumps(t *testing.T) {
	f := setup(t, "09:00-10:00", "09:00-11:00", "09:00-12:00", "09:00-13:00")
	for _, c := range []struct {
		keys []string
		want int
	}{
		{[]string{"g", "g"}, 0},
		{[]string{"2", "j"}, 2},
		{[]string{"G"}, 3},
		{[]string{"2", "G"}, 1},
		{[]string{":", "3", "enter"}, 2},
		{[]string{"2", "esc", "k"}, 1},
	} {
		if f.press(c.keys...) || f.m.cursor != c.want {
			t.Errorf("%q: cursor %d, want %d", c.keys, f.m.cursor, c.want)
		}
	}
}

func TestVimSearch(t *testing.T) {
	f := setup(t, "09:00-10:00", "09:00-11:00", "09:00-12:00")
	f.press("g", "g", "c", "c")
	f.typeText("fix #debug")
	f.press("enter", "G", "/")
	f.typeText("#DEBUG")
	f.press("enter")
	if f.m.cursor != 0 {
		t.Errorf("search should wrap to the first row, cursor %d", f.m.cursor)
	}
	f.press("i")
	if f.m.mode != modeNote || f.m.input.pos != 0 {
		t.Errorf("i: mode %d pos %d", f.m.mode, f.m.input.pos)
	}
}

func TestDeleteKeysAndRepeat(t *testing.T) {
	f := setup(t, "09:00-10:00", "09:00-11:00", "09:00-12:00", "09:00-13:00")
	f.press("g", "g", ".")
	if len(f.m.marked) != 0 {
		t.Fatalf(". without a delete marked %v", f.m.marked)
	}
	for i, k := range []string{"D", "delete", "."} {
		f.press(k)
		if len(f.m.marked) != 2*(i+1) || f.m.cursor != i+1 {
			t.Fatalf("%s: marked %d records, cursor %d", k, len(f.m.marked), f.m.cursor)
		}
	}
	f.press("u")
	if len(f.m.marked) != 4 || f.m.cursor != 2 {
		t.Errorf("u: marked %d records, cursor %d", len(f.m.marked), f.m.cursor)
	}
}

func TestRepeatAppendedNote(t *testing.T) {
	f := setup(t, "09:00-10:00", "09:00-11:00", "09:00-12:00")
	f.press("g", "g", "A")
	f.typeText("review")
	f.press("enter", "G", "A")
	f.typeText("fix")
	f.press("enter", "A")
	f.typeText(" #debug @tt")
	f.press("enter", "k", ".", "k", ".")
	var got []string
	for _, s := range f.m.stamps.Items {
		got = append(got, s.Note())
	}
	want := []string{"review #debug @tt", "#debug @tt", "fix #debug @tt"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("notes %q, want %q", got, want)
	}
	f.press("c", "c")
	f.typeText("new")
	f.press("enter", ".")
	f.wantView("nothing to repeat")
}

func TestVimDeleteCountAndQuit(t *testing.T) {
	f := setup(t, "09:00-10:00", "09:00-11:00", "09:00-12:00")
	f.press("g", "g", "2", "d", "d")
	if len(f.m.marked) != 4 {
		t.Fatalf("2dd marked %d records", len(f.m.marked))
	}
	if !f.press("Z", "Q") || len(f.records()) != 6 {
		t.Errorf("ZQ must quit without writing: %q", f.records())
	}
	if !f.press(":", "w", "q", "enter") || len(f.records()) != 2 {
		t.Errorf(":wq must write and quit: %q", f.records())
	}
}
