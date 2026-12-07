package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jessevdk/go-flags"

	. "github.com/tox2ik/ttrack/model"
	"github.com/tox2ik/ttrack/ttio"
)

// newParser builds the option parser. Build with -tags forceposix so the
// options are -n/--dry on Windows too, instead of go-flags' /n and /dry.
func newParser(args *Arguments) *flags.Parser {
	p := flags.NewParser(args, flags.HelpFlag|flags.PassDoubleDash)
	p.Name = "tt"
	p.Usage = "[OPTIONS] [COMMAND] [DATE-TIME] [RECORDS-FILE]\n\n" + commandsHelp()
	return p
}

func commandsHelp() string {
	var b strings.Builder
	b.WriteString("Commands:\n")
	for _, c := range Commands {
		aliases := ""
		if len(c.Aliases) > 0 {
			aliases = "(" + strings.Join(c.Aliases, ", ") + ")"
		}
		fmt.Fprintf(&b, "  %-6s %-12s %s\n", c.Name, aliases, c.Description)
	}
	b.WriteString("\n  Without a command, tt stamps in or out at the current time.")
	return b.String()
}

func ParseArgs(argv []string) Arguments {

	args := Arguments{}
	p := newParser(&args)
	rest, err := p.ParseArgs(argv)
	ferr, ok := err.(*flags.Error)
	if ok && ferr.Type == flags.ErrHelp {
		printHelp(p)
		os.Exit(0)
	} else
	if err != nil {
		fmt.Printf("Nope: %s\n", err)
		os.Exit(1)
	}

	interpArgs(rest, &args)
	return args
}

func interpArgs(argv []string, arg *Arguments) {
	date := ""
	tail := argv

	for len(tail) > 0 {
		head := strings.ToLower(tail[0])
		tail = tail[1:]

		// before IsStamp: "tag:x" has a colon, "#days" has "day"
		if IsFilterWord(head) {
			arg.Filters = append(arg.Filters, head)
			continue
		}
		if arg.IsStamp(head) {
			date = head
			continue
		}

		switch head {
		case "h", "help":
			dieHelp()
		default:
			if ! arg.SetFlagFromAlias(head) {
				arg.OutPath = head
			}
		}

	}

	if len(arg.InStamp) > 0 && len(date) == 0 {
		date = arg.InStamp
	}

	if len(date) > 0 {
		argStamp, _ := ttio.ParseDate(date)
		arg.Stamp = argStamp
	} else {
		// the default action is to stamp in or out at the current time.
		// zero := a.Stamp
		// a.Stamp = time.Now()
		// if a.DoCount {
		// 	a.Stamp = zero
		// }
		if ! arg.DoCount {
			arg.Stamp = time.Now()
		}
	}

	if arg.DoCountCurrentMonth() {
		arg.Stamp = time.Now() // count from current-month-file
	}
}

func dieHelp() {
	printHelp(newParser(&Arguments{}))
	os.Exit(0)
}

func printHelp(p *flags.Parser) {
	p.WriteHelp(os.Stdout)
	additionalHelp()
}

func additionalHelp() {
	fmt.Printf(`
Commands are bare words, the aliases in parentheses work as well,
e.g. 'tt log' or 'tt s'. Only the options take dashes.

DATE-TIME (positional or with --date) understands:
- hh:mm[:ss] and yyyy-mm-dd hh:mm:ss
- today, yest|yesterday
- relative: '10 min ago', --date=-10m, --date=+1h, '2 days ago'
- anything else GNU 'date -d' accepts

Notes: signing out in a terminal opens the TUI and asks what the session
was for (-m TEXT gives it right away, -N skips it). A note is the text after
the stamp in the records file; @project, @project/subtask and #tag words in
it work as filters for list, sum, count and tags, e.g.
  tt ls @ttrack        tt sum '#debug'        tt tags        tt -m "standup @ops"
`)
}
