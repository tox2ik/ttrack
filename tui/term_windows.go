package tui

import (
	"io"
	"os"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/sys/windows"
)

// prepareConsole turns on VT processing for the output, so escape codes
// draw instead of printing. term.MakeRaw turns on VT input (arrow keys
// arrive as escape sequences).
func prepareConsole(in, out *os.File) (func(), error) {
	h := windows.Handle(out.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		return nil, err
	}
	want := mode | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING | windows.ENABLE_PROCESSED_OUTPUT
	if err := windows.SetConsoleMode(h, want); err != nil {
		return nil, err
	}
	return func() { _ = windows.SetConsoleMode(h, mode) }, nil
}

// inputReader reads the console as UTF-16 (ReadConsoleW) and returns UTF-8,
// so letters outside the console code page (ø, é, emoji) arrive intact.
// Anything that is not a console is read as it is.
func inputReader(in *os.File) io.Reader {
	h := windows.Handle(in.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) != nil {
		return in
	}
	return &consoleReader{h: h}
}

type consoleReader struct {
	h    windows.Handle
	high uint16 // a high surrogate waiting for its pair
	out  []byte
}

func (r *consoleReader) Read(p []byte) (int, error) {
	for len(r.out) == 0 {
		buf := make([]uint16, 256)
		var n uint32
		if err := windows.ReadConsole(r.h, &buf[0], uint32(len(buf)), &n, nil); err != nil {
			return 0, err
		}
		u := buf[:n]
		if r.high != 0 {
			u = append([]uint16{r.high}, u...)
			r.high = 0
		}
		if len(u) > 0 && utf16.IsSurrogate(rune(u[len(u)-1])) && u[len(u)-1] < 0xdc00 {
			r.high = u[len(u)-1]
			u = u[:len(u)-1]
		}
		for _, c := range utf16.Decode(u) {
			r.out = utf8.AppendRune(r.out, c)
		}
	}
	n := copy(p, r.out)
	r.out = r.out[n:]
	return n, nil
}
