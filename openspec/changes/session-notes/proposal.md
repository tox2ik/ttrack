## Why

My day with tt is a loop: `tt` to stamp out, `tt log` to say what the session
was for, `vim dec` to fix a time, `cat dec` to see whether I am in or out, then
`tt 17:54` to stamp in at the time I really started. By the evening it had
shrunk to `tt log ; nvim -p dec.log dec`, typed about twenty times. Two files
are open every time because the record of *when* and the note of *what* live
apart, and nothing ties a `dec.log` line to its session.

tui-notes started on this: a TUI where `l` asks "What was this for?" and writes
the answer to `dec.log`, keyed by the in-stamp. That keeps the two files and
adds a join between them. It also pulls in bubbletea, bubbles, lipgloss and
about twenty indirect modules for one list and one input line.

This change puts the note where the session is, on its line in the records
file. It opens the note input straight after a stamp-out, adds projects and
tags as plain words in the note, and rebuilds the TUI on `golang.org/x/term`
with no other dependency.

## What Changes

- **Notes live on the stamp lines.** Whatever follows the unix stamp of a
  record is its note:

      in:  2026-12-05 17:54:00 1796489640
      out: 2026-12-05 18:31:48 1796491908 fix slowest tests @ttrack/tests #debug

  A finished session's note sits on its `out:` line. An open session can carry
  one on its `in:` line, and it moves to the `out:` line when tt writes the
  note of the finished session. Older tt binaries read only the first four
  fields and ignore the note, so new files still work with them.
- **Projects and tags are words in the note.** `@ttrack` is a project,
  `@ttrack/tests` a subtask of it (any depth), `#debug` a tag. A note may hold
  several of each. They are only conventions in free text: no list to keep and
  nothing to declare.
- **Stamping out asks for the note.** When plain `tt`, `tt out` or `tt mark`
  closes a session in a terminal, the TUI opens with the cursor on that session
  and the note input open, prefilled with any note from its `in:` line. Enter
  saves the note and quits. Esc closes the input and leaves the TUI open to fix
  things, and `q` quits. `-m TEXT` (`--message`) gives the note on the command
  line instead, and `-N` (`--no-note`) skips it. Without a terminal (a script,
  a pipe) nothing is asked.
- **`tt log` asks for the note of the last session** (the TUI note input, as
  after a stamp-out) instead of opening `$EDITOR` on `dec.log`.
- **Filters and a project report.** `tt list @ttrack`, `tt sum '#debug'`, `tt
  count @ttrack/tests` keep only the sessions whose note has every word given:
  `@x` matches project `x` and its subtasks, `#x` (or `tag:x`, as `#` starts a
  shell comment) matches the tag. `tt tags` (alias `tg`) prints the hours per
  project, with each parent summing its subtasks, and per tag.
- **The TUI is rebuilt without a TUI library.** It runs on `golang.org/x/term`
  (raw mode, size) and ANSI escape codes, in the alternate screen. The keys,
  views and behaviour of tui-notes stay. Notes are drawn after the session, with
  projects and tags coloured. bubbletea, bubbles, lipgloss and their indirect
  modules leave `go.mod`. Windows needs no ConPTY-specific code: x/term turns on
  virtual-terminal input, and tt turns on virtual-terminal output.
- **The tui-notes log notes go away.** `AppendNote`, `ReadNotes` and the
  `<stamp> <day> ...` note lines in `dec.log` are removed before they are
  released. Free-form lines from the old `tt log` stay in `dec.log`, untouched.

## Use cases

**End of a block.** At 18:31 I type `tt`. It prints `2026-12-05  0.63` and the
TUI opens on that session with "What was this for?" at the bottom. I type `fix
slowest tests @ttrack/tests #debug` and press Enter. I am back at the prompt,
and the `out:` line in `dec` ends with that text.

**In a hurry.** `tt -m "standup @ops"` stamps out and notes it in one go. `tt
-N` stamps out and asks nothing. The question comes back next time.

**Fixing a time on the way out.** The TUI opens after `tt`, but I really
stopped ten minutes ago. I press Esc, delete the out-stamp with `d` and `w`,
stamp at the real time with `a` `-10m`, note it with `l`, then `q`.

**Saying what I start.** `tt -m "invoice export @acme"` at 09:00 puts the note
on the `in:` line. When I stamp out at 11:00, the input is already filled with
`invoice export @acme`. Enter keeps it, and it moves to the `out:` line.

**Where did the week go.** `tt tags` prints

      @acme            6.50
      @ttrack         12.25
      @ttrack/tests    4.10
      #debug           3.00

and `tt ls @ttrack/tests` lists just those sessions with their notes.

**Fixing a note in vim.** The note is plain text at the end of the line, so
`tt e` (or `vim dec`) fixes the note and the time together, in one file.

## Technical notes

- `model.Record` gets `Note string`. `ParseRecord` takes the first four
  whitespace-separated fields and keeps the rest of the line, trimmed, as the
  note. Spaces inside the note survive, and runs of spaces between the fields
  are still accepted. `FormatText` writes the note after the stamp when there is
  one. `Equals` still compares mark, day, time and stamp only, so deleting a
  record works whatever its note.
- `model.Tuple.Note()` is the `out:` note, or the `in:` note when the `out:`
  record has none. `model.ParseTags(note)` returns the `@project` and `#tag`
  words. `Tuples.Filter(words)` and `Tuples.HoursPerTag()` build the filters
  and `tt tags`.
- `ttio.SetNote(args, tuple, text)` rewrites the records file. The note goes
  on the `out:` line, or on the `in:` line of an open session, and an `in:`
  note is dropped once the `out:` line holds one. The file is written to a
  temporary file in the same folder and renamed over the old one. Line breaks
  and tabs in the text become spaces (`CleanNote`).
- `writeStamp` appends ` <note>` for `-m`. `identifyLastStamp` reads only the
  mark before the first colon, so notes with colons do not confuse it.
- CLI: `-m/--message TEXT`, `-N/--no-note`, the `tags` command, and filter
  words (`@x`, `#x`, `tag:x`) in `interpArgs`, which until now took every
  unknown word for the records file.
- `tui`: `term.go` (raw mode, alternate screen, size, VT output on Windows in
  `term_windows.go`), `keys.go` (bytes to key names such as `up`, `enter`,
  `alt+enter`, `ctrl+c`, `esc` and runes, pastes included), `input.go` (one-line
  editor: left, right, home, end, backspace, delete, ctrl+a/e/u/w), and
  `model.go`, `update.go`, `view.go`, `presentation.go` as before.
  `tui.RunNote(args)` opens it on the last session with the note input.
  Resizes are picked up by checking the size on every key and every 250 ms.
- Dependencies after this change: go-flags, testify (tests), golang.org/x/term
  and golang.org/x/sys.
