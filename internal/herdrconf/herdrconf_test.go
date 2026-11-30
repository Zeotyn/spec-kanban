package herdrconf

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

const keyBlock = `[[keys.command]]
key = "prefix+o"
type = "plugin_action"
command = "spec-kanban-open"
`

const kanbanRows = `  [{ token = "$kanban_change", rules = [{ starts_with = "▰▰▰▰▰▰", bold = true }] }],
  [{ token = "$kanban_stage" }],
  [{ token = "$kanban", dim = true }],
`

const fresh = `[ui]
sidebar_width = 34
sidebar_max_width = 36

[ui.sidebar.spaces]
rows = [
  ["state_icon", "workspace"],
  ["branch", "git_status"],
` + kanbanRows + `]

` + keyBlock

func states(items []Item) []string {
	var s []string
	for _, it := range items {
		s = append(s, string(it.State))
	}
	return s
}

var (
	allAdded = []string{"added", "added", "added", "added", "added", "added"}
	allThere = []string{"already there", "already there", "already there", "already there", "already there", "already there"}
)

func TestApply(t *testing.T) {
	tests := []struct {
		name, src, want string
		states          []string
	}{
		{"empty file", "", fresh, allAdded},
		{"second run", fresh, fresh, allThere},
		{"own rows and comments", `# my herdr config
[ui] # look
theme = "dark"   # keep me

[ui.sidebar.spaces]
# my rows
rows = [
  ["workspace"], # mine
  # a comment
]

[[keys.command]]
key = "prefix+g"
type = "plugin_action"
command = "other"
`, `# my herdr config
[ui] # look
sidebar_width = 34
sidebar_max_width = 36
theme = "dark"   # keep me

[ui.sidebar.spaces]
# my rows
rows = [
  ["workspace"], # mine
  # a comment
` + kanbanRows + `]

[[keys.command]]
key = "prefix+g"
type = "plugin_action"
command = "other"

` + keyBlock, allAdded},
		{"widths raised, larger kept", "[ui]\nsidebar_width = 40\nsidebar_max_width = 20 # narrow\n",
			"[ui]\nsidebar_width = 40\nsidebar_max_width = 40 # narrow\n\n[ui.sidebar.spaces]\nrows = [\n  [\"state_icon\", \"workspace\"],\n  [\"branch\", \"git_status\"],\n" + kanbanRows + "]\n\n" + keyBlock,
			[]string{"already there", "added", "added", "added", "added", "added"}},
		{"only max width, below", "[ui]\nsidebar_max_width = 20\n",
			"[ui]\nsidebar_width = 34\nsidebar_max_width = 36\n\n[ui.sidebar.spaces]\nrows = [\n  [\"state_icon\", \"workspace\"],\n  [\"branch\", \"git_status\"],\n" + kanbanRows + "]\n\n" + keyBlock,
			allAdded},
		{"only max width, kept", "[ui]\nsidebar_max_width = 34\n",
			"[ui]\nsidebar_width = 34\nsidebar_max_width = 36\n\n[ui.sidebar.spaces]\nrows = [\n  [\"state_icon\", \"workspace\"],\n  [\"branch\", \"git_status\"],\n" + kanbanRows + "]\n\n" + keyBlock,
			allAdded},
		{"commented and single-quoted rows", "[ui.sidebar.spaces]\nrows = [\n  # [{ token = \"$kanban_change\" }],\n  [{ token = '$kanban' }],\n  [{ token = '$kanban_stage' }],\n]\n",
			"[ui.sidebar.spaces]\nrows = [\n  # [{ token = \"$kanban_change\" }],\n  [{ token = '$kanban' }],\n  [{ token = '$kanban_stage' }],\n" + strings.SplitAfter(kanbanRows, "\n")[0] + "]\n\n[ui]\nsidebar_width = 34\nsidebar_max_width = 36\n\n" + keyBlock,
			[]string{"added", "added", "added", "already there", "already there", "added"}},
		{"key taken", "[[keys.command]]\nkey = \"prefix+o\"\ntype = \"action\"\ncommand = \"open_notification_target\"\n",
			"[[keys.command]]\nkey = \"prefix+o\"\ntype = \"action\"\ncommand = \"open_notification_target\"\n\n[ui]\nsidebar_width = 34\nsidebar_max_width = 36\n\n[ui.sidebar.spaces]\nrows = [\n  [\"state_icon\", \"workspace\"],\n  [\"branch\", \"git_status\"],\n" + kanbanRows + "]\n",
			[]string{"added", "added", "added", "added", "added", "skipped"}},
		{"bound elsewhere", "[[keys.command]]\nkey = \"alt+k\"\ntype = \"plugin_action\"\ncommand = \"spec-kanban-open\"\n",
			"[[keys.command]]\nkey = \"alt+k\"\ntype = \"plugin_action\"\ncommand = \"spec-kanban-open\"\n\n[ui]\nsidebar_width = 34\nsidebar_max_width = 36\n\n[ui.sidebar.spaces]\nrows = [\n  [\"state_icon\", \"workspace\"],\n  [\"branch\", \"git_status\"],\n" + kanbanRows + "]\n",
			[]string{"added", "added", "added", "added", "added", "already there"}},
		{"some rows there, no trailing newline", "[ui.sidebar.spaces]\nrows = [\n  [{ token = \"$kanban\" }],\n]",
			"[ui.sidebar.spaces]\nrows = [\n  [{ token = \"$kanban\" }],\n" + strings.Join(strings.SplitAfter(kanbanRows, "\n")[:2], "") + "]\n\n[ui]\nsidebar_width = 34\nsidebar_max_width = 36\n\n" + keyBlock,
			[]string{"added", "added", "added", "added", "already there", "added"}},
		{"table without rows", "[ui.sidebar.spaces]\n",
			"[ui.sidebar.spaces]\nrows = [\n  [\"state_icon\", \"workspace\"],\n  [\"branch\", \"git_status\"],\n" + kanbanRows + "]\n\n[ui]\nsidebar_width = 34\nsidebar_max_width = 36\n\n" + keyBlock,
			allAdded},
		{"last row without comma", "[ui.sidebar.spaces]\nrows = [\n  [\"branch\"]\n]\n",
			"[ui.sidebar.spaces]\nrows = [\n  [\"branch\"]\n]\n\n[ui]\nsidebar_width = 34\nsidebar_max_width = 36\n\n" + keyBlock,
			[]string{"added", "added", "skipped", "skipped", "skipped", "added"}},
		{"wide width, no max", "[ui]\nsidebar_width = 50\n",
			"[ui]\nsidebar_width = 50\nsidebar_max_width = 50\n\n[ui.sidebar.spaces]\nrows = [\n  [\"state_icon\", \"workspace\"],\n  [\"branch\", \"git_status\"],\n" + kanbanRows + "]\n\n" + keyBlock,
			[]string{"already there", "added", "added", "added", "added", "added"}},
		{"first row on the rows line without comma", "[ui.sidebar.spaces]\nrows = [ [\"branch\"]\n]\n",
			"[ui.sidebar.spaces]\nrows = [ [\"branch\"]\n]\n\n[ui]\nsidebar_width = 34\nsidebar_max_width = 36\n\n" + keyBlock,
			[]string{"added", "added", "skipped", "skipped", "skipped", "added"}},
		{"rows on one line", "[ui.sidebar.spaces]\nrows = [[\"branch\"]]\n",
			"[ui.sidebar.spaces]\nrows = [[\"branch\"]]\n\n[ui]\nsidebar_width = 34\nsidebar_max_width = 36\n\n" + keyBlock,
			[]string{"added", "added", "skipped", "skipped", "skipped", "added"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, items := Apply(tt.src)
			if got != tt.want {
				t.Errorf("file\n got:\n%s\nwant:\n%s", got, tt.want)
			}
			if s := states(items); !reflect.DeepEqual(s, tt.states) {
				t.Errorf("states %q, want %q", s, tt.states)
			}
			for _, it := range items {
				if it.State == Skipped && it.Why == "" {
					t.Errorf("%s skipped without a reason", it.What)
				}
			}
		})
	}
}

func TestApplyNamesTheConflict(t *testing.T) {
	_, items := Apply("[[keys.command]]\nkey = \"prefix+o\"\ncommand = \"open_notification_target\"\n")
	why := items[len(items)-1].Why
	if !strings.Contains(why, "open_notification_target") || !strings.Contains(why, `command = "spec-kanban-open"`) {
		t.Errorf("reason %q should name the bound command and the action to bind elsewhere", why)
	}
}

// The package adds what the repository's snippet holds, so the action and the file cannot drift.
func TestMatchesSnippet(t *testing.T) {
	b, err := os.ReadFile("../../herdr-config.toml")
	if err != nil {
		t.Fatal(err)
	}
	snippet := string(b)
	got, _ := Apply("")
	for _, part := range []string{keyBlock, "[ui.sidebar.spaces]\nrows = [\n  [\"state_icon\", \"workspace\"],\n  [\"branch\", \"git_status\"],\n" + kanbanRows + "]\n", "sidebar_width = 34", "sidebar_max_width = 36"} {
		if !strings.Contains(snippet, part) {
			t.Errorf("herdr-config.toml lacks\n%s", part)
		}
		if !strings.Contains(got, part) {
			t.Errorf("Apply adds no\n%s", part)
		}
	}
}
