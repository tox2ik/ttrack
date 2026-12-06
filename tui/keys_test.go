package tui

import (
	"reflect"
	"testing"
)

func names(keys []Key) []string {
	var out []string
	for _, k := range keys {
		if k.Paste {
			out = append(out, "paste:"+k.Text)
		} else {
			out = append(out, k.Name)
		}
	}
	return out
}

func TestParseKeys(t *testing.T) {
	cases := map[string][]string{
		"a":                         {"a"},
		"lq":                        {"l", "q"},
		"\r":                        {"enter"},
		"\n":                        {"enter"},
		"\x1b":                      {"esc"},
		"\x1b\r":                    {"alt+enter"},
		"\x1bx":                     {"alt+x"},
		"\x1b\x1b":                  {"esc", "esc"},
		"\x1b[A\x1b[B":              {"up", "down"},
		"\x1bOA":                    {"up"},
		"\x1b[1;5C":                 {"right"},
		"\x1b[3~":                   {"delete"},
		"\x1b[5~\x1b[6~":            {"pgup", "pgdown"},
		"\x1b[H\x1b[F":              {"home", "end"},
		"\x1b[1~\x1b[4~":            {"home", "end"},
		"\x03":                      {"ctrl+c"},
		"\x0c":                      {"ctrl+l"},
		"\x7f\x08":                  {"backspace", "backspace"},
		"\t":                        {"tab"},
		"ø€😀":                       {"ø", "€", "😀"},
		"\x1b[99X":                  nil, // unknown sequence
		"\x1b[200~a\r\nb\x1b[201~q": {"paste:a\r\nb", "q"},
	}
	for in, want := range cases {
		if got := names(parseKeys([]byte(in))); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestKeyReaderSplitReads(t *testing.T) {
	var r keyReader
	var got []string
	// a sequence, a letter and a paste cut across reads
	for _, chunk := range []string{"\x1b[", "A", "\xc3", "\xb8", "\x1b[200~ab", "c\x1b[2", "01~", "x"} {
		got = append(got, names(r.feed([]byte(chunk), false))...)
	}
	want := []string{"up", "ø", "paste:abc", "x"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if k := names(r.feed([]byte("\x1b"), true)); !reflect.DeepEqual(k, []string{"esc"}) {
		t.Errorf("lone esc at the end of a read: %q", k)
	}
}

func TestLineInput(t *testing.T) {
	in := lineInput{prompt: "> ", limit: 10}
	for _, k := range []string{"h", "e", "l", "l", "o", "left", "left", "X", "home", "Y", "end", "backspace"} {
		in.handle(Key{Name: k})
	}
	if in.Value() != "YhelXl" || in.pos != 6 {
		t.Fatalf("value %q pos %d", in.Value(), in.pos)
	}
	in.handle(Key{Paste: true, Text: "a\tbcdefgh"})
	if in.Value() != "YhelXla bc" {
		t.Errorf("limit: %q", in.Value())
	}
	in.SetValue("one two three")
	in.handle(Key{Name: "ctrl+w"})
	if in.Value() != "one two " {
		t.Errorf("ctrl+w: %q", in.Value())
	}
	in.handle(Key{Name: "ctrl+u"})
	if in.Value() != "" {
		t.Errorf("ctrl+u: %q", in.Value())
	}
	if in.handle(Key{Name: "f1"}) {
		t.Errorf("unknown keys are not editing keys")
	}
}

func TestLineInputViewScrolls(t *testing.T) {
	in := lineInput{prompt: "> "}
	in.SetValue("abcdefghijklmnop")
	v := stripANSI(in.view(10))
	if v != "> jklmnop " {
		t.Errorf("view %q", v)
	}
	in.handle(Key{Name: "home"})
	if v := stripANSI(in.view(10)); v != "> abcdefgh" {
		t.Errorf("view at home %q", v)
	}
	empty := lineInput{prompt: "at: ", placeholder: "hh:mm"}
	if v := stripANSI(empty.view(40)); v != "at:  hh:mm" {
		t.Errorf("placeholder %q", v)
	}
}

func TestColorTags(t *testing.T) {
	got := colorTags("fix @ttrack/tests and #debug, mail a@b")
	want := "fix " + sty(cyan, "@ttrack/tests") + " and " + sty(magenta, "#debug,") + " mail a@b"
	if got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
}
