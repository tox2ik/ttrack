package ttio

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	. "genja.org/ttrack/glue"
	. "genja.org/ttrack/model"
)

func ParseRecords(args Arguments, ew io.Writer) ([]Record, Tuples, error) {
	file, err := Open(args)
	if err != nil {
		return nil, Tuples{Items: make([]Tuple, 0)}, err
	}
	defer file.Close()
	return ParseRecordsFile(file, ew)
}

func ParseRecordsFile(file *os.File, ew io.Writer) ([]Record, Tuples, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, Tuples{Items: make([]Tuple, 0)}, err
	}
	scanner := bufio.NewScanner(file)
	records := make([]Record, 0)
	for scanner.Scan() {
		rec := ParseRecord(scanner.Text())
		if rec.IsValid() {
			records = append(records, rec)
		}

	}
	day := "1970-01-01"
	allTuples := make([]Tuple, 0)
	in := int64(0)
	var last Record
	for i, rec := range records {
		if rec.IsIn() {
			last = rec
			day = rec.Day
			in = rec.Stamp
		}

		if rec.IsOut() {
			if day != rec.Day {
				// todo: should support over-midnight stamps
				fmt.Fprintf(ew, "warn: day mismatch for Record: %d (%s,%s)\n", i, day, rec.Day)
			}
			allTuples = append(allTuples, Tuple{
				Day:     day,
				Seconds: rec.Stamp - in,
				In:      last, // Unnecessary to keep reference here.
				Out:     rec,  // Should just set isValid if both present.
			})
			day = ""
		}
	}

	if len(records)%2 != 0 {
		fmt.Fprintf(ew, "file contains unfinished stamps\n")
		lastRec := records[len(records)-1]
		if lastRec.IsValid() && lastRec.IsIn() {
			lastTup := Tuple{
				In:      lastRec,
				Out:     Record{Mark: "out", Day: lastRec.Day, Time: " ... "},
				Seconds: time.Now().Unix() - lastRec.Stamp,
				Day:     lastRec.Day }
			allTuples = append(allTuples, lastTup)
		}
	}
	return records, Tuples{Items: allTuples}, nil
}

func ParseRecord(line string) Record {
	line = strings.ReplaceAll(line, "  ", " ")
	line = strings.Trim(line, " ")
	fields := strings.Split(line, " ")
	if len(fields) >= 4 {
		ts := int64(0)
		if u64, err := strconv.ParseUint(fields[3], 10, 32); err == nil {
			ts = int64(u64)
		} else {
			Debug("Bad integer in line %s: %s. Error; %s", line, fields[3], err)
		}
		return Record{
			Mark:  strings.ToLower(strings.Replace(fields[0], ":", "", 1)),
			Day:   fields[1],
			Time:  fields[2],
			Stamp: ts}
	}
	return Record{}
}

// Open a file with records. The error names the records file.
func Open(args Arguments) (*os.File, error) {
	var out *os.File
	var err error
	recPath := args.OutPath
	if len(recPath) > 0 {
		out, err = OpenOutputFile(recPath)
	} else {
		recPath = monthPath(storageFolder(""), args.Stamp)
		out, err = OpenCurrentMonthOutputFile(args.Stamp)
	}
	if err != nil {
		return nil, fmt.Errorf("cannot open records file %s: %w", recPath, err)
	}
	return out, nil
}

// storageFolder picks the records folder: ttdir, TIMETRACK_DIR, HOME (or
// USERPROFILE)/ttrack, or the temp dir.
func storageFolder(ttdir string) string {
	if len(ttdir) > 0 {
		return ttdir
	}
	if direnv := os.Getenv("TIMETRACK_DIR"); len(direnv) > 0 {
		return direnv
	}
	home := os.Getenv("HOME")
	if len(home) == 0 {
		home, _ = os.UserHomeDir()
	}
	if len(home) > 0 {
		return filepath.Join(home, "ttrack")
	}
	return filepath.Join(os.TempDir(), "ttrack")
}

// createStorageFolder returns the records folder, creating it when missing.
func createStorageFolder(ttdir string) (string, error) {
	ttdir = storageFolder(ttdir)
	if err := os.MkdirAll(ttdir, 0775); err != nil {
		return ttdir, err
	}
	return ttdir, nil
}

