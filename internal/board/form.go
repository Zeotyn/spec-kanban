package board

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/zeotyn/spec-kanban/internal/config"
	"github.com/zeotyn/spec-kanban/internal/editor"
	"github.com/zeotyn/spec-kanban/internal/theme"
	"github.com/zeotyn/spec-kanban/internal/work"
)

// The form's levels, indexes into form.levels.
const (
	global = iota
	project
)

// form is the open settings form: both levels as edited and as on disk, the level and row selected
// and the Phase selected in the hide row.
type form struct {
	levels, saved [2]config.Raw
	level, row    int
	phase         work.Phase
	warning       string // a broken file, from the last read
	notice        string // cleared by the next key
	reread        bool   // E read a file again: the Board reloads on close
}

// textEditedMsg reports that the editor ⏎ opened on a text row's temp file at path has exited.
type textEditedMsg struct {
	level int
	key   string
	path  string
	err   error
}

// rawEditedMsg reports that the editor E opened on a level's file has exited.
type rawEditedMsg struct {
	level int
	err   error
}

// openForm opens the settings form, or explains why not.
func (m Model) openForm() (Model, tea.Cmd) {
	if m.config.Levels == nil {
		return m, nil
	}
	g, p, warn, err := m.config.Levels()
	if err != nil {
		m.notice = err.Error()
		return m, nil
	}
	m.form = &form{levels: [2]config.Raw{g, p}, saved: [2]config.Raw{g, p}, warning: warn}
	return m, nil
}

// value is s's value on the form's level and where it comes from.
func (f form) value(s config.Setting) (any, string) {
	if f.level == project {
		return s.Value(f.levels[global], f.levels[project])
	}
	return s.Value(f.levels[global], config.Raw{})
}

// set sets key on the form's level, unsets it for nil.
func (f *form) set(key string, v any) { f.levels[f.level].Set(key, v) }

// choices are s's choices: base gets the branches and its value when that is no branch.
func (m Model) choices(s config.Setting, cur string) []string {
	c := slices.Clone(s.Choices)
	if s.Key == "base" && m.config.Branches != nil {
		c = append(c, m.config.Branches()...)
	}
	if cur != "" && !slices.Contains(c[1:], cur) {
		c = slices.Insert(c, 1, cur)
	}
	return c
}

// formKey applies a key to the open form.
func (m Model) formKey(k tea.KeyMsg) (Model, tea.Cmd) {
	f := *m.form
	f.notice = ""
	s := config.Settings[f.row]
	cur, _ := f.value(s)
	step := 0
	switch k.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "j", "down":
		f.row = min(f.row+1, len(config.Settings)-1)
	case "k", "up":
		f.row = max(f.row-1, 0)
	case "tab":
		if m.project != "" {
			f.level = 1 - f.level
		}
	case "l", "right":
		step = 1
	case "h", "left":
		step = -1
	case " ":
		switch s.Kind {
		case config.Bool:
			f.set(s.Key, !cur.(bool))
		case config.Phases:
			f.togglePhase(cur.([]string))
		}
	case "backspace":
		f.set(s.Key, nil)
	case "enter":
		if s.Kind == config.Text {
			m.form = &f
			return m.editText(s.Key, cur.(string))
		}
	case "u":
		f.levels = f.saved
	case "E":
		if m.config.Path == nil {
			break
		}
		path, err := m.config.Path(f.level == project)
		if err != nil {
			f.notice = err.Error()
			break
		}
		level := f.level
		m.form = &f
		return m, editor.Open(func(err error) tea.Msg { return rawEditedMsg{level, err} }, path)
	case "esc":
		m.form = &f
		return m.closeForm()
	}
	if step != 0 {
		switch s.Kind {
		case config.Choice:
			c := m.choices(s, cur.(string))
			i := (max(slices.Index(c, cur.(string)), 0) + step + len(c)) % len(c)
			if inherited, _ := s.Value(f.levels[global], config.Raw{}); i == 0 && f.level == project && inherited != "" {
				i = (i + step + len(c)) % len(c) // unset would show the inherited value again
			}
			var v any = c[i]
			if i == 0 {
				v = nil // automatic, current branch
			}
			f.set(s.Key, v)
		case config.Number:
			f.set(s.Key, max(cur.(int)+step, 2))
		case config.Phases:
			f.phase = (f.phase + work.Phase(step) + columns) % columns
		}
	}
	m.form = &f
	return m, nil
}

