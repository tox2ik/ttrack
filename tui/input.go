package tui

import (
	"strings"
	"unicode"
)

// lineInput is a one-line text editor: a prompt, the text and a cursor.
type lineInput struct {
	prompt      string
	placeholder string
	text        []rune
	pos         int
	limit       int
}

func (in *lineInput) Value() string { return string(in.text) }

// SetValue replaces the text and puts the cursor at its end.
func (in *lineInput) SetValue(s string) {
	in.text = []rune(s)
	in.pos = len(in.text)
}

// insert adds text at the cursor. Line breaks and tabs become spaces, other
// control characters are dropped.
func (in *lineInput) insert(s string) {
	var add []rune
	for _, r := range s {
		switch {
		case r == '\n' || r == '\r' || r == '\t':
			add = append(add, ' ')
		case unicode.IsControl(r):
		default:
			add = append(add, r)
		}
	}
	if in.limit > 0 && len(in.text)+len(add) > in.limit {
		add = add[:max(0, in.limit-len(in.text))]
	}
	t := make([]rune, 0, len(in.text)+len(add))
	t = append(t, in.text[:in.pos]...)
	t = append(t, add...)
	in.text = append(t, in.text[in.pos:]...)
	in.pos += len(add)
}

// handle edits the text for k and reports whether k was an editing key.
func (in *lineInput) handle(k Key) bool {
	if k.Paste {
		in.insert(k.Text)
		return true
	}
	switch k.Name {
	case "left", "ctrl+b":
		in.pos = max(0, in.pos-1)
	case "right", "ctrl+f":
		in.pos = min(len(in.text), in.pos+1)
	case "home", "ctrl+a":
		in.pos = 0
	case "end", "ctrl+e":
		in.pos = len(in.text)
	case "backspace", "ctrl+h":
		if in.pos > 0 {
			in.text = append(in.text[:in.pos-1], in.text[in.pos:]...)
			in.pos--
		}
	case "delete", "ctrl+d":
		if in.pos < len(in.text) {
			in.text = append(in.text[:in.pos], in.text[in.pos+1:]...)
		}
	case "ctrl+u":
		in.text = in.text[in.pos:]
		in.pos = 0
	case "ctrl+k":
		in.text = in.text[:in.pos]
	case "ctrl+w", "alt+backspace":
		i := in.pos
		for i > 0 && in.text[i-1] == ' ' {
			i--
		}
		for i > 0 && in.text[i-1] != ' ' {
			i--
		}
		in.text = append(in.text[:i], in.text[in.pos:]...)
		in.pos = i
	default:
		if len([]rune(k.Name)) == 1 {
			in.insert(k.Name)
			return true
		}
		return false
	}
	return true
}

// view draws the prompt and the text in width columns, scrolled so the
// cursor (a reversed cell) stays visible.
func (in *lineInput) view(width int) string {
	var b strings.Builder
	b.WriteString(in.prompt)
	avail := width - len([]rune(in.prompt))
	if len(in.text) == 0 && in.placeholder != "" {
		b.WriteString(sty(reverse, " "))
		b.WriteString(sty(faint, cut(in.placeholder, avail-1)))
		return b.String()
	}
	start := 0
	if width > 0 && avail > 1 && in.pos >= avail {
		start = in.pos - avail + 1
	}
	end := len(in.text)
	if width > 0 && avail > 0 && end-start > avail {
		end = start + avail
	}
	for i := start; i < end || i == in.pos; i++ {
		ch := " "
		if i < len(in.text) {
			ch = string(in.text[i])
		}
		if i == in.pos {
			b.WriteString(sty(reverse, ch))
		} else {
			b.WriteString(ch)
		}
		if i >= end {
			break
		}
	}
	return b.String()
}
