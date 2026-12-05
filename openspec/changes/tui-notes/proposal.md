## Why

`tt tui` (aliases `ui`, `i`) is meant to be the quick way to look at this month's
sessions and fix them up: stamp in or out, stamp at a forgotten time, delete a
wrong stamp. In practice it is unusable. It opens, draws the list, and then
ignores every key, both in MSYS2 UCRT64 (mintty over ConPTY) and in Windows
Terminal. The view is built on gocui and termbox-go, two archived libraries whose
Windows console input does not reach the key bindings. The one key that does
something different, `l`, starts `$EDITOR` and then runs `reset` while the TUI
still owns the terminal, which cannot work either.

What is missing on top of that is the reason I open the list at all: remembering
what a session was for. At the end of the week I see `09:12 - 11:47` and have no
idea whether that was the sprint planning or the invoice export. `tt log` was the
first attempt at this (it appends a line to `dec.log` and opens an editor), but
the line is not tied to a session and nothing ever reads it back.

## What Changes

- The TUI is rewritten on **bubbletea** (with bubbles `textinput` and lipgloss for
  the highlight). **gocui and termbox-go are removed** from `go.mod`. The package
  keeps the same shape: a model, the key handling, the view and the three
  presentations (sessions, hours per day, raw records), cycled with `v`.
- All existing keys keep their meaning: Enter stamps now, `a` stamps at a typed
  time, `j`/`k`/arrows move, `d` marks for deletion and `w` writes, `s` swaps
  in/out, Alt+Enter shows the session in the status area, `c` toggles the status
  area, `q`/Ctrl+C quit, Ctrl+L redraws.
- `l` (and `n`, for "note") opens a one-line input at the bottom, "What was this
  for?", prefilled with the session's current note. Enter saves, Esc cancels. No
  external editor is started.
- **Note lines in the log file.** A note is appended to the per-month log next to
  the records file (`dec.log` for `dec`, the file `tt log` already uses), one line
  per note:

      <in-unix-stamp> <yyyy-mm-dd> <hh:mm>-<hh:mm> (<h.hh>h) <text>
      1764925200 2025-12-05 09:00-10:30 (1.50h) sprint planning

  The leading stamp of the session's in-record keys the note; when a session is
  noted again, the newest line wins. Lines that do not start with an integer
  stamp, such as the old `tt log` lines, are skipped by the reader and kept in
  the file.
- The sessions view shows each note next to its session, cut to the window
  width; `tt list` prints it at the end of the session line.
- A one-line key help sits at the bottom, errors and messages go to the status
  area, and the TUI no longer panics on a bad file or a failed write.
- Deletions marked with `d` stay visible (marked and struck through) until `w`
  writes them; `q` with unwritten deletions asks once, a second `q` discards.
- An empty month shows "no stamps yet - press enter to stamp in".
- When stdin or stdout is not a terminal (an old mintty without ConPTY, a pipe),
  `tt tui` prints an error and exits 1 instead of hanging.

## Use cases

**Noting a meeting right after it.** I stamp out after the meeting, open `tt i`,
the cursor is already on the session that just ended. I press `l`, type
`sprint planning`, press Enter. The list now reads
`2025-12-05   09:00 - 10:30    1:30  sprint planning`, and `dec.log` has one
more line.

**Fixing a note later.** On Friday I go through the week. Tuesday's 13:00 session
says `invoice export`, but it was the export review. I move there with `j`,
press `l`, the input already holds `invoice export`, I add ` review` and press
Enter. The list shows the new text; the old line stays in `dec.log` but the
newest one counts.

**Changing my mind.** I press `n` on the wrong session, see the prompt, press
Esc. Nothing is written.

**Forgot to stamp in.** I arrived at 8:40 but only remember at 9:15. In the TUI
I press `a`, type `08:40`, Enter. The new in-stamp appears at the bottom of the
sessions list.

**Cleaning up a double stamp.** I pressed Enter twice by accident and have a
zero-length session. I press `v` to get the raw records, `d` on both stray
records (they are struck through), then `w`. They are gone from the file. Had I
pressed `q` instead of `w`, the status area would have said there are 2 unwritten
deletions and a second `q` would have dropped them.

**A first day of the month.** It is the 1st, the month file is empty. `tt i`
shows "no stamps yet - press enter to stamp in"; Enter does exactly that.

**The list on the command line.** `tt list` shows the same notes at the end of
each line, so a quick `tt ls | grep planning` finds the planning sessions.

## Impact

- Code: `tui/` rewritten (`model.go`, `update.go`, `view.go`, `presentation.go`,
  `run.go`, tests); `ttio` gets `LogPath`, `FormatNote`, `AppendNote` and
  `ReadNotes` with tests; `model.Tuples` gets `ReportHoursHumanNotes` and no
  longer divides by zero on an empty month; `cmd/tt` passes the notes to `tt
  list`.
- Dependencies: adds `github.com/charmbracelet/bubbletea`, `bubbles`, `lipgloss`
  (v1, which still builds with Go 1.23); removes `github.com/jroimartin/gocui` and
  `github.com/nsf/termbox-go`. The `go` line in `go.mod` moves up as the new
  modules require.
- Files: the month log (`<records>.log`) gets note lines. `tt log` keeps working
  as before and its lines are ignored by the note reader.
- Users: `l` in the TUI no longer opens the editor; the editor workflow stays
  available as `tt log`.
