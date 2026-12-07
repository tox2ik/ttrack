package ttio

import (
	"fmt"
	"os"
	"strings"
	"time"

	. "github.com/tox2ik/ttrack/model"
)

// Retime moves the record Rec to the time To.
type Retime struct {
	Rec Record
	To  time.Time
}

// SetTimes rewrites day, time and unix stamp of the given records. Notes and
// all other lines keep their bytes. Nothing is written when one of the
// records is not in the file, or on a dry run.
func SetTimes(args Arguments, changes []Retime) error {
	if args.DoDry || len(changes) == 0 {
		return nil
	}
	p := RecordsPath(args)
	b, err := os.ReadFile(p)
	if err != nil {
		return fmt.Errorf("cannot read records file %s: %w", p, err)
	}
	lines := strings.SplitAfter(string(b), "\n")
	done := make([]bool, len(changes))
	for i, l := range lines {
		rec, end := parseRecordLine(l)
		if !rec.IsValid() {
			continue
		}
		for j, c := range changes {
			if !done[j] && rec.Equals(c.Rec) {
				lines[i] = formatTime(c.To, rec.Mark) + l[end:]
				done[j] = true
				break
			}
		}
	}
	for j, ok := range done {
		if !ok {
			return fmt.Errorf("record %s not found in %s", changes[j].Rec, p)
		}
	}
	return writeFileAtomic(p, []byte(strings.Join(lines, "")))
}
