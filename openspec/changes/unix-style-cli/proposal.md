## Why

`tt` mixes two ways of saying the same thing: every command is both a bare word
(`tt log`) and a dash flag (`tt -l`, `tt --log`). On top of that, go-flags uses
Windows-style options (`/n`, `/date:value`) when built on Windows, so the help and
the accepted syntax differ between hosts. Commands should be words, options should
be Unix-style dashes, everywhere.

## What Changes

- **BREAKING**: the dash-flag forms of the commands are removed: `-d/--dump`,
  `-e/--edit`, `-i/--tui`, `-c/--count`, `-s/--sum`, `-l/--log`, `-t/--list`,
  `-m/--mark` and `-r/--record in|out`. Use the bare words `dump`, `edit`, `tui`,
  `count`, `sum`, `log`, `list`, `mark`, `in`, `out` (all existing aliases stay).
- Real options keep their dashes: `-n/--dry`, `-a/--date`, `-h/--help`.
- The build always uses `-tags forceposix` (Makefile exports
  `GOFLAGS := -tags=forceposix`), so options are `-n`/`--date x` on Windows too.
- `--help` lists the commands as bare words with aliases and a short description,
  then the dashed options. Typos in the help text are fixed.
- readme.md Usage describes the command/option split.

## Impact

- Code: `model/argmodel.go` (command fields get `no-flag`, new `Commands` table),
  `cmd/tt/args.go` (parser setup, help), new `cmd/tt/options_test.go`.
- Build: `Makefile` (`GOFLAGS`). A plain `go build` on Windows without the tag still
  accepts `-n`/`--date`, but also takes `/x` as an option and shows `/n` in the help;
  the test fails there and names the tag.
- Users and scripts calling `tt -l`, `tt --sum`, `tt -r in` etc. must switch to the
  bare words.
