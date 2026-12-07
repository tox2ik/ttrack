package ttio

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tox2ik/ttrack/model"
)

func noteArgs(t *testing.T) model.Arguments {
	t.Setenv("TIMETRACK_DIR", t.TempDir())
	return model.Arguments{Stamp: time.Date(2025, 12, 5, 12, 0, 0, 0, time.Local)}
}

// writeRecords writes the records file of args and returns its sessions.
func writeRecords(t *testing.T, args model.Arguments, text string) model.Tuples {
	t.Helper()
	if err := os.WriteFile(RecordsPath(args), []byte(text), 0644); err != nil {
		t.Fatal(err)
	}
	_, tuples, err := ParseRecords(args, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	return tuples
}

func readRecords(t *testing.T, args model.Arguments) string {
	t.Helper()
	b, err := os.ReadFile(RecordsPath(args))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRecordsPath(t *testing.T) {
	args := noteArgs(t)
	if got, want := RecordsPath(args), filepath.Join(os.Getenv("TIMETRACK_DIR"), "dec"); got != want {
		t.Errorf("RecordsPath = %s, want %s", got, want)
	}
	if got := RecordsPath(model.Arguments{OutPath: "x/recs"}); got != "x/recs" {
		t.Errorf("RecordsPath with records file = %s", got)
	}
}

func TestParseRecordNote(t *testing.T) {
	cases := map[string]model.Record{
		"out: 2026-12-05 18:31:48 1796491908 fix tests @ttrack  #debug": {
			Mark: "out", Day: "2026-12-05", Time: "18:31:48", Stamp: 1796491908, Note: "fix tests @ttrack  #debug"},
		"in:  2026-12-05 17:54:00 1796489640\r\n": {
			Mark: "in", Day: "2026-12-05", Time: "17:54:00", Stamp: 1796489640},
		"  in:   2026-12-05\t17:54:00   1796489640   note  \n": {
			Mark: "in", Day: "2026-12-05", Time: "17:54:00", Stamp: 1796489640, Note: "note"},
		"in: 2026-12-05 17:54:00": {},
		"":                        {},
	}
	for line, want := range cases {
		if got := ParseRecord(line); got != want {
			t.Errorf("%q:\n got %#v\nwant %#v", line, got, want)
		}
	}
}

func TestFormatNote(t *testing.T) {
	s := model.Tuple{
		Day: "2025-12-05", Seconds: 5400,
		In:  model.Record{Mark: "in", Day: "2025-12-05", Time: "09:00:00", Stamp: 1764925200},
		Out: model.Record{Mark: "out", Day: "2025-12-05", Time: "10:30:00", Stamp: 1764930600},
	}
	if got, want := FormatNote(s, "  sprint\nplanning "), "2025-12-05 09:00-10:30 (1.50h) sprint planning"; got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
	s.Out = model.Record{}
	if got := FormatNote(s, "x"); !strings.Contains(got, "09:00-.. ") {
		t.Errorf("open session: %q", got)
	}
}

const recs = "" +
	"in:  2025-12-01 09:00:00 1764576000\n" +
	"out: 2025-12-01 10:30:00 1764581400\n" +
	"\n" +
	"in:  2025-12-02 13:00:00 1764676800 invoice export\r\n" +
	"out: 2025-12-02 15:00:00 1764684000\r\n" +
	"in:  2025-12-03 08:40:00 1764747600\n"

func TestSetNoteOnFinishedSession(t *testing.T) {
	args := noteArgs(t)
	tuples := writeRecords(t, args, recs)
	must(t, SetNote(args, tuples.Items[0], "sprint\tplanning @acme"))
	want := strings.Replace(recs, "1764581400\n", "1764581400 sprint planning @acme\n", 1)
	if got := readRecords(t, args); got != want {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
	// noted again: replaced, not appended
	_, tuples, _ = ParseRecords(args, io.Discard)
	must(t, SetNote(args, tuples.Items[0], "planning"))
	if got := readRecords(t, args); !strings.Contains(got, "1764581400 planning\n") || strings.Contains(got, "sprint") {
		t.Errorf("re-note:\n%s", got)
	}
	// cleared
	_, tuples, _ = ParseRecords(args, io.Discard)
	must(t, SetNote(args, tuples.Items[0], ""))
	if got := readRecords(t, args); got != recs {
		t.Errorf("cleared:\n%q", got)
	}
}

func TestSetNoteMovesInNote(t *testing.T) {
	args := noteArgs(t)
	tuples := writeRecords(t, args, recs)
	if n := tuples.Items[1].Note(); n != "invoice export" {
		t.Fatalf("in-note read as %q", n)
	}
	must(t, SetNote(args, tuples.Items[1], "invoice export"))
	want := strings.Replace(recs, "1764676800 invoice export\r\n", "1764676800\r\n", 1)
	want = strings.Replace(want, "1764684000\r\n", "1764684000 invoice export\r\n", 1)
	if got := readRecords(t, args); got != want {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

func TestSetNoteOnOpenSession(t *testing.T) {
	args := noteArgs(t)
	tuples := writeRecords(t, args, recs)
	open := tuples.Last()
	if open.Out.IsValid() {
		t.Fatalf("last session should be open: %v", open)
	}
	must(t, SetNote(args, open, "standup @ops"))
	if got := readRecords(t, args); !strings.HasSuffix(got, "1764747600 standup @ops\n") {
		t.Errorf("open note:\n%s", got)
	}
}

func TestSetNoteErrors(t *testing.T) {
	args := noteArgs(t)
	writeRecords(t, args, recs)
	if err := SetNote(args, model.Tuple{}, "x"); err == nil {
		t.Errorf("a session without records cannot be noted")
	}
	gone := model.Tuple{Out: model.Record{Mark: "out", Day: "2025-12-09", Time: "10:00:00", Stamp: 1}}
	if err := SetNote(args, gone, "x"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("missing session: %v", err)
	}
	args.DoDry = true
	_, tuples, _ := ParseRecords(args, io.Discard)
	must(t, SetNote(args, tuples.Items[0], "dry"))
	if readRecords(t, args) != recs {
		t.Errorf("a dry run must not write")
	}
	if left, _ := filepath.Glob(filepath.Join(os.Getenv("TIMETRACK_DIR"), ".dec.*")); len(left) != 0 {
		t.Errorf("temporary files left: %v", left)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
