package tui

import (
	"strconv"
	"strings"
	"unicode"
)

// "/" narrows the list while typing, over what a row shows and its unix
// stamps. Arrows move between the matches, enter picks one; a single match is
// picked at once. The whole list then comes back with the pick focused.

type field struct {
	col  int // cell it belongs to, -1 for none
	text string
}

// fields are the searchable parts of row r.
func (m *Model) fields(r row) []field {
	var ff []field
	if _, ok := presentations[m.pres].(presSessions); ok {
		t := m.shown().Items[r.tuple]
		ff = append(ff, field{colDate, t.In.Day}, field{colIn, t.In.Time}, field{colOut, t.Out.Time})
		if t.In.IsValid() {
			ff = append(ff, field{colIn, strconv.FormatInt(t.In.Stamp, 10)})
		}
		if t.Out.IsValid() {
			ff = append(ff, field{colOut, strconv.FormatInt(t.Out.Stamp, 10)})
		}
	}
	return append(ff, field{-1, r.text}, field{-1, r.note})
}

// match finds want in row r: the cell it is in and the text that follows it.
func (m *Model) match(r row, want string) (col int, rest string, ok bool) {
	want = strings.ToLower(want)
	for _, f := range m.fields(r) {
		s := strings.ToLower(f.text)
		if i := strings.Index(s, want); i >= 0 {
			return f.col, s[i+len(want):], true
		}
	}
	return -1, "", false
}

// rows are the rows of the view, only the matching ones while searching.
func (m *Model) rows() []row {
	all := presentations[m.pres].rows(m)
	if m.mode != modeSearch || m.input.Value() == "" {
		return all
	}
	var out []row
	for _, r := range all {
		if _, _, ok := m.match(r, m.input.Value()); ok {
			out = append(out, r)
		}
	}
	return out
}

func (m *Model) startSearch() {
	m.searchFrom = m.cursor
	m.ask(modeSearch, "/", "")
}

// searchKey handles a key of the search input.
func (m *Model) searchKey(k Key) {
	switch k.Name {
	case "up", "ctrl+p", "shift+tab":
		m.cursor--
		m.clamp()
		return
	case "down", "ctrl+n", "tab":
		m.cursor++
		m.clamp()
		return
	case "enter":
		if m.input.Value() == "" { // enter on an empty "/" repeats the last search
			m.closeSearch(m.searchFrom)
			m.find(1)
			return
		}
		m.pick(false)
		return
	case "esc", "ctrl+c":
		m.closeSearch(m.searchFrom)
		return
	}
	before := m.input.Value()
	m.input.handle(k)
	if m.input.Value() == before {
		return
	}
	m.cursor, m.offset = 0, 0
	m.clamp()
	// narrowed down to one: take it, unless the text is being deleted
	if len(m.input.Value()) > len(before) && len(m.rows()) == 1 {
		m.pick(true)
	}
}

func (m *Model) closeSearch(cursor int) {
	m.closeInput()
	m.cursor = cursor
	m.clamp()
}

// pick shows everything again with the selected match focused. When it was
// taken before enter, the rest of the word may still be on its way.
func (m *Model) pick(early bool) {
	want := m.input.Value()
	found := m.rows()
	if m.cursor < 0 || m.cursor >= len(found) {
		m.closeSearch(m.searchFrom)
		m.statusf("not found: %s", want)
		return
	}
	// position of the pick among all rows: count the matches before it
	index, seen := 0, -1
	for i, r := range presentations[m.pres].rows(m) {
		if _, _, ok := m.match(r, want); ok {
			if seen++; seen == m.cursor {
				index = i
				break
			}
		}
	}
	col, rest, _ := m.match(found[m.cursor], want)
	m.search = want
	m.closeSearch(index)
	if col >= 0 {
		m.col = col
	}
	if early {
		m.typeahead, m.swallow = []rune(rest), true
	}
}

// swallowed drops keys that only finish the word an early pick cut short,
// so they do not run as commands.
func (m *Model) swallowed(k Key) bool {
	if !m.swallow {
		return false
	}
	if r := []rune(k.Name); len(r) == 1 && len(m.typeahead) > 0 && unicode.ToLower(r[0]) == m.typeahead[0] {
		m.typeahead = m.typeahead[1:]
		return true
	}
	m.swallow, m.typeahead = false, nil
	return k.Name == "enter"
}
