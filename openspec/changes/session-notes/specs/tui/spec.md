## MODIFIED Requirements

### Requirement: Keys reach the TUI

The TUI SHALL run on `golang.org/x/term` and ANSI escape codes, without a TUI
library. It SHALL react to keys in a Windows console, in Windows Terminal, in
mintty over ConPTY and in Linux and macOS terminals. When stdin or stdout is not
a terminal, `tt tui` SHALL print an error and exit with status 1.

#### Scenario: Moving the cursor

- **WHEN** the sessions view shows three sessions with the cursor on the last
- **AND** the user presses `k` twice
- **THEN** the cursor is on the first session

#### Scenario: Arrow keys and alt

- **WHEN** the terminal sends `ESC [ A` or `ESC O A`
- **THEN** the TUI handles it as the up key, and `ESC` followed by Enter as alt+enter

### Requirement: Session notes

`e`, `l`, `a` and `i` SHALL open the note input for the selected session, prefilled with
its note. Enter SHALL write the note on the session's record line (see records)
Esc SHALL do the same and quit, Ctrl+C SHALL cancel. In the list, `q` and Esc
SHALL write the marked deletions and quit, Ctrl+C SHALL quit without writing them. The sessions view SHALL show each note after its session,
with `@projects` and `#tags` in colour, cut to the window width.

#### Scenario: Noting a session

- **WHEN** the user presses `l` on the 09:00-10:30 session, types `sprint planning` and presses Enter
- **THEN** that session's out-line ends with ` sprint planning` and the list shows the note

### Requirement: Vim-like keys

The list SHALL take counts, `j` `k` `gg` `G` and ctrl+d/u/f/b to move, `dd`,
`D` or Delete to mark and move down, `u` to undo, `o` and `O` to stamp, and `ZZ`
`ZQ` `:w` `:q` `:q!` `:wq` `:x` to write and quit. `.` SHALL repeat the last
delete, or add the text last appended to a note to the note on the cursor row.

#### Scenario: Repeating an appended tag

- **WHEN** the user presses `A`, types ` #debug`, Enter, `k` and `.`
- **THEN** the note of the session above also ends with ` #debug`

#### Scenario: Deleting two sessions

- **WHEN** the user presses `2dd` and `ZZ`
- **THEN** both sessions are removed from the records file

### Requirement: Editable cells

The date, in and out time of a session SHALL be cells chosen with `h` and `l`.
Ctrl+a and ctrl+x SHALL add and subtract a day or a minute, with shift (or alt+a
and alt+x) a month or an hour. Enter SHALL open the cell for typing. Changes
SHALL be written on `:w` or on quit, with day, time and unix stamp together, and
SHALL NOT put an in-time after its out-time. Notes and cells SHALL be typed in
their row.

#### Scenario: One minute later

- **WHEN** the in cell holds 16:27 and the user presses ctrl+a and `:w`
- **THEN** the in-line has 16:28 and a unix stamp 60 seconds higher

### Requirement: Search narrows the list

`/` SHALL show only matching rows while typing. Up and down SHALL move between
them and Enter SHALL pick one; a single remaining match SHALL be picked at once.
Then all rows SHALL show with the pick focused.

#### Scenario: One match left

- **WHEN** only one session matches what is typed
- **THEN** the full list shows with that session and its matching cell focused

### Requirement: Help

`?` and F1 SHALL show and hide a list of the keys.

#### Scenario: Closing the help

- **WHEN** the help is shown and the user presses Esc
- **THEN** the list is back and tt keeps running
