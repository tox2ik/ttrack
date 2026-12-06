//go:build !windows

package tui

import (
	"io"
	"os"
)

// prepareConsole has nothing to do outside Windows: terminals speak VT and
// UTF-8 already.
func prepareConsole(in, out *os.File) (func(), error) { return func() {}, nil }

func inputReader(in *os.File) io.Reader { return in }
