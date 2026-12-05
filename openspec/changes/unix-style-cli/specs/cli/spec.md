## ADDED Requirements

### Requirement: Dashed options on every OS

Options SHALL use Unix-style dashes (`-n`, `--dry`, `-a value`, `--date value`,
`--date=value`) on every operating system, Windows included. Arguments starting
with `/` SHALL NOT be taken as options.

#### Scenario: Short and long options on Windows

- **WHEN** the user runs `tt -n --date 09:00` on Windows
- **THEN** the dry-run option is set and the time to record is `09:00`

#### Scenario: Slash is not an option prefix

- **WHEN** the user runs `tt count /n`
- **THEN** `/n` is not taken as the dry-run option

### Requirement: Commands are bare words

Commands SHALL be given as bare words without a prefix: `in`, `out`, `mark`, `log`,
`count`, `sum`, `list`, `dump`, `edit`, `tui`, `help`, plus their aliases. The
former dash forms of the commands SHALL be rejected.

#### Scenario: Command as a bare word

- **WHEN** the user runs `tt sum`
- **THEN** tt counts the average per day of the current month

#### Scenario: Alias as a bare word

- **WHEN** the user runs `tt s`
- **THEN** tt behaves as for `tt sum`

#### Scenario: Old command flag

- **WHEN** the user runs `tt --log` or `tt -l`
- **THEN** tt reports an unknown flag and exits with a non-zero status

### Requirement: Help lists commands without prefix

The help output (`tt --help`, `tt -h`, `tt help`) SHALL list the commands as bare
words with their aliases and a short description, followed by the dashed options.

#### Scenario: Help output

- **WHEN** the user runs `tt --help`
- **THEN** the output has a `Commands:` section with lines such as `sum    (s, cc)  Count average per day`
- **AND** the options follow, shown as `-n, --dry` and `-a, --date=DATE-TIME`