// togglePhase hides the selected Phase or shows it again; the last shown one stays.
func (f *form) togglePhase(hidden []string) {
	var next []string
	for p := work.Draft; p <= work.Archived; p++ {
		if (p == f.phase) != isHidden(hidden, p) {
			next = append(next, p.String())
		}
	}
	if len(next) == columns {
		f.notice = "at least one Phase must stay shown"
		return
	}
	f.set("hide", append([]string{}, next...)) // [] when none is hidden
}

func isHidden(hidden []string, p work.Phase) bool {
	return slices.ContainsFunc(hidden, func(h string) bool { return strings.EqualFold(h, p.String()) })
}

// editText opens key's value alone in the editor in a temp file.
func (m Model) editText(key, value string) (Model, tea.Cmd) {
	f := *m.form
	m.form = &f
	tmp, err := os.CreateTemp("", "kanban-"+key+"-*.md") // .md so editors wrap text
	if err == nil {
		_, err = tmp.WriteString(value)
		if cerr := tmp.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		if tmp != nil {
			os.Remove(tmp.Name())
		}
		f.notice = err.Error()
		return m, nil
	}
	level, path := f.level, tmp.Name()
	return m, editor.Open(func(err error) tea.Msg { return textEditedMsg{level, key, path, err} }, path)
}

// textEdited takes the edited text as the value of msg's key: without trailing line breaks, unset when empty.
func (m Model) textEdited(msg textEditedMsg) Model {
	f := *m.form
	m.form = &f
	b, err := os.ReadFile(msg.path)
	os.Remove(msg.path)
	if err = cmp.Or(msg.err, err); err != nil {
		f.notice = "editor failed: " + err.Error()
		return m
	}
	text := strings.TrimRight(string(b), "\r\n")
	switch {
	case text == "":
		f.levels[msg.level].Set(msg.key, nil)
	case msg.key == "prompt" && !strings.Contains(text, "{change}"):
		f.notice = "the prompt needs {change}; kept the old value"
	default:
		f.levels[msg.level].Set(msg.key, text)
	}
	return m
}

// rawEdited reads msg's level again from disk, dropping its unsaved changes.
func (m Model) rawEdited(msg rawEditedMsg) Model {
	f := *m.form
	m.form = &f
	if msg.err != nil {
		f.notice = "editor failed: " + msg.err.Error()
	}
	g, p, warn, err := m.config.Levels()
	if err != nil {
		f.notice = err.Error()
		return m
	}
	f.levels[msg.level] = [2]config.Raw{g, p}[msg.level]
	f.saved[msg.level] = f.levels[msg.level]
	f.warning, f.reread = warn, true
	return m
}

// closeForm saves the changed levels and closes the form, reloading the Board when a file changed;
// a failed save keeps the form open with the error.
func (m Model) closeForm() (Model, tea.Cmd) {
	f := *m.form
	m.form = &f
	for l := range f.levels {
		if reflect.DeepEqual(f.levels[l], f.saved[l]) || m.config.Save == nil {
			continue
		}
		var levels [2]*config.Raw
		levels[l] = &f.levels[l]
		if err := m.config.Save(levels[global], levels[project]); err != nil {
			f.notice = err.Error()
			return m, nil
		}
		f.saved[l], f.reread = f.levels[l], true // a later u keeps what is on disk
	}
	m.form = nil
	if f.reread {
		m.reloadConfig()
	}
	return m, nil
}

