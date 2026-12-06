# ttrack features

## Clocking

- [x] log timestamps
    - [x] log in, log out
- [x] log custom date
- [x] mark chunk: log out; log in
- [ ] log sick-leave
    - [ ] include sick-leave in calculation
    - [ ] define standard hours
- [x] print duration of last entry when logging out.
- [x] ask for a note when logging out (TUI), or give it with -m

## Notes

- [x] note on the stamp line in the records file
- [x] @project, @project/subtask and #tag words in notes
- [x] filter list, sum and count by project and tag
- [x] hours per project and tag (tt tags)
- [ ] import the free-form lines of old dec.log files

## usability

- [x] log to custom file
    
## logic

- [x] wite to file for current month in $TIMETRACK_DIR (~/ttrack)
- [x] auto close/open stamp based on previous stamp
    - [x] in -> out; out -> in
    - [ ] warn if day not same, 
    - [ ] offer to close last day with prompt, auto open for today

## Parsing

- [x] parse relative dates like (without GNU date):
  -[x] -20 minutes, 10 min ago, -10m, +1h
  -[x] yesterday 11:22

## Counting

- [x] calculate average hours 
    - [x] per day
    - [ ] per month
- [ ] add standard-hours for sick-leave days

## Reporting

- [ ] generate a simple (excel) report
- [ ] exclude holidays


## Help

- [x] document user-flags and commands
    - [x] in/out mark
    - [x] custom-time
    
