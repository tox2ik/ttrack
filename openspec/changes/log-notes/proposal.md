## Why

I work on something, then want to set its stamps aside and start clean on the
next project. `tt log` should do the setting aside: copy the stamps I have to a
log file. Running it again adds to the same file.

Today it does something else. The installed `tt` (`00000dd`) appends a
`describe activity...` line and opens an editor. The build in the repository
(`6b8823c`) asks for a note on the last session and writes no log.

## What Changes

- **`tt log` copies finished sessions to `<records>.log`** (`dec.log` for
  `dec`): the `in:` and `out:` lines as they are in the records file, notes,
  `@projects` and `#tags` included.
- **No duplicates.** A stamp already in the log is not appended again. A stamp
  is the same when its mark (`in`/`out`) and unix stamp are the same.
- **Changed notes are updated.** If a logged line differs from the one in the
  records, the log line is replaced.
- **The records file is not touched.** I wipe it myself when I start the next
  project.
- **Open sessions wait** until they are stamped out.
- **Other lines in the log are kept**, such as the old `1.17: ...` lines.
- `tt log` no longer asks for a note. Notes still come from the question after
  signing out, `-m`, and `l` in the TUI. `l` stays the alias of `log`.

## Use cases

**Finishing a project.** I type `tt log`. It prints each line it appended. I
empty `dec` with `tt e` and stamp in on the new project.

**Logging twice.** I run `tt log` again right away. It prints nothing and the
log is unchanged.

**Keeping logs apart.** I rename `dec.log` to `invoices.log`. The next
`tt log` starts a new `dec.log` with what is in `dec`.

**Adding tags afterwards.** I add `#debug` to a logged session with `l`, then
run `tt log`. That line in the log gets the tag. This only works while the
session is still in `dec`.

## What it does not do

- A time corrected in `dec` after logging is a new stamp. It is appended and the
  old line stays; I delete the old one by hand.
- It never removes lines from the log.
- `tt sum`, `tt tags` and the TUI read the records, so wiped sessions are not in
  them. `tt sum dec.log` should total a log, skipping lines that are not stamps.
- No copy key or tag completion in the TUI.

## Technical notes

- `ttio.LogRecords(args)`: read the records and `<records>.log`, key the log
  lines by mark and unix stamp (`model.ParseRecord`), replace changed lines,
  append missing pairs, write through `writeFileAtomic`.
- Output, one line per change, nothing otherwise; `-n` prints the same and
  writes nothing:

      appended in:  2026-12-05 17:54:00 1796489640
      appended out: 2026-12-05 18:31:48 1796491908 fix tests @ttrack #debug
       updated out: 2026-12-05 16:37:22 1796485042 fixtures @ttrack

- `cmd/tt`: `noteLast` is replaced; `-m` with `log` is an error.
- Install with `make install`.