// formView renders the settings form, framed when the frame fits, else cut to the view.
func (m Model) formView() string {
	f := *m.form
	w := max(20, min(m.width-2, 100))
	levels := []string{"Global", "Project " + filepath.Base(m.project)}
	if m.project == "" {
		levels = levels[:1]
	}
	for i := range levels {
		if i == f.level {
			levels[i] = theme.AccentBold.Render(levels[i])
		} else {
			levels[i] = theme.Faint.Render(levels[i])
		}
	}
	lines := []string{"Settings  " + strings.Join(levels, "  ")}
	if f.warning != "" { // above the rows: a short view cuts the bottom
		lines = append(lines, lipgloss.NewStyle().Width(w).Foreground(theme.Attention).Render(f.warning))
	}
	if f.notice != "" {
		lines = append(lines, lipgloss.NewStyle().Width(w).Render(f.notice))
	}
	lines = append(lines, "")
	prompt, _ := f.value(config.Lookup("prompt"))
	for i, s := range config.Settings {
		v, origin := f.value(s)
		mark := " "
		if i == f.row {
			mark = theme.AccentBold.Render("▌")
		}
		text := f.show(s, v, i == f.row)
		line := fmt.Sprintf(" %-13s ", s.Label)
		ignored := s.Key == "instructions" && prompt != ""
		tail := "  " + origin
		if ignored {
			tail += " · ignored because prompt is set"
		}
		if s.Kind == config.Text || s.Kind == config.Choice { // plain text: the hide row is styled
			text = FitName(text, max(1, w-lipgloss.Width(line)-lipgloss.Width(tail)-1))
		}
		text += strings.Repeat(" ", max(0, 20-lipgloss.Width(text))) // origins in one column
		if ignored {
			lines = append(lines, mark+theme.Faint.Render(line+text+tail))
			continue
		}
		lines = append(lines, mark+line+text+theme.Faint.Render(tail))
	}
	help := lipgloss.NewStyle().Width(w).Render(config.Settings[f.row].Help)
	lines = append(lines, "", theme.Faint.Render(help), "")
	lines = append(lines, lipgloss.NewStyle().Width(w).Render(theme.Faint.Render(
		"j/k row · space/←→ change · ⏎ edit text · ⌫ unset · tab level · E file · u undo · esc save and close")))
	text := strings.Join(lines, "\n")
	if lipgloss.Height(text)+2 <= m.height && lipgloss.Width(text)+2 <= m.width {
		return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.Dim).Render(text)
	}
	return lipgloss.NewStyle().MaxWidth(m.width).MaxHeight(m.height).Render(text)
}

// show is v as a row shows it; the selected hide row lists every Phase with the selected one highlighted.
func (f form) show(s config.Setting, v any, selected bool) string {
	switch v := v.(type) {
	case bool:
		if v {
			return "on"
		}
		return "off"
	case int:
		return strconv.Itoa(v)
	case []string:
		if !selected {
			var hidden []string
			for p := work.Draft; p <= work.Archived; p++ {
				if isHidden(v, p) {
					hidden = append(hidden, p.String())
				}
			}
			if len(hidden) == 0 {
				return "none"
			}
			return strings.Join(hidden, ", ")
		}
		var all []string
		for p := work.Draft; p <= work.Archived; p++ {
			box := "[ ] "
			if isHidden(v, p) {
				box = "[x] "
			}
			if p == f.phase {
				all = append(all, theme.AccentBold.Render(box+p.String()))
				continue
			}
			all = append(all, box+p.String())
		}
		return strings.Join(all, " ")
	case string:
		switch {
		case v != "" && strings.Contains(v, "\n"):
			return strings.SplitN(v, "\n", 2)[0] + " …"
		case v != "":
			return v
		case s.Kind == config.Choice:
			return s.Choices[0]
		case s.Key == "prompt":
			return "the Source's prompt"
		}
		return "none"
	}
	return fmt.Sprint(v)
}
