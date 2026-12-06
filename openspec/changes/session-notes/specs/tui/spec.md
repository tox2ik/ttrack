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

`l` and `n` SHALL open the note input for the selected session, prefilled with
its note. Enter SHALL write the note on the session's record line (see records)
and Esc SHALL cancel. The sessions view SHALL show each note after its session,
with `@projects` and `#tags` in colour, cut to the window width.

#### Scenario: Noting a session

- **WHEN** the user presses `l` on the 09:00-10:30 session, types `sprint planning` and presses Enter
- **THEN** that session's out-line ends with ` sprint planning` and the list shows the note
