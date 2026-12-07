## ADDED Requirements

### Requirement: tt log copies finished sessions

`tt log` (`l`) SHALL append the in- and out-lines of every finished session of
the records file to `<records file>.log`, as written. It SHALL NOT change the
records file and SHALL NOT open the TUI or an editor. `-m` with `log` SHALL be
an error.

#### Scenario: First log

- **WHEN** the records have two finished sessions and an open one, and there is no log
- **THEN** the log has the four lines of the finished sessions

### Requirement: No stamp is logged twice

A line whose mark and unix stamp are already in the log SHALL NOT be appended.
When its text differs, the log line SHALL be replaced. All other log lines SHALL
stay byte for byte.

#### Scenario: Running again

- **WHEN** `tt log` runs twice with no change in between
- **THEN** the second run prints nothing and the log is unchanged

#### Scenario: A tag added later

- **WHEN** a logged session gets `#debug` and `tt log` runs
- **THEN** its log line has the tag and the log has no new line

#### Scenario: Wiped records

- **WHEN** the records are emptied, a new session is stamped and `tt log` runs
- **THEN** the new session is appended after the earlier ones

### Requirement: Dry run

`tt -n log` SHALL print what would be appended and updated and write nothing.
