## 1. Notes in ttio

- [x] 1.1 `LogPath(args)`: the log file next to the records file (`<records>.log`)
- [x] 1.2 `FormatNote` / `AppendNote(args, tuple, text)`: one line `<in-stamp> <day> <in>-<out> (<h.hh>h) <text>`
- [x] 1.3 `ReadNotes(args)`: map of in-stamp to text, newest line wins, other lines skipped, missing log is empty
- [x] 1.4 Unit tests for format, append, read, re-edit and old free-form lines
- [x] 1.5 `tt list` prints the note after the session; no divide by zero on an empty month

## 2. TUI on bubbletea

- [x] 2.1 Replace gocui/termbox with bubbletea, bubbles textinput and lipgloss; `go mod tidy`
- [x] 2.2 Model, update (keys), view and presentations as separate files
- [x] 2.3 Enter stamps now, `a` asks for a time and stamps
- [x] 2.4 `l`/`n` note input, prefilled, Enter saves, Esc cancels; notes shown in the sessions view
- [x] 2.5 `d` marks (visible) and `w` writes deletions; `q` asks once when deletions are unwritten
- [x] 2.6 `s` swap, Alt+Enter details, `c` status area, `v` cycles, Ctrl+L redraw, key help footer
- [x] 2.7 Empty month message, cursor never negative, errors in the status area instead of panics
- [x] 2.8 No terminal: error and exit 1
- [x] 2.9 Tests driving `Update` with key messages

## 3. Docs

- [x] 3.1 readme.md: TUI keys and notes