func monthPath(folder string, t time.Time) string {
	return filepath.Join(folder, strings.ToLower(t.Format("Jan")))
}

// write to an existing file. Ask to create a new file
func OpenOutputFile(fPath string) (*os.File, error) {

	exe := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
	isTest := strings.HasPrefix(exe, "___Test") || strings.HasSuffix(exe, ".test")
	isInteractive := os.Getenv("tt_yes") == ""

	if isInteractive && ! isTest {
		if ! IsExists(fPath) {
			yes := "no"
			fmt.Printf("Really write to %s?\nyes/no: ", fPath)
			rd := bufio.NewReader(os.Stdin)
			input, _ := rd.ReadString('\n')
			yes = strings.ToLower(strings.TrimRight(input, "\r\n"))

			if ! (yes == "yes" || yes == "y") {
				println("aborting. (set tt_yes=1 to skip this question)")
				os.Exit(0)
			}
		}
	}

	var out, err = os.OpenFile(fPath, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0755)
	return out, err
}

func OpenCurrentMonthOutputFile(t time.Time) (*os.File, error) {
	folder, err := createStorageFolder("")
	if err != nil {
		return nil, err
	}
	return os.OpenFile(monthPath(folder, t), os.O_RDWR|os.O_APPEND|os.O_CREATE, 0755)
}

func AppendLog(args Arguments, ew io.Writer) error {
	_, tuples, err := ParseRecords(args, ew)
	if err != nil {
		return err
	}

	records, err := Open(args)
	if err != nil {
		return err
	}
	records.Close()
	logPath := path.Join(path.Dir(records.Name()), path.Base(records.Name())) + ".log"

	logFile, _ := OpenOutputFile(logPath)
	logFile.WriteString(fmt.Sprintf("%s: describe activity...\n", tuples.Last().FormatDur()))
	lines := fileAsArray(logFile)
	for i := 3; i >= 1; i-- {
		if len(lines) >= i {
			fmt.Println(lines[len(lines)-i])
		}
	}

	fmt.Fprintf(ew, "%s\n", logPath)
	_ = RunEditor(logPath)
	_ = exec.Command("reset").Run()
	return nil
}

