## ADDED Requirements

### Requirement: A note follows the stamp

A record line SHALL be `<mark>: <yyyy-mm-dd> <hh:mm:ss> <unix-stamp>`, optionally
followed by a space and a note that runs to the end of the line. Runs of spaces
between the first four fields SHALL be accepted. The note SHALL be kept as
written, apart from leading and trailing spaces.

#### Scenario: Reading a note

- **WHEN** the records file has `out: 2026-12-05 18:31:48 1796491908 fix tests @ttrack  #debug`
- **THEN** the record's note is `fix tests @ttrack  #debug`

#### Scenario: Old lines

- **WHEN** a record line has no text after the stamp
- **THEN** the record has an empty note and is read as before

### Requirement: The note of a session

The note of a session SHALL be the note of its out-record, or the note of its
in-record when the out-record has none or the session is still open.

#### Scenario: Note on the open session

- **WHEN** the last record is `in: 2026-12-06 09:00:00 1796544000 invoice export @acme`
- **THEN** the open session's note is `invoice export @acme`

### Requirement: Writing a note

Setting the note of a finished session SHALL write it on the out-line and SHALL
remove the note from its in-line. Setting the note of an open session SHALL write
it on the in-line. An empty note SHALL clear it. The records file SHALL be
replaced as a whole (written next to it, then renamed), and every other line
SHALL stay byte for byte. Line breaks and tabs in a note SHALL become spaces.

#### Scenario: Noting a finished session

- **WHEN** the session 17:54-18:31 is noted `fix tests`
- **THEN** its out-line ends with ` fix tests` and no other line changes

#### Scenario: Moving the note of an open session

- **WHEN** the in-line has the note `invoice export`, the session is stamped out and noted `invoice export`
- **THEN** the out-line ends with ` invoice export` and the in-line has no note

### Requirement: Projects and tags

A word of a note that starts with `@` SHALL name a project. `/` in it SHALL
separate subtasks (`@ttrack/tests` is the subtask `tests` of `ttrack`). A word
that starts with `#` SHALL name a tag. Trailing punctuation (`.,;:!?)`) SHALL NOT
be part of the name. Names SHALL compare without regard to case.

#### Scenario: Several of each

- **WHEN** a note is `review @acme/invoices and @ops, #meeting #remote.`
- **THEN** its projects are `acme/invoices` and `ops`, and its tags `meeting` and `remote`
