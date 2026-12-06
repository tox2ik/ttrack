package model

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

const tagTrim = ".,;:!?)\"'"

// ParseTags returns the projects (`@name`, `@name/sub`) and tags (`#name`)
// of a note, lower case, without trailing punctuation, in order, once each.
func ParseTags(note string) (projects, tags []string) {
	seen := map[string]bool{}
	for _, w := range strings.Fields(note) {
		if len(w) < 2 || (w[0] != '@' && w[0] != '#') {
			continue
		}
		name := strings.ToLower(strings.TrimRight(w[1:], tagTrim))
		name = strings.Trim(name, "/")
		if name == "" || seen[w[:1]+name] {
			continue
		}
		seen[w[:1]+name] = true
		if w[0] == '@' {
			projects = append(projects, name)
		} else {
			tags = append(tags, name)
		}
	}
	return
}

// IsFilterWord says whether a command line word is a filter: @project,
// #tag or tag:name.
func IsFilterWord(w string) bool {
	return len(w) > 1 && (w[0] == '@' || w[0] == '#') ||
		strings.HasPrefix(strings.ToLower(w), "tag:") && len(w) > 4
}

// matchesFilter says whether a note has the filter word: `@x` matches the
// project x and its subtasks x/..., `#x` and `tag:x` the tag x.
func matchesFilter(note, filter string) bool {
	f := strings.ToLower(filter)
	if strings.HasPrefix(f, "tag:") {
		f = "#" + f[4:]
	}
	projects, tags := ParseTags(note)
	name := strings.Trim(strings.TrimRight(f[1:], tagTrim), "/")
	if f[0] == '@' {
		for _, p := range projects {
			if p == name || strings.HasPrefix(p, name+"/") {
				return true
			}
		}
		return false
	}
	for _, t := range tags {
		if t == name {
			return true
		}
	}
	return false
}

// Filter keeps the sessions whose note matches every filter word.
// No filters keeps everything.
func (tt Tuples) Filter(filters []string) Tuples {
	if len(filters) == 0 {
		return tt
	}
	out := Tuples{Items: []Tuple{}}
	for _, t := range tt.Items {
		ok := true
		for _, f := range filters {
			ok = ok && matchesFilter(t.Note(), f)
		}
		if ok {
			out.Items = append(out.Items, t)
		}
	}
	return out
}

// LastClosed is the last session with an out-record, ok is false when
// there is none.
func (tt Tuples) LastClosed() (Tuple, bool) {
	for i := len(tt.Items) - 1; i >= 0; i-- {
		if tt.Items[i].Out.IsValid() {
			return tt.Items[i], true
		}
	}
	return Tuple{}, false
}

// TagHours is one line of `tt tags`: "@acme", "#debug" or "(none)".
type TagHours struct {
	Name    string
	Seconds int64
}

// HoursPerTag sums the finished sessions per project, per tag, and those
// with neither as "(none)". A project includes its subtasks: @a/b counts
// for @a/b and @a. Projects come first, then tags, each sorted by name.
func (tt Tuples) HoursPerTag() []TagHours {
	sums := map[string]int64{}
	for _, t := range tt.Items {
		if !t.IsValid() {
			continue
		}
		projects, tags := ParseTags(t.Note())
		names := map[string]bool{}
		for _, p := range projects {
			parts := strings.Split(p, "/")
			for i := range parts {
				names["@"+strings.Join(parts[:i+1], "/")] = true
			}
		}
		for _, tg := range tags {
			names["#"+tg] = true
		}
		if len(names) == 0 {
			names["(none)"] = true
		}
		for n := range names {
			sums[n] += t.Seconds
		}
	}
	out := make([]TagHours, 0, len(sums))
	for n, s := range sums {
		out = append(out, TagHours{n, s})
	}
	rank := func(n string) int {
		switch n[0] {
		case '@':
			return 0
		case '#':
			return 1
		}
		return 2
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].Name, out[j].Name
		if rank(a) != rank(b) {
			return rank(a) < rank(b)
		}
		return a < b
	})
	return out
}

// ReportTags prints the hours per project and tag, one per line.
func (tt Tuples) ReportTags(ow io.Writer) error {
	rows := tt.HoursPerTag()
	width := 0
	for _, r := range rows {
		width = max(width, len(r.Name))
	}
	for _, r := range rows {
		if _, err := fmt.Fprintf(ow, "%-*s %6.2f\n", width, r.Name, float64(r.Seconds)/3600); err != nil {
			return err
		}
	}
	return nil
}
