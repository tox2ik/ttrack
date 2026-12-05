package ttio

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	. "genja.org/ttrack/model"
)

// LogPath is the log file next to the records file: <records>.log
// (e.g. ~/ttrack/dec.log). It does not create anything.
func LogPath(args Arguments) string {
	if len(args.OutPath) > 0 {
		return args.OutPath + ".log"
	}
	return monthPath(storageFolder(""), args.Stamp) + ".log"
}

// FormatNote is the log line of a note on a session:
//
//	<in-unix-stamp> <yyyy-mm-dd> <hh:mm>-<hh:mm> (<h.hh>h) <text>
//
// Line breaks in text become spaces. An open session has `..` as its end.
func FormatNote(t Tuple, text string) string {
	out := ".."
	if t.Out.IsValid() {
		out = hhmm(t.Out.Time)
	}
	return fmt.Sprintf("%d %s %s-%s (%.2fh) %s",
		t.In.Stamp, t.In.Day, hhmm(t.In.Time), out,
		float64(t.Seconds)/3600, CleanNote(text))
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

// AppendNote appends a note for the session t to the log file. An empty text
// clears the note (the newest line wins).
func AppendNote(args Arguments, t Tuple, text string) error {
	if t.In.Stamp <= 0 {
		return fmt.Errorf("session has no in-stamp to note")
	}
	if _, err := createStorageFolder(""); err != nil && len(args.OutPath) == 0 {
		return err
	}
	p := LogPath(args)
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		return fmt.Errorf("cannot open log file %s: %w", p, err)
	}
	if _, err = f.WriteString(FormatNote(t, text) + "\n"); err != nil {
		_ = f.Close()
		return fmt.Errorf("cannot write log file %s: %w", p, err)
	}
	return f.Close()
}

// ReadNotes maps the in-stamp of each noted session to its newest note.
// Lines that do not start with an integer stamp (e.g. from `tt log`) are
// skipped. A missing log file has no notes.
func ReadNotes(args Arguments) (map[int64]string, error) {
	notes := map[int64]string{}
	p := LogPath(args)
	f, err := os.Open(p)
	if os.IsNotExist(err) {
		return notes, nil
	}
	if err != nil {
		return notes, fmt.Errorf("cannot read log file %s: %w", p, err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		stamp, text, ok := ParseNote(sc.Text())
		if !ok {
			continue
		}
		if text == "" {
			delete(notes, stamp)
		} else {
			notes[stamp] = text
		}
	}
	return notes, sc.Err()
}

// ParseNote splits a note line into the in-stamp and the text. ok is false
// for lines that do not start with an integer stamp.
func ParseNote(line string) (stamp int64, text string, ok bool) {
	line = strings.TrimRight(line, "\r")
	head, rest, _ := strings.Cut(line, " ")
	stamp, err := strconv.ParseInt(head, 10, 64)
	if err != nil || stamp <= 0 {
		return 0, "", false
	}
	// skip "<day> <hh:mm>-<hh:mm> (<h.hh>h)" when present
	fields := strings.SplitN(rest, " ", 4)
	if len(fields) >= 3 && strings.HasPrefix(fields[2], "(") && strings.HasSuffix(fields[2], "h)") {
		if len(fields) == 4 {
			return stamp, strings.TrimSpace(fields[3]), true
		}
		return stamp, "", true
	}
	return stamp, strings.TrimSpace(rest), true
}
