## 1. TUI on golang.org/x/term

- [x] 1.1 `term.go`: raw mode, alternate screen, cursor hide/show, size; VT output on Windows
- [x] 1.2 `keys.go`: escape sequences, control keys, alt, runes and pastes to key names
- [x] 1.3 `input.go`: one-line editor with cursor movement and deletion keys
- [x] 1.4 Model, update, view and presentations ported from bubbletea; styles as plain ANSI
- [x] 1.5 Tests: key parser, input editor, and the tui-notes TUI tests driven with key names
- [x] 1.6 Drop bubbletea, bubbles, lipgloss from go.mod

## 2. Notes on the stamp lines

- [ ] 2.1 `Record.Note`, `ParseRecord` keeps the rest of the line, `FormatText` writes it
- [ ] 2.2 `Tuple.Note`, `ParseTags`, `Tuples.Filter`, `Tuples.HoursPerTag`
- [ ] 2.3 `ttio.SetNote` rewrites the records file atomically; log notes removed
- [ ] 2.4 TUI reads and writes notes from the records; projects and tags coloured
- [ ] 2.5 Tests for parsing, formatting, set/move/clear, filters and tag hours

## 3. Command line

- [ ] 3.1 `-m/--message`, `-N/--no-note`; stamp-out in a terminal opens the TUI note input
- [ ] 3.2 `tt log` opens the note input for the last session
- [ ] 3.3 Filter words `@x`, `#x`, `tag:x` for list, sum and count; `tt tags`
- [ ] 3.4 Tests for argument parsing and the commands

## 4. Docs

- [ ] 4.1 readme.md: notes, projects and tags, stamp-out flow, filters, TUI keys
- [ ] 4.2 doc/features.md updated
