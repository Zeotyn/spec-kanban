// Package herdrconf adds what spec-kanban needs to herdr's config.toml. It edits the file as text,
// line by line, so the user's comments and order stay: it only inserts lines and raises numbers.
// Rows it cannot append to are skipped; other layouts it does not recognise are left for herdr
// config check to reject.
package herdrconf

import (
	"fmt"
	"strconv"
	"strings"
)

// State is what Apply did with an Item.
type State string

const (
	Added   State = "added"
	There   State = "already there"
	Skipped State = "skipped"
)

// Item is one thing Apply adds, with what it did and, when skipped, why.
type Item struct {
	What  string
	State State
	Why   string
}

// The lines of the repository's herdr-config.toml snippet; a test keeps them equal.
var (
	keyLines = []string{
		`[[keys.command]]`,
		`key = "prefix+o"`,
		`type = "plugin_action"`,
		`command = "spec-kanban-open"`,
	}
	defaultRows = []string{
		`  ["state_icon", "workspace"],`,
		`  ["branch", "git_status"],`,
	}
	rows = []struct{ token, line string }{
		{"$kanban_change", `  [{ token = "$kanban_change", rules = [{ starts_with = "▰▰▰▰▰▰", bold = true }] }],`},
		{"$kanban_stage", `  [{ token = "$kanban_stage" }],`},
		{`"$kanban"`, `  [{ token = "$kanban", dim = true }],`}, // quoted, so $kanban_change does not count
	}
	widths = []struct {
		key string
		min int
	}{{"sidebar_width", 34}, {"sidebar_max_width", 36}}
)

// Apply returns src with the keybinding, the sidebar rows and the sidebar widths added, and an
// Item for each. src comes back unchanged when nothing is missing.
func Apply(src string) (string, []Item) {
	var lines []string
	if src != "" {
		lines = strings.Split(strings.TrimSuffix(src, "\n"), "\n")
	}
	var items, more []Item
	lines, items = addWidths(lines)
	lines, more = addRows(lines)
	items = append(items, more...)
	lines, more = addKey(lines)
	items = append(items, more...)
	for _, it := range items {
		if it.State == Added {
			return strings.Join(lines, "\n") + "\n", items
		}
	}
	return src, items
}

func addWidths(lines []string) ([]string, []Item) {
	ui := find(parse(lines), "ui", false)
	if ui == nil {
		block := []string{"[ui]"}
		var items []Item
		for _, w := range widths {
			block = append(block, fmt.Sprintf("%s = %d", w.key, w.min))
			items = append(items, Item{What: block[len(block)-1], State: Added})
		}
		return appendBlock(lines, block), items
	}
	var items []Item
	at, width := ui.head+1, 0
	for _, w := range widths {
		w.min = max(w.min, width) // the max never caps the width the file keeps
		what := fmt.Sprintf("%s = %d", w.key, w.min)
		k := find(parse(lines), "ui", false).key(w.key) // parsed again: an insert moves the lines below it
		if k == nil {
			lines = insert(lines, at, what)
			at++
			items = append(items, Item{What: what, State: Added})
			continue
		}
		at = max(at, k.last+1) // a missing key goes after the ones there
		n, err := strconv.Atoi(k.value)
		width = max(w.min, n)
		switch {
		case err != nil:
			items = append(items, Item{What: what, State: Skipped, Why: fmt.Sprintf("%s is %s, not a number", w.key, k.value)})
		case n >= w.min:
			items = append(items, Item{What: fmt.Sprintf("%s = %d", w.key, n), State: There})
		default:
			l := lines[k.line]
			start := strings.LastIndex(code(l), k.value)
			lines[k.line] = l[:start] + strconv.Itoa(w.min) + l[start+len(k.value):]
			items = append(items, Item{What: what + fmt.Sprintf(" (was %d)", n), State: Added})
		}
	}
	return lines, items
}

func addRows(lines []string) ([]string, []Item) {
	items := make([]Item, len(rows))
	for i, r := range rows {
		items[i] = Item{What: "sidebar row " + strings.Trim(r.token, `"`), State: Added}
	}
	spaces := find(parse(lines), "ui.sidebar.spaces", false)
	if spaces == nil {
		block := append([]string{"[ui.sidebar.spaces]", "rows = ["}, defaultRows...)
		for _, r := range rows {
			block = append(block, r.line)
		}
		return appendBlock(lines, append(block, "]")), items
	}
	k := spaces.key("rows")
	if k == nil { // herdr's default rows apply until rows is set
		block := append([]string{"rows = ["}, defaultRows...)
		for _, r := range rows {
			block = append(block, r.line)
		}
		return insert(lines, spaces.head+1, append(block, "]")...), items
	}
	var missing []string
	for i, r := range rows {
		single := strings.ReplaceAll(r.token, `"`, "'")
		for _, l := range lines[k.line : k.last+1] {
			if c := code(l); strings.Contains(c, r.token) || strings.Contains(c, single) {
				items[i].State = There
			}
		}
		if items[i].State == Added {
			missing = append(missing, r.line)
		}
	}
	if len(missing) == 0 {
		return lines, items
	}
	if why := closable(lines, k); why != "" {
		for i := range items {
			if items[i].State == Added {
				items[i].State, items[i].Why = Skipped, why+"; add the row by hand as in herdr-config.toml"
			}
		}
		return lines, items
	}
	return insert(lines, k.last, missing...), items
}

