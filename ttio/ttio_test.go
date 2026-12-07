package ttio

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/tox2ik/ttrack/glue"
	"github.com/tox2ik/ttrack/model"
)

var out *os.File


func expectPanic(t *testing.T) {
	if r := recover(); r == nil {
		t.Errorf("Should have panicked. %v", r)
	}
}


// openStamps opens a stamp file and closes it after the test, so Windows can
// remove it when the test file name is reused.
func openStamps(t *testing.T, p string) *os.File {
	f, err := OpenOutputFile(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

// todo: use a memory buffer https://stackoverflow.com/questions/40316052/in-memory-file-for-testing

func TestFirstStamp(t *testing.T) {
	last := identifyLastStamp(os.DevNull)
	if determineNextStamp(last) != "in" {
		t.Errorf("first state must be \"in\"")
	}
}

func TestSecondStamp(t *testing.T) {
	sFile := glue.TestStampFile()
	out = openStamps(t, sFile)
	writeStamp(out, time.Now(), "")
	writeStamp(out, time.Now(), "")
	if identifyLastStamp(sFile) != "out" {
		t.Errorf("out follows in")
	}
}

func TestOutOfSequenceA(t *testing.T) {
	defer expectPanic(t)
	out = openStamps(t, glue.TestStampFile())
	writeStamp(out, time.Now(), "in")
	writeStamp(out, time.Now(), "in")
}

func TestOutOfSequenceB(t *testing.T) {
	defer expectPanic(t)
	out = openStamps(t, glue.TestStampFile())
	writeStamp(out, time.Now(), "out")
	writeStamp(out, time.Now(), "out")
}

func TestInvalidMark(t *testing.T) {
	defer expectPanic(t)
	out = openStamps(t, glue.TestStampFile())
	writeStamp(out, time.Now(), "typo")
}


func TestSupportUtasOut(t *testing.T) {
	glue.WipeTestFiles()
	out = openStamps(t, glue.TestStampFile())
	writeStamp(out, time.Now(), "inn")
	s := writeStamp(out, time.Now(), "ut")
	if ! strings.Contains(s, "out") {
		t.Errorf("should have converted ut to out, inn to in")
	}
}

var ew = bytes.NewBuffer(nil)

func TestHalfHour(t *testing.T) {
	out = openStamps(t, glue.TestStampFile())
	twelve := time.Date(2020, 5, 5, 12, 0, 0, 0, time.UTC)
	writeStamp(out, twelve, "in")
	writeStamp(out, twelve.Add(time.Minute*30), "out")
	_ = out.Sync()
	_, tuples, err := ParseRecordsFile(out, ew)
	assert.Empty(t, err)
	assert.Equal(t, 1800, tuples.Seconds(), "30 min should be 1800 Seconds")
}

func TestOpenCreatesMissingFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "not", "yet", "ttrack")
	t.Setenv("TIMETRACK_DIR", dir)

	f, err := Open(model.Arguments{Stamp: time.Now()})
	if err != nil {
		t.Fatalf("open month file: %v", err)
	}
	defer f.Close()

	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Fatalf("folder %s not created: %v", dir, err)
	}
	if want := monthPath(dir, time.Now()); f.Name() != want {
		t.Errorf("month file %s, want %s", f.Name(), want)
	}
}

func TestUnseekable(t *testing.T) {
	var file *os.File
	defer expectPanic(t)
	if _, _, err := ParseRecordsFile(file, ew); err != nil {
		panic(err)
	}
}

/*
func TestOpenMonth(t *testing.T) {
	month := Open(Arguments{})
	fi, _ := month.Stat()
	fm := fi.Mode().Perm()
	fmt.Printf("%b\n", fm)
	fmt.Printf("%o\n", fm)
	fmt.Printf("%v\n", (fm & 0o200) == 0o200)
	fmt.Printf("%v\n", (fm & 0o020) == 0o020)
	fmt.Printf("%v\n", (fm & 0o002) == 0o002)
	fmt.Printf("%o\n", fm)

	fmt.Printf("---\n")
	fmt.Printf("%4d  %5o  %010b\n", 493, 493, 493)
	fmt.Printf("%4d  %5o  %010b\n", 40,  40,  40)
	fmt.Printf("%4d  %5o  %010b\n", 5,   5,   5)
	fmt.Printf("---------------\n")
	fmt.Printf("%4d  %5o  %010b\n", 0o755, 0o755, 0o755 )
	fmt.Printf("%4d  %5o  %010b\n", 0o50,  0o50,  0o50 )
	fmt.Printf("%4d  %5o  %010b\n", 0o5,   0o5,   0o5 )
	fmt.Printf("---------------\n")

	fmt.Printf("%4d  %5o  %010b\n", 1<<uint(0), 1<<uint(0), 1<<uint(0))
	fmt.Printf("%4d  %5o  %010b\n", 1<<uint(1), 1<<uint(1), 1<<uint(1))
	fmt.Printf("%4d  %5o  %010b\n", 1<<uint(2), 1<<uint(2), 1<<uint(2))

}
*/
