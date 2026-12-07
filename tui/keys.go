package tui

import (
	"strings"
	"unicode/utf8"
)

// Key is one key press, or one paste. Name is "a", "A", "é", "enter",
// "alt+enter", "esc", "up", "ctrl+c" and so on. A bracketed paste has
// Paste set and the pasted text in Text, and no Name.
type Key struct {
	Name  string
	Text  string
	Paste bool
}

const (
	pasteStart = "\x1b[200~"
	pasteEnd   = "\x1b[201~"
)

// csiNames maps the final byte (or "<n>~") of a CSI or SS3 sequence to a key.
var csiNames = map[string]string{
	"A": "up", "B": "down", "C": "right", "D": "left", "H": "home", "F": "end",
	"1~": "home", "7~": "home", "4~": "end", "8~": "end",
	"11~": "f1", "P": "f1", "2~": "insert", "3~": "delete", "5~": "pgup", "6~": "pgdown", "Z": "shift+tab",
}

// keyReader turns terminal bytes into keys. Bytes that end in the middle of
// a sequence or a paste are kept for the next feed.
type keyReader struct {
	buf   []byte
	paste *strings.Builder // non-nil inside a bracketed paste
}

// feed adds bytes and returns the complete keys. final says that no more
// bytes follow right away, so a lone ESC is the Esc key.
func (r *keyReader) feed(b []byte, final bool) []Key {
	r.buf = append(r.buf, b...)
	var keys []Key
	for len(r.buf) > 0 {
		if r.paste != nil {
			s := string(r.buf)
			i := strings.Index(s, pasteEnd)
			if i < 0 {
				// keep a possible partial end marker
				keep := 0
				for k := len(pasteEnd) - 1; k > 0; k-- {
					if strings.HasSuffix(s, pasteEnd[:k]) {
						keep = k
						break
					}
				}
				r.paste.WriteString(s[:len(s)-keep])
				r.buf = r.buf[len(s)-keep:]
				return keys
			}
			r.paste.WriteString(s[:i])
			keys = append(keys, Key{Text: r.paste.String(), Paste: true})
			r.paste = nil
			r.buf = r.buf[i+len(pasteEnd):]
			continue
		}
		k, n := parseKey(r.buf, final)
		if n == 0 {
			return keys // incomplete sequence, wait for more
		}
		r.buf = r.buf[n:]
		if k.Name == "paste-start" {
			r.paste = &strings.Builder{}
			continue
		}
		if k.Name != "" {
			keys = append(keys, k)
		}
	}
	return keys
}

// parseKeys parses a complete chunk of bytes, as one read of a terminal.
func parseKeys(b []byte) []Key {
	var r keyReader
	return r.feed(b, true)
}

// parseKey reads one key from the start of b and returns it with the number
// of bytes used, 0 when b holds only the start of a sequence.
func parseKey(b []byte, final bool) (Key, int) {
	c := b[0]
	switch {
	case c == 0x1b:
		return parseEsc(b, final)
	case c == '\r' || c == '\n':
		return Key{Name: "enter"}, 1
	case c == '\t':
		return Key{Name: "tab"}, 1
	case c == 0x7f || c == 0x08:
		return Key{Name: "backspace"}, 1
	case c == 0:
		return Key{Name: "ctrl+space"}, 1
	case c < 0x20:
		return Key{Name: "ctrl+" + string(rune('a'+c-1))}, 1
	}
	if !utf8.FullRune(b) {
		return Key{}, 0 // the rest of the letter comes with the next read
	}
	r, n := utf8.DecodeRune(b)
	if r == utf8.RuneError {
		return Key{}, n
	}
	return Key{Name: string(r)}, n
}

func parseEsc(b []byte, final bool) (Key, int) {
	if len(b) == 1 {
		if final {
			return Key{Name: "esc"}, 1
		}
		return Key{}, 0
	}
	switch b[1] {
	case '[', 'O':
		// CSI: ESC [ params final (0x40-0x7e); SS3: ESC O final
		for i := 2; i < len(b); i++ {
			c := b[i]
			if c >= 0x40 && c <= 0x7e {
				seq := string(b[2 : i+1])
				if seq == "200~" {
					return Key{Name: "paste-start"}, i + 1
				}
				return Key{Name: csiName(seq)}, i + 1
			}
		}
		if final {
			return Key{}, len(b) // broken sequence, drop it
		}
		return Key{}, 0
	case 0x1b:
		return Key{Name: "esc"}, 1
	}
	k, n := parseKey(b[1:], final)
	if n == 0 {
		return Key{}, 0
	}
	if k.Name == "" {
		return Key{}, n + 1
	}
	return Key{Name: "alt+" + k.Name}, n + 1
}

// csiName names a CSI sequence without the ESC [, e.g. "A", "1;5A", "3~".
// Modifiers are dropped: ctrl+up is up. Unknown sequences have no name.
func csiName(seq string) string {
	if name, ok := csiNames[seq]; ok {
		return name
	}
	final := seq[len(seq)-1:]
	params := seq[:len(seq)-1]
	if p, _, ok := strings.Cut(params, ";"); ok {
		if final == "~" {
			return csiNames[p+"~"]
		}
		return csiNames[final]
	}
	return ""
}
