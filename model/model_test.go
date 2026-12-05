package model

import (
	"bytes"
	"strings"
	"testing"
)

func TestReportHoursHumanNotes(t *testing.T) {
	tt := Tuples{Items: []Tuple{{
		Day:     "2025-12-05",
		Seconds: 5400,
		In:      Record{Mark: "in", Day: "2025-12-05", Time: "09:00:00", Stamp: 1764925200},
		Out:     Record{Mark: "out", Day: "2025-12-05", Time: "10:30:00", Stamp: 1764930600},
	}}}
	var b bytes.Buffer
	if err := tt.ReportHoursHumanNotes(&b, map[int64]string{1764925200: "sprint planning"}); err != nil {
		t.Fatal(err)
	}
	first := strings.SplitN(b.String(), "\n", 2)[0]
	if want := "2025-12-05   09:00 - 10:30    1:30  sprint planning"; first != want {
		t.Errorf("got  %q\nwant %q", first, want)
	}
}

func TestReportEmptyMonth(t *testing.T) {
	var b bytes.Buffer
	if err := (Tuples{}).ReportHoursHuman(&b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "average:  0:00") {
		t.Errorf("empty month:\n%s", b.String())
	}
}

func TestTuple_IsValid(t *testing.T) {

	bad := [][]Record{
		{

			{Mark: "in:", Day: "", Time: "", Stamp: 1},
			{Mark: "out", Day: "", Time: "", Stamp: 1},
		},
	}

	for i, rr := range bad {

		tuple := Tuple{
			Day:     rr[0].Day,
			Seconds: rr[1].Stamp - rr[0].Stamp,
			In:      rr[0],
			Out:     rr[1],
		}

		if tuple.IsValid() {
			t.Errorf("All tuples are bad in this test!\n(%d) %s", i, tuple)

		}


	}

}
