package tui

import (
	"regexp"
	"strings"
)

// style is an ANSI SGR on/off pair. Each style turns off only itself, so
// styles nest: a coloured tag inside the reversed cursor row stays reversed.
type style struct{ on, off string }

var (
	reverse = style{"\x1b[7m", "\x1b[27m"}
	faint   = style{"\x1b[2m", "\x1b[22m"}
	strike  = style{"\x1b[9m", "\x1b[29m"}
	red     = style{"\x1b[31m", "\x1b[39m"}
	cyan    = style{"\x1b[36m", "\x1b[39m"}
	magenta = style{"\x1b[35m", "\x1b[39m"}
)

func sty(s style, text string) string {
	if text == "" {
		return ""
	}
	return s.on + text + s.off
}

// cut shortens s to n runes, ending in "~" when something was cut.
// n <= 0 means no limit.
func cut(s string, n int) string {
	if n <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n == 1 {
		return "~"
	}
	return string(r[:n-1]) + "~"
}

var tagWord = regexp.MustCompile(`(^|\s)([@#][^\s]+)`)

// colorTags colours the @project and #tag words of a note.
func colorTags(note string) string {
	return tagWord.ReplaceAllStringFunc(note, func(m string) string {
		lead := m[:len(m)-len(strings.TrimLeft(m, " \t"))]
		w := m[len(lead):]
		if strings.HasPrefix(w, "@") {
			return lead + sty(cyan, w)
		}
		return lead + sty(magenta, w)
	})
}

var ansiSeq = regexp.MustCompile("\x1b\\[[0-9;?]*[a-zA-Z~]")

// stripANSI removes escape sequences, for measuring and tests.
func stripANSI(s string) string { return ansiSeq.ReplaceAllString(s, "") }
