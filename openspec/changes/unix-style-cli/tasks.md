## 1. Arguments

- [x] 1.1 Drop `short`/`long` from the command fields in `model.Arguments`, mark them `no-flag`
- [x] 1.2 Keep `-n/--dry` and `-a/--date` as the only options (plus go-flags' `-h/--help`)
- [x] 1.3 Add a `model.Commands` table (name, aliases, description) matching `SetFlagFromAlias`

## 2. Help

- [x] 2.1 Build the parser in one place (`newParser`) with usage line and command list
- [x] 2.2 List commands as bare words with aliases, then the dashed options
- [x] 2.3 Fix the typos ("paranthesis", "instaed") in the additional help

## 3. Build

- [x] 3.1 Export `GOFLAGS := -tags=forceposix` in the Makefile
- [x] 3.2 Test in `cmd/tt` that `-n` and `--date x` parse, `/n` does not, and the help shows `-n, --dry`; the failure names the forceposix tag
- [x] 3.3 Test that the old command flags are rejected and every listed alias is accepted

## 4. Docs

- [x] 4.1 Update readme.md Usage for the command/option split
