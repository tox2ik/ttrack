package model

import (
	"strings"
	"time"
)

// Arguments holds the parsed command line. The tagged fields are options
// (-n/--dry, -a/--date, ...); the command fields are set from bare words by
// SetFlagFromAlias and carry no-flag so go-flags does not expose them.
type Arguments struct {
	DoDry         bool      `short:"n" long:"dry"  description:"Dry run, do not write anything"`
	InStamp       string    `short:"a" long:"date" description:"Time to record" value-name:"DATE-TIME"`
	Message       string    `short:"m" long:"message" description:"Note for the session the stamp closes (or opens)" value-name:"TEXT"`
	NoNote        bool      `short:"N" long:"no-note" description:"Do not ask for a note after signing out"`
	ShowVersion   bool      `short:"V" long:"version" description:"Print the version and exit"`
	Filters       []string  `no-flag:"true"`
	DoTags        bool      `no-flag:"true"`
	DoDump        bool      `no-flag:"true"`
	DoEdit        bool      `no-flag:"true"`
	DoInteractive bool      `no-flag:"true"`
	DoCount       bool      `no-flag:"true"`
	DoSumPerDay   bool      `no-flag:"true"`
	DoLog         bool      `no-flag:"true"`
	DoList        bool      `no-flag:"true"`
	DoMark        bool      `no-flag:"true"`
	Mark          string    `no-flag:"true"`
	Stamp         time.Time `no-flag:"true"`
	OutPath       string    `no-flag:"true"`
}

// Command describes a bare-word command for the help output.
type Command struct {
	Name        string
	Aliases     []string
	Description string
}

// Commands lists the bare-word commands understood by SetFlagFromAlias
// (plus help), in help order.
var Commands = []Command{
	{"in", nil, "Sign in"},
	{"out", nil, "Sign out"},
	{"mark", nil, "Sign out and back in"},
	{"log", []string{"l"}, "Note what the last session was for"},
	{"count", []string{"c"}, "Count stamps"},
	{"sum", []string{"s", "cc"}, "Count average per day"},
	{"list", []string{"ls", "t"}, "List sessions with their notes"},
	{"tags", []string{"tg"}, "Hours per @project and #tag"},
	{"dump", []string{"d", "ll", "l1"}, "Dump records file"},
	{"edit", []string{"e"}, "Edit with external editor"},
	{"tui", []string{"ui", "i"}, "Start interactive editor"},
	{"help", []string{"h"}, "Show this help"},
}

func (a *Arguments) SetFlagFromAlias(head string) bool {
	switch head {
	case "tui", "ui", "i":
		a.DoInteractive = true
	case "e":
		fallthrough
	case "edit":
		a.DoEdit = true
	case "count", "c":
		a.DoCount = true
	case "sum", "s", "cc":
		a.DoCount = true
		a.DoSumPerDay = true
	case "mark":
		a.DoMark = true

	case "log", "l":
		a.DoLog = true
	case "in", "out":
		a.Mark = head

	case "dump", "d", "ll", "l1":
		a.DoDump = true

	case "list", "ls", "t":
		a.DoList = true
	case "tags", "tg":
		a.DoTags = true
	default:
		return false
	}
	return true

}

// The default action is to add a stamp (in or out)
func (a Arguments) DoAddStamp() bool {
	return !(a.DoInteractive || a.DoCount || a.DoLog || a.DoTags) && !a.Stamp.IsZero()
}

func (a Arguments) DoCountCurrentMonth() bool {
	return a.DoCount && len(a.OutPath) == 0

}

func (a Arguments) IsStamp(head string) bool {
	// : should be regex [0-9]:[0-9]
	cons := strings.Contains
	return !cons(head, "/") && (cons(head, ":") ||
		strings.HasSuffix(head, " ago") ||
		cons(head, "now") ||
		cons(head, "hour") ||
		cons(head, "hours") ||
		cons(head, "second") ||
		cons(head, "seconds") ||
		cons(head, "tomorrow") ||
		cons(head, "yesterday") ||
		cons(head, "minute") ||
		cons(head, "years") ||
		cons(head, "year") ||
		cons(head, "days") ||
		cons(head, "day"))
}

func (a *Arguments) ResetTime() {
	a.Stamp = time.Time{}
	a.InStamp = ""
}