// closable is why rows cannot take new lines before its closing bracket, or "".
func closable(lines []string, k *key) string {
	if k.last == k.line || strings.TrimSpace(code(lines[k.last])) != "]" {
		return "rows does not end with ] on a line of its own"
	}
	for i := k.last - 1; i >= k.line; i-- {
		c := strings.TrimSpace(code(lines[i]))
		if c == "" {
			continue
		}
		if !strings.HasSuffix(c, ",") && (i > k.line || !strings.HasSuffix(c, "[")) {
			return "the last row in rows has no trailing comma"
		}
		break
	}
	return ""
}

func addKey(lines []string) ([]string, []Item) {
	what := "keybinding prefix+o → spec-kanban-open"
	var taken string
	for _, s := range parse(lines) {
		if s.name != "keys.command" || !s.array {
			continue
		}
		cmd, key := "", ""
		if k := s.key("command"); k != nil {
			cmd = unquote(k.value)
		}
		if k := s.key("key"); k != nil {
			key = unquote(k.value)
		}
		if cmd == "spec-kanban-open" {
			return lines, []Item{{What: fmt.Sprintf("keybinding %s → spec-kanban-open", key), State: There}}
		}
		if key == "prefix+o" && taken == "" {
			taken = cmd
		}
	}
	if taken != "" {
		return lines, []Item{{What: what, State: Skipped,
			Why: fmt.Sprintf(`prefix+o is bound to %s; to bind spec-kanban-open to another key, add [[keys.command]] with key = "<key>", type = "plugin_action", command = "spec-kanban-open"`, taken)}}
	}
	return appendBlock(lines, keyLines), []Item{{What: what, State: Added}}
}

// section is a TOML table: its header line (-1 for the top), whether it is an array table, and
// the keys set in it.
type section struct {
	name  string
	array bool
	head  int
	keys  []key
}

// key is a key set on line whose value ends on last; value is its first line without the comment.
type key struct {
	name       string
	value      string
	line, last int
}

func (s *section) key(name string) *key {
	for i := range s.keys {
		if s.keys[i].name == name {
			return &s.keys[i]
		}
	}
	return nil
}

func find(secs []section, name string, array bool) *section {
	for i := range secs {
		if secs[i].name == name && secs[i].array == array {
			return &secs[i]
		}
	}
	return nil
}

// parse finds the tables and their keys. A line inside an open bracket belongs to the key above.
func parse(lines []string) []section {
	secs := []section{{head: -1}}
	depth := 0
	for i, l := range lines {
		c, n := scan(l)
		c = strings.TrimSpace(c)
		s := &secs[len(secs)-1]
		if depth == 0 && strings.HasPrefix(c, "[") {
			name := strings.TrimSpace(strings.Trim(c, "[]"))
			secs = append(secs, section{name: name, array: strings.HasPrefix(c, "[["), head: i})
			continue
		}
		if depth == 0 {
			if name, value, ok := strings.Cut(c, "="); ok {
				s.keys = append(s.keys, key{name: unquote(strings.TrimSpace(name)), value: strings.TrimSpace(value), line: i})
			}
		}
		if k := len(s.keys); k > 0 && (depth > 0 || s.keys[k-1].line == i) {
			s.keys[k-1].last = i
		}
		depth = max(depth+n, 0)
	}
	return secs
}

// code is l without its comment.
func code(l string) string {
	c, _ := scan(l)
	return c
}

// scan returns l without its comment and the number of [ minus ] in it outside strings.
func scan(l string) (string, int) {
	n := 0
	var quote byte
	for i := 0; i < len(l); i++ {
		switch ch := l[i]; {
		case quote != 0:
			if ch == '\\' && quote == '"' {
				i++
			} else if ch == quote {
				quote = 0
			}
		case ch == '"' || ch == '\'':
			quote = ch
		case ch == '#':
			return l[:i], n
		case ch == '[':
			n++
		case ch == ']':
			n--
		}
	}
	return l, n
}

func unquote(v string) string { return strings.Trim(v, `"'`) }

func insert(lines []string, at int, add ...string) []string {
	return append(lines[:at:at], append(add, lines[at:]...)...)
}

// appendBlock appends block at the end, after a blank line unless the file is empty or ends in one.
func appendBlock(lines, block []string) []string {
	if len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) != "" {
		lines = append(lines, "")
	}
	return append(lines, block...)
}
