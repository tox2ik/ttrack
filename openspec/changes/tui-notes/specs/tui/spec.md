## ADDED Requirements

### Requirement: Keys reach the TUI

The TUI SHALL react to keys in a Windows console, in Windows Terminal and in
mintty over ConPTY. When stdin or stdout is not a terminal, `tt tui` SHALL print
an error and exit with status 1 instead of starting.

#### Scenario: Moving the cursor

- **WHEN** the sessions view shows three sessions with the cursor on the last
- **AND** the user presses `k` twice
- **THEN** the cursor is on the first session

#### Scenario: No terminal

- **WHEN** the user runs `tt tui < file`
- **THEN** tt prints that the TUI needs a terminal and exits with status 1

### Requirement: Stamping from the TUI

Enter SHALL stamp in or out at the current time. `a` SHALL open a one-line input
for a date-time (as understood by `tt --date`); Enter stamps at that time, Esc
cancels. The list SHALL be reloaded after each stamp.

#### Scenario: Stamp now

- **WHEN** the user presses Enter in an empty month
- **THEN** an in-record is appended to the records file and the list shows an open session

#### Scenario: Stamp at a time

- **WHEN** the user presses `a`, types `2025-12-03 08:40` and presses Enter
- **THEN** a record for 08:40 on 2025-12-03 is appended to the records file

#### Scenario: Unparsable time

- **WHEN** the user presses `a`, types `soon` and presses Enter
- **THEN** nothing is written, the status area shows the parse error and the input stays open

### Requirement: Session notes

In the sessions view `l` and `n` SHALL open a one-line input "What was this
for?", prefilled with the selected session's note. Enter SHALL append a note line
`<in-unix-stamp> <yyyy-mm-dd> <hh:mm>-<hh:mm> (<h.hh>h) <text>` to the log file
next to the records file (`<records>.log`); Esc SHALL close the input without
writing. The newest line for an in-stamp SHALL be the session's note. Lines that
do not start with an integer stamp SHALL be ignored when reading notes and kept
in the file.

#### Scenario: Add a note

- **WHEN** the user selects the 09:00-10:30 session, presses `l`, types `sprint planning` and presses Enter
- **THEN** the log file ends with `<stamp> <day> 09:00-10:30 (1.50h) sprint planning`
- **AND** the sessions view shows `sprint planning` on that session's line

#### Scenario: Edit a note

- **WHEN** the session already has the note `invoice export` and the user presses `l`
- **THEN** the input holds `invoice export`
- **AND** after changing it to `export review` and Enter, the view shows `export review`

#### Scenario: Cancel

- **WHEN** the user presses `l`, types `x` and presses Esc
- **THEN** the log file is unchanged

#### Scenario: Old log lines

- **WHEN** the log file holds a line written by `tt log` (`2025-12-05  1.50: describe activity...`)
- **THEN** reading notes skips that line and the file still holds it

#### Scenario: Notes in tt list

- **WHEN** a session has a note and the user runs `tt list`
- **THEN** the note is printed at the end of that session's line

### Requirement: Visible deletions

`d` SHALL mark the selected session (both records) or, in the records view, the
selected record for deletion and show it marked until `w` removes the marked
records from the file. `d` on a marked item SHALL unmark it. `q` with unwritten
deletions SHALL warn once; a second `q` SHALL quit without writing.

#### Scenario: Delete and write

- **WHEN** the user presses `d` on a session and then `w`
- **THEN** its in and out records are removed from the records file

#### Scenario: Quit with pending deletions

- **WHEN** a deletion is marked and the user presses `q`
- **THEN** the TUI keeps running and the status area names the unwritten deletions
- **AND** a second `q` quits without changing the file

### Requirement: Presentations and layout

`v` SHALL cycle sessions, hours per day and raw records. A one-line key help
SHALL be shown at the bottom. Errors SHALL be shown in the status area and SHALL
NOT end the program. An empty month SHALL show "no stamps yet - press enter to
stamp in" and the cursor SHALL stay at 0.

#### Scenario: Cycle views

- **WHEN** the user presses `v` three times
- **THEN** the view shows hours per day, then raw records, then sessions again

#### Scenario: Empty month

- **WHEN** the month has no records and the user presses `j` and `k`
- **THEN** the view shows "no stamps yet - press enter to stamp in" and nothing fails
