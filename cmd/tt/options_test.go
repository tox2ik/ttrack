package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jessevdk/go-flags"

	"github.com/tox2ik/ttrack/model"
)

const posixHint = "build and test with -tags forceposix (GOFLAGS=-tags=forceposix, set in the Makefile)"

// On Windows go-flags uses /x and /x:value unless built with -tags forceposix.
func TestOptionsAreDashed(t *testing.T) {
	var args model.Arguments
	rest, err := flags.NewParser(&args, flags.None).ParseArgs([]string{"-n", "--date", "x"})
	if err != nil || !args.DoDry || args.InStamp != "x" || len(rest) != 0 {
		t.Fatalf("-n and --date x not recognized (err=%v, dry=%v, date=%q, rest=%q); %s",
			err, args.DoDry, args.InStamp, rest, posixHint)
	}

	args = model.Arguments{}
	rest, err = flags.NewParser(&args, flags.None).ParseArgs([]string{"/n"})
	if err != nil || args.DoDry || len(rest) != 1 {
		t.Fatalf("/n was taken as an option, go-flags is in Windows style; %s", posixHint)
	}

	var help bytes.Buffer
	newParser(&model.Arguments{}).WriteHelp(&help)
	if !strings.Contains(help.String(), "-n, --dry") {
		t.Fatalf("help does not show -n, --dry; %s\n%s", posixHint, help.String())
	}
}

func TestCommandsAreNotOptions(t *testing.T) {
	for _, opt := range []string{"--dump", "--edit", "--tui", "--count", "--sum", "--log", "--list", "--mark", "--record", "-d", "-l"} {
		var args model.Arguments
		_, err := flags.NewParser(&args, flags.None).ParseArgs([]string{opt})
		if err == nil {
			t.Errorf("%s is still accepted as an option, commands are bare words", opt)
		}
	}
}

func TestCommandAliases(t *testing.T) {
	for _, c := range model.Commands {
		if c.Name == "help" {
			continue
		}
		for _, w := range append([]string{c.Name}, c.Aliases...) {
			var args model.Arguments
			if !args.SetFlagFromAlias(w) {
				t.Errorf("help lists %q for %s but SetFlagFromAlias does not accept it", w, c.Name)
			}
		}
	}
}
