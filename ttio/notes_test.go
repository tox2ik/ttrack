package ttio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"genja.org/ttrack/model"
)

func noteSession() model.Tuple {
	return model.Tuple{
		Day:     "2025-12-05",
		Seconds: 5400,
		In:      model.Record{Mark: "in", Day: "2025-12-05", Time: "09:00:00", Stamp: 1764925200},
		Out:     model.Record{Mark: "out", Day: "2025-12-05", Time: "10:30:00", Stamp: 1764930600},
	}
}

func noteArgs(t *testing.T) model.Arguments {
	t.Setenv("TIMETRACK_DIR", t.TempDir())
	return model.Arguments{Stamp: time.Date(2025, 12, 5, 12, 0, 0, 0, time.Local)}
}

func TestLogPathNextToRecords(t *testing.T) {
	args := noteArgs(t)
	want := filepath.Join(os.Getenv("TIMETRACK_DIR"), "dec") + ".log"
	if got := LogPath(args); got != want {
		t.Errorf("LogPath = %s, want %s", got, want)
	}
	if got := LogPath(model.Arguments{OutPath: "x/recs"}); got != "x/recs.log" {
		t.Errorf("LogPath with records file = %s", got)
	}
}

func TestFormatNote(t *testing.T) {
	got := FormatNote(noteSession(), "  sprint\nplanning ")
	want := "1764925200 2025-12-05 09:00-10:30 (1.50h) sprint planning"
	if got != want {
		t.Errorf("FormatNote\n got %q\nwant %q", got, want)
	}

	open := noteSession()
	open.Out = model.Record{Mark: "out", Day: "2025-12-05", Time: " ... "}
	if got := FormatNote(open, "x"); !strings.Contains(got, "09:00-.. ") {
		t.Errorf("open session: %q", got)
	}
}

func TestAppendAndReadNotes(t *testing.T) {
	args := noteArgs(t)
	if notes, err := ReadNotes(args); err != nil || len(notes) != 0 {
		t.Fatalf("missing log: %v %v", notes, err)
	}

	s := noteSession()
	other := noteSession()
	other.In.Stamp = 1764940000

	must(t, AppendNote(args, s, "invoice export"))
	must(t, AppendNote(args, other, "lunch talk"))
	must(t, AppendNote(args, s, "export review"))

	notes, err := ReadNotes(args)
	must(t, err)
	if notes[s.In.Stamp] != "export review" {
		t.Errorf("newest note should win, got %q", notes[s.In.Stamp])
	}
	if notes[other.In.Stamp] != "lunch talk" {
		t.Errorf("other note %q", notes[other.In.Stamp])
	}

	b, _ := os.ReadFile(LogPath(args))
	if n := strings.Count(string(b), "\n"); n != 3 {
		t.Errorf("want 3 appended lines, got %d:\n%s", n, b)
	}

	must(t, AppendNote(args, s, ""))
	notes, _ = ReadNotes(args)
	if _, ok := notes[s.In.Stamp]; ok {
		t.Errorf("empty note should clear it")
	}
}

func TestReadNotesSkipsFreeFormLines(t *testing.T) {
	args := noteArgs(t)
	old := "2025-12-05  1.50: describe activity...\n" +
		"wrote the report\n" +
		"\n" +
		"1764925200 2025-12-05 09:00-10:30 (1.50h) sprint planning\r\n" +
		"1764930600 hand-written note\n"
	must(t, os.WriteFile(LogPath(args), []byte(old), 0644))

	notes, err := ReadNotes(args)
	must(t, err)
	if len(notes) != 2 || notes[1764925200] != "sprint planning" || notes[1764930600] != "hand-written note" {
		t.Errorf("notes %v", notes)
	}

	must(t, AppendNote(args, noteSession(), "x"))
	b, _ := os.ReadFile(LogPath(args))
	if !strings.HasPrefix(string(b), old) {
		t.Errorf("old lines must stay in the file:\n%s", b)
	}
}

func TestAppendNoteNeedsStamp(t *testing.T) {
	if err := AppendNote(noteArgs(t), model.Tuple{}, "x"); err == nil {
		t.Errorf("want an error for a session without in-stamp")
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