func fileAsArray(file *os.File) []string {
	lines := make([]string, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func AddStamp(args Arguments, w io.Writer) (string, error) {
	stampsFile, err := Open(args)
	if err != nil {
		return "", err
	}
	if args.DoDry {
		stampsFile.Close()
		return "", fmt.Errorf("add dry not implemented")
	}
	stampLine := writeStamp(stampsFile, args.Stamp, args.Mark)
	stampsFile.Close()
	fmt.Fprintf(w, "%s -> %s\n", stampLine, stampsFile.Name())
	return stampLine, nil
}

func MarkSession(args Arguments, ew io.Writer) error {
	stampsFile, err := Open(args)
	if err != nil {
		return err
	}
	if args.DoDry {
		Die(fmt.Errorf("mark dry not implemented"))
	}
	writeStamp(stampsFile, args.Stamp, "out")
	writeStamp(stampsFile, args.Stamp, "in")
	stampsFile.Close()
	if args.DoLog {
		return AppendLog(args, ew)
	}
	return nil
}

func writeStamp(out *os.File, stamp time.Time, mark string) string {
	// fmt.Printf("writeStamp(%s, %s, %s)\n", out.Name(), stamp.Format(time.RFC3339), mark)
	var err error
	mark = normalizeMark(mark)
	if len(mark) == 0 {
		lastMark := identifyLastStamp(out.Name())
		mark = determineNextStamp(lastMark)
	} else if mark == "in" || mark == "out" {
		err = enforceSequence(mark, out)
		Die(err)
	} else {
		panic(errors.New(fmt.Sprintf("Invalid Stamp-Mark %s", mark)))
	}

	stampLine := formatTime(stamp, mark)
	_, err = out.WriteString(stampLine + "\n")
	Die(err)
	out.Sync()
	return stampLine
}

func RemoveFileRecord(args Arguments, rm Record) error {
	stampsFile, err := Open(args)
	if err != nil {
		return err
	}
	scanner := bufio.NewScanner(stampsFile)
	j := -1
	i := 0
	for scanner.Scan() {
		txt := scanner.Text()
		rec := ParseRecord(txt)
		i++
		if rec.IsValid() && rec.Equals(rm) {
			j = i
		}
	}
	stampsFile.Close()
	if j >= 0 {
		err := removeLines(stampsFile.Name(), j, 1)
		Die(err)

	}
	return nil
}

func removeLines(fn string, start, n int) (err error) {
	skipLines := func(b []byte, n int) ([]byte, bool) {
		for ; n > 0; n-- {
			if len(b) == 0 {
				return nil, false
			}
			x := bytes.IndexByte(b, '\n')
			if x < 0 {
				x = len(b)
			} else {
				x++
			}
			b = b[x:]
		}
		return b, true
	}
	if start < 1 {
		return errors.New("invalid request.  line numbers start at 1.")
	}
	if n < 0 {
		return errors.New("invalid request.  negative number to remove.")
	}
	var f *os.File
	if f, err = os.OpenFile(fn, os.O_RDWR, 0); err != nil {
		return
	}
	defer func() {
		if cErr := f.Close(); err == nil {
			err = cErr
		}
	}()
	var b []byte
	if b, err = ioutil.ReadAll(f); err != nil {
		return
	}
	cut, ok := skipLines(b, start-1)
	if !ok {
		return fmt.Errorf("less than %d lines", start)
	}
	if n == 0 {
		return nil
	}
	tail, ok := skipLines(cut, n)
	if !ok {
		return fmt.Errorf("less than %d lines after line %d", n, start)
	}
	t := int64(len(b) - len(cut))
	if err = f.Truncate(t); err != nil {
		return
	}
	if len(tail) > 0 {
		_, err = f.WriteAt(tail, t)
	}
	return
}

// in : 2007-03-04 12:20:00 1173010800
// out: 2007-03-04 12:20:00 1173010800
func formatTime(t time.Time, mark string) string {
	if mark == "" {
		mark = "in"
	}
	return fmt.Sprintf("%-4s %d-%02d-%02d %02d:%02d:%02d %d",
		mark+":",
		t.Year(), t.Month(), t.Day(),
		t.Hour(), t.Minute(), t.Second(),
		t.Unix())
}

func normalizeMark(mark string) string {
	r := mark
	switch mark {
	case "inn":
		r = "in"
	case "ut":
		r = "out"
	case "out":
		r = "out"
	case "in":
		r = "in"
	}
	return r
}

func determineNextStamp(mark string) string {
	var r string
	switch mark {
	case "in":
		r = "out"
	case "out":
		r = "in"
	case "":
		r = "in"
	}
	return r
}

func enforceSequence(requestedMark string, out *os.File) error {
	last := identifyLastStamp(out.Name())
	if requestedMark != "in" && requestedMark != "out" {
		return errors.New(fmt.Sprintf("Unrecognized marker: %s", requestedMark))
	}
	if requestedMark == last {
		msg := fmt.Sprintf(
			"invalid in/out sequence %s -> %s;\n    - end the last session or start a new one first",
			last,
			requestedMark)
		return errors.New(msg)
	}
	return nil
}

// if last marker==out: ... => out
// if last marker==in : ... => in
// if no records        ... => in
func identifyLastStamp(path string) string {
	var out *os.File
	var err error
	var colon int
	var lastLn int
	if len(path) > 0 {
		out, err = os.Open(path)
		Die(err)
		defer out.Close()
	}
	stat, _ := os.Stat(path)
	o := make([]byte, stat.Size())
	_, err = out.Read(o)
	lastIndex := int(stat.Size() - 1)

	if lastIndex <= 0 {
		return "" //  first Record is always in? ... maybe
	}
	if lastIndex >= 2 {
		for lastLn = lastIndex; lastLn > -1; {
			if o[lastLn] == 10 && lastLn != lastIndex {
				break
			}
			lastLn--
		}
		if lastLn == -1 {
			lastLn = 0
			colon = 1
		} else {
			colon = lastLn
		}
		for ; colon < lastIndex && colon >= 0; {
			if o[colon] == 58 {
				break
			}
			colon++
		}
		if colon > lastLn {
			return strings.Trim(string(o[lastLn:colon]), "\n")
		}
	}
	return "in"
}
