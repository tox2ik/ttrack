package tui

const helpHint = "? or F1 back"

// helpLines is the screen of "?" and F1.
var helpLines = []string{
	"h l, arrows, tab   cell: date, in, out        0 $  first, last cell",
	"j k, 5j, gg, G     row                        ^D ^U ^F ^B  pages",
	"/                  narrow; up/down, enter     n N  next, previous",
	"",
	"^A ^X              +/- a day or a minute      3^A  three",
	"^Shift+A/X, alt+a/x  +/- a month or an hour",
	"enter              type the cell (yyyy-mm-dd, hh:mm)",
	"e a A, i I         note, cursor at end, start",
	"cc S               new note",
	"",
	"o / O              stamp now / at a typed time",
	"dd D del, 3dd      mark for deletion          u  undo",
	".                  repeat delete or appended note text",
	"w, :w              write changes and deletions",
	"q esc ZZ :wq       write and quit",
	"ZQ :q! ^C          quit without writing",
	"v  views   s  swap   K  details   t  status",
	"",
	"? or F1 closes this help",
}

// helpKey handles keys while the help is shown and reports whether to quit.
func (m *Model) helpKey(k Key) bool {
	switch k.Name {
	case "?", "f1", "esc", "q":
		m.help = false
	case "ctrl+c":
		return true
	}
	return false
}
