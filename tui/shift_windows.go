package tui

import "golang.org/x/sys/windows"

var getAsyncKeyState = windows.NewLazySystemDLL("user32.dll").NewProc("GetAsyncKeyState")

// shiftHeld asks the keyboard, since a console sends the same byte for
// ctrl+a and ctrl+shift+a. It only sees a keyboard attached to this machine.
func shiftHeld() bool {
	const vkShift = 0x10
	r, _, _ := getAsyncKeyState.Call(vkShift)
	return r&0x8000 != 0
}
