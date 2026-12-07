## 1. tt log

- [ ] 1.1 `ttio.LogRecords`: append missing, replace changed, keep the rest, atomic write
- [ ] 1.2 `cmd/tt`: `log` calls it; output lines; `-n`; `-m` is an error; help text
- [ ] 1.3 `tt sum` / `list` on a log file skips lines that are not stamps
- [ ] 1.4 Tests: first log, run twice, changed note, wiped records, open session, old text lines

## 2. Docs and install

- [ ] 2.1 readme.md, doc/features.md; mark `tt log` of session-notes as replaced
- [ ] 2.2 `make install`
