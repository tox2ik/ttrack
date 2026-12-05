// Package tui is the interactive view of tt (`tt tui`, `tt ui`, `tt i`):
// this month's sessions, with keys to stamp, note, delete and swap.
//
// model.go holds the state, update.go the keys, view.go the drawing and
// presentation.go the three lists (sessions, hours per day, records).
package tui

import (
	"errors"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/term"

	"genja.org/ttrack/model"
)

// ErrNoTerminal is returned by Run when stdin or stdout is not a console.
var ErrNoTerminal = errors.New("tui needs a terminal: stdin and stdout must be a console " +
	"(in mintty use ConPTY, e.g. MSYS=enable_pcon, or start tt through winpty)")

// Run shows the TUI until the user quits.
func Run(args model.Arguments) error {
	if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) {
		return ErrNoTerminal
	}
	_, err := tea.NewProgram(New(args), tea.WithAltScreen()).Run()
	return err
}
