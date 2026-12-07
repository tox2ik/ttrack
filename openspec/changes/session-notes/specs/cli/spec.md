## ADDED Requirements

### Requirement: Asking for the note after a stamp-out

When `tt`, `tt out` or `tt mark` closes a session, and stdin and stdout are a
terminal, and neither `-m` nor `-N` nor `-n` is given, tt SHALL open the TUI
with the cursor on the closed session and the note input open, prefilled with
the session's current note. Enter and Esc SHALL save the note and quit. Ctrl+C SHALL
close the input and keep the TUI open.

#### Scenario: Noting after a stamp-out

- **WHEN** the user stamps out with `tt`, types `standup @ops` and presses Enter
- **THEN** the out-line of the session ends with ` standup @ops` and tt exits

#### Scenario: Not a terminal

- **WHEN** `tt` stamps out with its output piped to a file
- **THEN** tt asks nothing and exits after printing the duration

### Requirement: The note on the command line

`-m TEXT` (`--message`) SHALL write TEXT as the note of the session the stamp
closes, or on the in-line when the stamp opens a session, and SHALL NOT open the
TUI. `-N` (`--no-note`) SHALL stamp without asking for a note.

#### Scenario: Stamp out with a note

- **WHEN** the user runs `tt -m "fix tests @ttrack"` while signed in
- **THEN** the new out-line ends with ` fix tests @ttrack`

#### Scenario: Stamp in with a note

- **WHEN** the user runs `tt -m "invoice export"` while signed out
- **THEN** the new in-line ends with ` invoice export`

### Requirement: tt log asks for a note

`tt log` (`l`) SHALL open the TUI note input on the last session instead of
starting an editor on the log file.

#### Scenario: Noting the last session later

- **WHEN** the user runs `tt log`, types `planning` and presses Enter
- **THEN** the last session's note is `planning`

### Requirement: Filtering by project and tag

`tt list`, `tt sum` and `tt count` SHALL accept filter words: `@x` keeps sessions
with the project `x` or a subtask of it, `#x` and `tag:x` keep sessions with the
tag `x`. With several filter words, a session SHALL match all of them. Filter
words SHALL NOT be taken for the records file.

#### Scenario: A project and its subtasks

- **WHEN** sessions are noted `@ttrack`, `@ttrack/tests` and `@acme`
- **AND** the user runs `tt list @ttrack`
- **THEN** the first two sessions are listed and the totals count only them

### Requirement: Hours per project and tag

`tt tags` (`tg`) SHALL print one line per project and per tag with its hours,
projects first, sorted by name. A project's hours SHALL include its subtasks.
Sessions without projects or tags SHALL be summed on a last `(none)` line.

#### Scenario: Parent sums its subtasks

- **WHEN** `@ttrack` has 1.00h and `@ttrack/tests` 0.50h
- **THEN** `tt tags` prints `@ttrack 1.50` and `@ttrack/tests 0.50`
