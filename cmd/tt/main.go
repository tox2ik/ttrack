package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	. "github.com/tox2ik/ttrack/model"
	"github.com/tox2ik/ttrack/ttio"
	"github.com/tox2ik/ttrack/tui"
)

// version is set at build time: -ldflags "-X main.version=v1.2.3".
var version = "dev"

func main() {
	args := ParseArgs(os.Args[1:])
	if args.ShowVersion {
		fmt.Println("tt", version)
		return
	}
	if err := mainAct(args, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "tt: %v\n", err)
		os.Exit(1)
	}
}

var ew = os.Stderr

// canAsk says whether tt may open the TUI to ask for a note; noteTUI does
// it. Tests replace both.
var (
	canAsk  = tui.IsTerminal
	noteTUI = tui.RunNote
)

func mainAct(args Arguments, ow io.Writer) (err error) {

	var tuples Tuples
	if args.DoSumPerDay || args.DoCount || args.DoList || args.DoDump || args.DoTags {
		_, tuples, err = ttio.ParseRecords(args, ew)
		if err != nil {
			return
		}
		tuples = tuples.Filter(args.Filters)
	}

	{
		if args.DoList {
			err = tuples.ReportHoursHuman(ow)
			return
		}
		if args.DoTags {
			err = tuples.ReportTags(ow)
			return
		}
		if args.DoDump {
			var f *os.File
			if f, err = ttio.Open(args); err != nil {
				return
			}
			f.Close()
			var bb []byte
			bb, err = os.ReadFile(f.Name())
			_,_ = ow.Write(bb)
			return
		}

		if args.DoSumPerDay {
			args.DoCount = true
			err = tuples.ReportHoursPerDay(ow)
			return
		}

		if args.DoCount {
			err = tuples.ReportHours(ow)
			return
		}

		if err != nil {
			return
		}

	}
	stamped, closing := false, false
	if args.DoMark {
		if err = ttio.MarkSession(args, ew); err != nil {
			return
		}
		stamped, closing = true, true
	} else if args.DoAddStamp() {
		var stampLine string
		if stampLine, err = ttio.AddStamp(args, ew); err != nil {
			return
		}
		stamped, closing = true, strings.HasPrefix(stampLine, "out:")
	}
	if stamped {
		if err = afterStamp(args, closing, ow); err != nil {
			return
		}
	}

	{

		if args.DoEdit {
			out := []byte{}
			var stampsFile *os.File
			if stampsFile, err = ttio.Open(args); err != nil {
				return
			}
			stampsFile.Close()
			edComm := ""
			edArg := []string{}

			editor := strings.TrimSpace(os.Getenv("EDITOR"))
			if strings.Contains(editor, " ") {
				ed := strings.Split(editor, " ")
				if len(ed) >= 1 {
					edComm = ed[0]
					edArg = ed [1:]
				} else if len(ed) == 1 {
					edComm = ed[0]
				}
			} else {
				edComm = editor
			}
			edArg = append(edArg, stampsFile.Name(), "+333")
			out, err = exec.Command(edComm, edArg...).Output()
			if err != nil {
				_,_ = ow.Write([]byte(err.Error()))
			}
			_,_ = ow.Write(out)
		}
	}


	if args.DoInteractive {
		err = tui.Run(args)
	}


	if args.DoLog && !stamped {
		err = noteLast(args)
	}
	return err

}

// afterStamp prints the length of the session a stamp closed, then notes
// it: with -m right away, otherwise by asking in the TUI when there is a
// terminal. -m on a stamp-in notes the session it opens.
func afterStamp(args Arguments, closing bool, ow io.Writer) error {
	_, tuples, err := ttio.ParseRecords(args, io.Discard)
	if err != nil || len(tuples.Items) == 0 {
		return err
	}
	session := tuples.Last()
	if closing {
		var ok bool
		if session, ok = tuples.LastClosed(); !ok {
			return nil
		}
		fmt.Fprintln(ow, session.FormatDur())
	}
	switch {
	case args.Message != "":
		return ttio.SetNote(args, session, args.Message)
	case closing && !args.NoNote && !args.DoDry && canAsk():
		return noteTUI(args, session)
	}
	return nil
}

// noteLast is `tt log`: note the last session, with -m or in the TUI.
func noteLast(args Arguments) error {
	_, tuples, err := ttio.ParseRecords(args, io.Discard)
	if err != nil {
		return err
	}
	if len(tuples.Items) == 0 {
		return fmt.Errorf("no sessions to note in %s", ttio.RecordsPath(args))
	}
	if args.Message != "" {
		return ttio.SetNote(args, tuples.Last(), args.Message)
	}
	if !canAsk() {
		return tui.ErrNoTerminal
	}
	return noteTUI(args, tuples.Last())
}

