// Package tui is the interactive view of tt (`tt tui`, `tt ui`, `tt i`):
// this month's sessions, with keys to stamp, note, delete and swap.
//
// It draws with plain ANSI escape codes on golang.org/x/term, no TUI
// library: term*.go hold the console setup, keys.go turns bytes into keys,
// input.go is the one-line editor, model.go the state, update.go the keys,
// view.go the drawing and presentation.go the three lists.
package tui

import (
	"errors"
	"io"
	"os"
	"strings"
	"time"

	"github.com/tox2ik/ttrack/model"
)

// ErrNoTerminal is returned by Run when stdin or stdout is not a console.
var ErrNoTerminal = errors.New("tui needs a terminal: stdin and stdout must be a console " +
	"(in mintty use ConPTY, e.g. MSYS=enable_pcon, or start tt through winpty)")

// IsTerminal says whether stdin and stdout are a console the TUI can use.
func IsTerminal() bool { return isTerminal(os.Stdin) && isTerminal(os.Stdout) }

// Run shows the TUI until the user quits.
func Run(args model.Arguments) error {
	if !IsTerminal() {
		return ErrNoTerminal
	}
	return loop(New(args), os.Stdin, os.Stdout)
}

// RunNote opens the TUI on session t with the note input open, prefilled
// with its note. Enter and Esc save and quit;
// Ctrl+C drops the text and leaves the TUI open.
func RunNote(args model.Arguments, t model.Tuple) error {
	if !IsTerminal() {
		return ErrNoTerminal
	}
	return loop(NewNote(args, t), os.Stdin, os.Stdout)
}

// resizePoll is how often the window size is checked between keys.
const resizePoll = 250 * time.Millisecond

// loop runs m on the terminal: read keys, update, draw, until m quits.
func loop(m *Model, in, out *os.File) error {
	t, err := openTerminal(in, out)
	if err != nil {
		return err
	}
	defer t.close()

	keys := make(chan []Key)
	errs := make(chan error, 1)
	go func() {
		r := inputReader(in)
		var kr keyReader
		buf := make([]byte, 4096)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				keys <- kr.feed(buf[:n], true)
			}
			if err != nil {
				errs <- err
				return
			}
		}
	}()

	w, h := t.size()
	m.Resize(w, h)
	last := ""
	tick := time.NewTicker(resizePoll)
	defer tick.Stop()
	for {
		if m.clearScreen {
			m.clearScreen = false
			last = ""
			_, _ = io.WriteString(out, clearScreen)
		}
		if frame := render(m.View()); frame != last {
			_, _ = io.WriteString(out, frame)
			last = frame
		}
		select {
		case ks := <-keys:
			for _, k := range ks {
				if (k.Name == "ctrl+a" || k.Name == "ctrl+x") && shiftHeld() {
					k.Name = "ctrl+shift+" + k.Name[len("ctrl+"):]
				}
				if m.Update(k) {
					return nil
				}
			}
		case err := <-errs:
			return err
		case <-tick.C:
		}
		if nw, nh := t.size(); nw != w || nh != h {
			w, h = nw, nh
			m.Resize(w, h)
		}
	}
}

// render turns a view into one write: home, every line cleared to its end,
// and everything below the last line cleared.
func render(view string) string {
	lines := strings.Split(view, "\n")
	return "\x1b[H" + strings.Join(lines, "\x1b[K\r\n") + "\x1b[K\x1b[J"
}
