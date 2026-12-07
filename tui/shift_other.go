//go:build !windows

package tui

// shiftHeld cannot be known from a terminal here: use alt+a and alt+x.
func shiftHeld() bool { return false }
