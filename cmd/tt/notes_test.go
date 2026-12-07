package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tox2ik/ttrack/model"
)

// noteEnv points tt at an empty records folder for December 2025 and
// returns the records file path.
func noteEnv(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TIMETRACK_DIR", dir)
	return filepath.Join(dir, "dec")
}

func dec(day, h, m int) time.Time { return time.Date(2025, 12, day, h, m, 0, 0, time.Local) }

func stampAt(t *testing.T, at time.Time, msg string) string {
	t.Helper()
	var out bytes.Buffer
	args := model.Arguments{Stamp: at, Message: msg}
	if err := mainAct(args, &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func lines(t *testing.T, p string) []string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func TestMessageOnStampInAndOut(t *testing.T) {
	p := noteEnv(t)
	stampAt(t, dec(5, 9, 0), "invoice export @acme")
	if r := lines(t, p); !strings.HasSuffix(r[0], " invoice export @acme") {
		t.Fatalf("-m on stamp-in goes on the in-line: %q", r)
	}
	out := stampAt(t, dec(5, 10, 30), "invoice export @acme #review")
	if !strings.Contains(out, "2025-12-05  1.50") {
		t.Errorf("stamp-out prints the duration: %q", out)
	}
	r := lines(t, p)
	if strings.Contains(r[0], "invoice") || !strings.HasSuffix(r[1], " invoice export @acme #review") {
		t.Errorf("note should be on the out-line only: %q", r)
	}
}

func TestStampOutAsksInTheTUI(t *testing.T) {
	noteEnv(t)
	var asked []model.Tuple
	canAsk = func() bool { return true }
	noteTUI = func(_ model.Arguments, s model.Tuple) error { asked = append(asked, s); return nil }
	defer func() { canAsk = func() bool { return false } }()

	stampAt(t, dec(5, 9, 0), "")
	if len(asked) != 0 {
		t.Fatalf("stamp-in must not ask")
	}
	stampAt(t, dec(5, 10, 0), "")
	if len(asked) != 1 || asked[0].In.Time != "09:00:00" || asked[0].Out.Time != "10:00:00" {
		t.Fatalf("stamp-out should ask for the closed session: %v", asked)
	}
	stampAt(t, dec(5, 11, 0), "")
	if err := mainAct(model.Arguments{Stamp: dec(5, 12, 0), NoNote: true}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if len(asked) != 1 {
		t.Errorf("-N must not ask: %v", asked)
	}
}

func TestMarkAsksForTheClosedSession(t *testing.T) {
	p := noteEnv(t)
	var asked []model.Tuple
	canAsk = func() bool { return true }
	noteTUI = func(_ model.Arguments, s model.Tuple) error { asked = append(asked, s); return nil }
	defer func() { canAsk = func() bool { return false } }()

	stampAt(t, dec(5, 9, 0), "")
	if err := mainAct(model.Arguments{Stamp: dec(5, 10, 0), DoMark: true}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if r := lines(t, p); len(r) != 3 {
		t.Fatalf("mark writes out and in, nothing more: %q", r)
	}
	if len(asked) != 1 || asked[0].Out.Time != "10:00:00" {
		t.Errorf("mark should ask for the session it closed: %v", asked)
	}
}

func TestLogNotesTheLastSession(t *testing.T) {
	p := noteEnv(t)
	stampAt(t, dec(5, 9, 0), "")
	stampAt(t, dec(5, 10, 0), "")
	args := model.Arguments{Stamp: dec(5, 12, 0), DoLog: true, Message: "planning"}
	if err := mainAct(args, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if r := lines(t, p); len(r) != 2 || !strings.HasSuffix(r[1], " planning") {
		t.Errorf("tt log -m: %q", r)
	}
	args.Message = ""
	if err := mainAct(args, &bytes.Buffer{}); err == nil {
		t.Errorf("tt log without a terminal should fail")
	}
}

func TestListFiltersAndTags(t *testing.T) {
	noteEnv(t)
	for i, n := range []string{"fix @ttrack #debug", "tests @ttrack/tests", "mail @acme"} {
		stampAt(t, dec(i+1, 9, 0), "")
		stampAt(t, dec(i+1, 10, 0), n)
	}
	run := func(argv ...string) string {
		args := ParseArgs(argv)
		args.Stamp = dec(5, 12, 0)
		var out bytes.Buffer
		if err := mainAct(args, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	ls := run("ls", "@ttrack")
	if !strings.Contains(ls, "fix @ttrack #debug") || !strings.Contains(ls, "@ttrack/tests") || strings.Contains(ls, "@acme") {
		t.Errorf("tt ls @ttrack:\n%s", ls)
	}
	if s := run("sum", "tag:debug"); !strings.Contains(s, "total:  1.00") {
		t.Errorf("tt sum tag:debug:\n%s", s)
	}
	tags := run("tags")
	for _, want := range []string{"@acme           1.00", "@ttrack         2.00", "@ttrack/tests   1.00", "#debug          1.00"} {
		if !strings.Contains(tags, want) {
			t.Errorf("tt tags lacks %q:\n%s", want, tags)
		}
	}
}

func TestFilterWordsAreNotRecordFiles(t *testing.T) {
	args := ParseArgs([]string{"ls", "@ttrack", "#days", "tag:x"})
	if args.OutPath != "" || !reflect.DeepEqual(args.Filters, []string{"@ttrack", "#days", "tag:x"}) {
		t.Errorf("filters %q, records file %q", args.Filters, args.OutPath)
	}
	args = ParseArgs([]string{"-m", "standup @ops", "-N"})
	if args.Message != "standup @ops" || !args.NoNote {
		t.Errorf("-m/-N: %+v", args)
	}
}
