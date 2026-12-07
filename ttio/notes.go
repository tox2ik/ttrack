package ttio

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/tox2ik/ttrack/model"
)

// RecordsPath is the records file of args: OutPath, or the month file of
// args.Stamp in the records folder (e.g. ~/ttrack/dec). It creates nothing.
func RecordsPath(args Arguments) string {
	if len(args.OutPath) > 0 {
		return args.OutPath
	}
	return monthPath(storageFolder(""), args.Stamp)
}

// FormatNote shows a session and a note on one line:
//
//	2026-12-05 17:54-18:31 (0.63h) fix tests @ttrack
//
// An open session has `..` as its end.
func FormatNote(t Tuple, text string) string {
	out := ".."
	if t.Out.IsValid() {
		out = hhmm(t.Out.Time)
	}
	return strings.TrimSpace(fmt.Sprintf("%s %s-%s (%.2fh) %s",
		t.In.Day, hhmm(t.In.Time), out, float64(t.Seconds)/3600, CleanNote(text)))
}

// CleanNote makes text fit on one line.
func CleanNote(text string) string {
	text = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ").Replace(text)
	return strings.TrimSpace(text)
}

func hhmm(clock string) string {
	if len(clock) >= 5 {
		return clock[:5]
	}
	return clock
}

// SetNote writes the note of session t into the records file: on the
// out-line of a finished session (and drops a note from its in-line), on
// the in-line of an open one. An empty text clears the note. The file is
// rewritten through a temporary file in the same folder; all other lines
// keep their bytes. A dry run writes nothing.
func SetNote(args Arguments, t Tuple, text string) error {
	text = CleanNote(text)
	target, clearIn := t.Out, true
	if !t.Out.IsValid() {
		target, clearIn = t.In, false
	}
	if !target.IsValid() {
		return fmt.Errorf("no session to note")
	}
	if args.DoDry {
		return nil
	}
	p := RecordsPath(args)
	b, err := os.ReadFile(p)
	if err != nil {
		return fmt.Errorf("cannot read records file %s: %w", p, err)
	}
	lines := strings.SplitAfter(string(b), "\n")
	at, in := -1, -1
	for i, l := range lines {
		rec := ParseRecord(l)
		if !rec.IsValid() {
			continue
		}
		if rec.Equals(target) {
			at = i
		}
		if clearIn && rec.Equals(t.In) && rec.Note != "" {
			in = i
		}
	}
	if at < 0 {
		return fmt.Errorf("session %s not found in %s", target, p)
	}
	lines[at] = withNote(lines[at], text)
	if in >= 0 && in != at {
		lines[in] = withNote(lines[in], "")
	}
	return writeFileAtomic(p, []byte(strings.Join(lines, "")))
}

// withNote replaces the note of a record line, keeping the fields as they
// are written and the line ending.
func withNote(line, note string) string {
	_, end := parseRecordLine(line)
	eol := line[len(strings.TrimRight(line, "\r\n")):]
	s := line[:end]
	if note != "" {
		s += " " + note
	}
	return s + eol
}

// writeFileAtomic writes data next to path, then renames it over path, so
// a crash leaves the old file or the new one, never half of it.
func writeFileAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(name, path)
	}
	if err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("cannot write %s: %w", path, err)
	}
	return nil
}
