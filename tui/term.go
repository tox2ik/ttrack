package tui

import (
	"io"
	"os"

	"golang.org/x/term"
)

const (
	enterScreen = "\x1b[?1049h\x1b[?25l\x1b[?2004h" // alternate screen, hide cursor, bracketed paste
	leaveScreen = "\x1b[?2004l\x1b[?25h\x1b[?1049l"
	clearScreen = "\x1b[2J"
)

// terminal is the console the TUI draws on.
type terminal struct {
	in, out   *os.File
	state     *term.State
	restoreOS func()
}

func isTerminal(f *os.File) bool { return term.IsTerminal(int(f.Fd())) }

// openTerminal puts stdin in raw mode and switches stdout to the alternate
// screen. close undoes both.
func openTerminal(in, out *os.File) (*terminal, error) {
	restoreOS, err := prepareConsole(in, out)
	if err != nil {
		return nil, err
	}
	st, err := term.MakeRaw(int(in.Fd()))
	if err != nil {
		restoreOS()
		return nil, err
	}
	t := &terminal{in: in, out: out, state: st, restoreOS: restoreOS}
	_, _ = io.WriteString(out, enterScreen)
	return t, nil
}

func (t *terminal) size() (int, int) {
	w, h, err := term.GetSize(int(t.out.Fd()))
	if err != nil || w <= 0 || h <= 0 {
		return 80, 24
	}
	return w, h
}

func (t *terminal) close() {
	_, _ = io.WriteString(t.out, leaveScreen)
	_ = term.Restore(int(t.in.Fd()), t.state)
	t.restoreOS()
}
