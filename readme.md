# ttrack

A cli utility for tracking time.

## Todo


- [ ] dry run with -n => show what the state would be after applying the current stamp
- [ ] write tests
    - [ ] ttrack '07:00'; ttrack '18:00'
    - [ ] ttrack 'yesterday 09:00'; ttrack 'yesterday 17:00';
    - [ ] mark from 'out' state; seems like it adds in but not out.
- [ ] e for edit (stamp file); el edit-log (log file)
- [ ] ask for confirmation when writing to a new file that does not look like a month
- [ ] t or today for listing current stamps
- [ ] parse "simple" fuzzy dates with a few formats
      https://stackoverflow.com/questions/41329583/relative-date-parsing
      https://github.com/tj/go-naturaldate/blob/master/naturaldate_test.ghttps://cto.ai/static/hero-visual-centered-slack.pngo
- [ ] continue verb to add a samp one-second after the last
- [ ] stamp / log sick-leave
- [ ] improve '20 min ago' behavior -> imply today
- [ ] report error on invalid date e.g. tt 'an hour ago'
- [ ] test tt s output
- [ ] test tt c output
- [ ] tui: action for splitting over-midnight stamps
- [ ] tui: edit log entries


## Usage


Synopsis:

    tt [OPTIONS] [COMMAND] [DATE-TIME] [RECORDS-FILE]

All parameters are optional. Without a command, tt stamps in or out at the current time.

Commands are bare words, never prefixed with dashes. The aliases work as well:

| command | aliases     | does                      |
|---------|-------------|---------------------------|
| `in`    |             | sign in                   |
| `out`   |             | sign out                  |
| `mark`  |             | sign out and back in      |
| `log`   | `l`         | describe last time stamp  |
| `count` | `c`         | count stamps              |
| `sum`   | `s`, `cc`   | count average per day     |
| `list`  | `ls`, `t`   | list stamps and days      |
| `dump`  | `d`, `ll`, `l1` | dump records file     |
| `edit`  | `e`         | edit with external editor |
| `tui`   | `ui`, `i`   | start interactive editor  |
| `help`  | `h`         | show the help             |

Options take Unix-style dashes on every OS, Windows included:

| option              | does                                   |
|---------------------|----------------------------------------|
| `-n`, `--dry`       | dry run, do not write anything         |
| `-a`, `--date=TIME` | time to record (same as a positional DATE-TIME) |
| `-h`, `--help`      | show the help                          |

The former flag forms of the commands (`-l`, `--log`, `-s`, `--sum`, `-r in`, ...) are gone.
Build with `make tt`: the Makefile sets `GOFLAGS=-tags=forceposix`, without which
go-flags uses `/n` and `/date:value` on Windows.


### Typical log in / log out flow:

    $ tt
    in:  2019-12-13 19:28:38 1576261718 -> /home/jaroslav/ttrack/dec

    $ tt
    out: 2019-12-13 20:28:56 1576261736 -> /home/jaroslav/ttrack/dec
    2019-12-13  1.00

### Mark

    $ tt mark

Log out and back in (to mark some time as spent on a specific task).


### Log

Append the hours difference from the last completed entry into a log file.
You may edit the log file and describe what you did.

    $ bash src/tt/tt.sh log
    2019-12-13  0.00: describe activity...

    $ cat ~/ttrack/dec.log
    2019-12-13  0.00: describe activity...


### Interactive view and notes

`tt tui` (or `tt i`) lists this month's sessions. It needs a console: in MSYS2
mintty use ConPTY (`MSYS=enable_pcon`) or `winpty tt i`.

| key             | does                                                   |
|-----------------|--------------------------------------------------------|
| `enter`         | stamp in or out now                                    |
| `a`             | stamp at a typed time (`08:40`, `2025-12-03 08:40`)    |
| `l`, `n`        | note what the selected session was for (esc cancels)   |
| `j`/`k`, arrows | move (`g`/`G` first/last)                              |
| `d`, `w`        | mark for deletion (toggle), write the deletions        |
| `s`             | swap in/out of a session on screen (not written)       |
| `v`             | cycle sessions, hours per day, records                 |
| `i`, alt+enter  | show the session in the status area                    |
| `c`             | show/hide the status area                              |
| `q`, ctrl+c     | quit (asks once when deletions are not written)        |

A note is one line appended to the log next to the records file, keyed by
the session's in-stamp; the newest line for a session wins. `tt list` shows
the notes too.

    $ cat ~/ttrack/dec.log
    1764925200 2025-12-05 09:00-10:30 (1.50h) sprint planning

### Count / per day

    $ tt count
    2019-12-13  0.00
    2019-12-13  1.06
    2019-12-13  0.83
        total:  1.90
      average:  0.63

    $ tt count per-day
    2019-12-13  1.90
        total:  1.90
      average:  1.90

### Custom time

Time parsing in handled by `date -d` from GNU Coreutils unless specified as `yyyy-mm-dd hh:mm:ss`.

## Typical records file


    $ cat ~/ttrack/nov | sed -e s/inn/in/ -e s/ut/out/
    in:  2019-11-04 09:50:00 1572857400
    out: 2019-11-04 12:23:01 1572866581
    in:  2019-11-04 12:23:01 1572866581
    out: 2019-11-04 18:29:57 1572888597
    in:  2019-11-05 09:45:00 1572943500
    out: 2019-11-05 11:27:12 1572949632
    in:  2019-11-05 11:27:12 1572949632
    out: 2019-11-05 17:44:34 1572972274
    in:  2019-11-06 08:22:55 1573024975
    out: 2019-11-06 09:45:10 1573029910
    in:  2019-11-06 09:45:10 1573029910
    out: 2019-11-06 11:25:12 1573035912
    in:  2019-11-06 11:25:12 1573035912
    out: 2019-11-06 13:32:57 1573043577
    in:  2019-11-06 13:32:57 1573043577
    out: 2019-11-06 15:51:27 1573051887
    in:  2019-11-06 15:51:27 1573051887
    out: 2019-11-06 16:12:03 1573053123
    in:  2019-11-06 16:12:04 1573053124
    out: 2019-11-06 18:32:37 1573061557

## Console Ui toolkits

- https://appliedgo.net/tui/
- https://github.com/charmbracelet/bubbletea (used; replaced gocui/termbox)
