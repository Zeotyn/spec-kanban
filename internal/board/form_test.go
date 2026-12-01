package board

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/zeotyn/spec-kanban/internal/config"
	"github.com/zeotyn/spec-kanban/internal/work"
)

// fakeConfig is the config behind a form: the levels on disk, what Save got and how often Reload ran.
type fakeConfig struct {
	global, project config.Raw
	warn            string
	saveErr         error
	saves           [][2]*config.Raw
	reloads         int
}

func (f *fakeConfig) config() Config {
	return Config{
		Levels: func() (config.Raw, config.Raw, string, error) { return f.global, f.project, f.warn, nil },
		Save: func(g, p *config.Raw) error {
			f.saves = append(f.saves, [2]*config.Raw{g, p})
			return f.saveErr
		},
		Branches: func() []string { return []string{"develop", "main"} },
		Path: func(project bool) (string, error) {
			if project {
				return "/cfg/projects/x.json", nil
			}
			return "/cfg/config.json", nil
		},
		Reload: func() ([columns]bool, Wave, string) {
			f.reloads++
			return [columns]bool{work.Archived: true}, Wave{Size: 1}, f.warn
		},
	}
}

// withForm is a Board with f's config and the form open.
func withForm(t *testing.T, f *fakeConfig) Model {
	t.Helper()
	m := keys(board(t, 120, 30, fixture).WithConfig(f.config()), "c")
	if m.form == nil {
		t.Fatalf("c must open the form:\n%s", m.View())
	}
	return m
}

// row is the line of the form's view that shows label.
func row(t *testing.T, m Model, label string) string {
	t.Helper()
	for _, l := range strings.Split(m.View(), "\n") {
		if strings.Contains(l, " "+label+"  ") {
			return l
		}
	}
	t.Fatalf("no row %q in:\n%s", label, m.View())
	return ""
}

func wantRow(t *testing.T, m Model, label string, parts ...string) {
	t.Helper()
	r := row(t, m, label)
	for _, p := range parts {
		if !strings.Contains(r, p) {
			t.Errorf("row %q lacks %q", r, p)
		}
	}
}

func ptr[T any](v T) *T { return &v }

func TestFormShowsSettings(t *testing.T) {
	m := withForm(t, &fakeConfig{global: config.Raw{Commit: ptr(true)}})
	for _, s := range config.Settings {
		row(t, m, s.Label)
	}
	wantRow(t, m, "Commit plan", "on", "global")
	wantRow(t, m, "Worktree", "on", "default")
	wantRow(t, m, "Agent", "automatic", "default")
	wantRow(t, m, "Wave size", "5", "default")
	wantRow(t, m, "Prompt", "the Source's prompt", "default")
	if v := m.View(); !strings.Contains(v, config.Settings[0].Help[:30]) || !strings.Contains(v, "Global") {
		t.Errorf("the help of the selected row and the level must show:\n%s", v)
	}
	if m = keys(m, "j"); !strings.Contains(m.View(), config.Settings[1].Help[:30]) {
		t.Errorf("j must select the next row:\n%s", m.View())
	}
	if m = keys(m, "k", "k"); !strings.Contains(m.View(), config.Settings[0].Help[:30]) {
		t.Errorf("k must stop at the first row:\n%s", m.View())
	}
	if m = keys(m, "tab"); !strings.Contains(m.View(), "Project proj") || m.form.level != project {
		t.Errorf("tab must switch to the Project level and name the Project:\n%s", m.View())
	}
	wantRow(t, m, "Commit plan", "on", "global")
	if m = keys(m, "tab"); m.form.level != global {
		t.Error("tab must switch back")
	}
}

func TestFormControls(t *testing.T) {
	f := &fakeConfig{}
	m := withForm(t, f)
	m = keys(m, "j", " ") // worktree
	wantRow(t, m, "Worktree", "off", "global")
	m = keys(m, "j", "right") // base
	wantRow(t, m, "Base", "develop", "global")
	m = keys(m, "right", "right")
	wantRow(t, m, "Base", "current branch", "default")
	m = keys(m, "left")
	wantRow(t, m, "Base", "main", "global")
	m = keys(m, "j", "j", "l", "l") // source
	wantRow(t, m, "Source", "speckit", "global")
	m = keys(m, "j", " ", "right", " ", "right", " ", "right", " ") // hide Draft, Ready, In Progress, Review
	wantRow(t, m, "Hide", "[x] Draft", "[x] Review", "[ ] Archived", "global")
	if m = keys(m, "right", " "); !strings.Contains(m.View(), "at least one Phase must stay shown") {
		t.Errorf("hiding the last shown Phase must be refused:\n%s", m.View())
	}
	wantRow(t, m, "Hide", "[ ] Archived")
	m = keys(m, "left", " ")
	wantRow(t, m, "Hide", "[ ] Review")
	m = keys(m, "j", "left", "left", "left", "left") // wave size 5 → never below 2
	wantRow(t, m, "Wave size", "2", "global")
	m = keys(m, "right")
	wantRow(t, m, "Wave size", "3", "global")
	m = keys(m, "backspace")
	wantRow(t, m, "Wave size", "5", "default")
	if got := f.saves; len(got) != 0 {
		t.Errorf("nothing is saved before esc: %v", got)
	}
}

func TestFormInherit(t *testing.T) {
	f := &fakeConfig{global: config.Raw{Base: ptr("main")}, project: config.Raw{Base: ptr("develop"), Commit: ptr(true)}}
	m := keys(withForm(t, f), "tab", "j", "j")
	wantRow(t, m, "Base", "develop", "project")
	m = keys(m, "backspace")
	wantRow(t, m, "Base", "main", "global")
	m = keys(m, "esc")
	if len(f.saves) != 1 || f.saves[0][0] != nil || !reflect.DeepEqual(f.saves[0][1], &config.Raw{Commit: ptr(true)}) {
		t.Errorf("esc must save the Project level alone without base: %v", f.saves)
	}
	if m.form != nil || f.reloads != 1 {
		t.Errorf("esc must close the form and reload, reloads %d", f.reloads)
	}
}

// editText opens the text row n of m's form in a fake editor that finds before and writes after.
func editText(t *testing.T, m Model, n int, before, after string) Model {
	t.Helper()
	var args *[]string
	args = fakeEditor(t, func() {
		path := (*args)[len(*args)-1]
		if b, err := os.ReadFile(path); err != nil || string(b) != before {
			t.Errorf("the editor must get the value alone: %q, %v", b, err)
		}
		if err := os.WriteFile(path, []byte(after), 0o644); err != nil {
			t.Fatal(err)
		}
	})
	for range n {
		m = keys(m, "j")
	}
	m, cmd := pressEnter(m)
	if cmd == nil {
		t.Fatal("⏎ on a text row must open the editor")
	}
	m = send(m, cmd())
	if _, err := os.Stat((*args)[len(*args)-1]); !os.IsNotExist(err) {
		t.Errorf("the temp file must go: %v", err)
	}
	return m
}

func TestFormText(t *testing.T) {
	f := &fakeConfig{global: config.Raw{Instructions: ptr("with TDD")}}
	m := editText(t, withForm(t, f), 7, "with TDD", "with ponytail\r\n\n")
	wantRow(t, m, "Instructions", "with ponytail", "global")
	if r := row(t, m, "Instructions"); strings.Contains(r, "…") {
		t.Errorf("trailing line breaks must go: %q", r)
	}
	m = editText(t, keys(m, "k", "k", "k", "k", "k", "k", "k"), 7, "with ponytail", "")
	wantRow(t, m, "Instructions", "none", "default")
	m = editText(t, m, 1, "", "go on\n") // prompt
	if !strings.Contains(m.View(), "the prompt needs {change}") {
		t.Errorf("a prompt without {change} must be refused with a notice:\n%s", m.View())
	}
	wantRow(t, m, "Prompt", "the Source's prompt", "default")
	m = editText(t, keys(m, "k"), 1, "", "/x {change}\n")
	wantRow(t, m, "Prompt", "/x {change}", "global")
	wantRow(t, m, "Instructions", "ignored because prompt is set")
}

func TestFormInstructionsIgnored(t *testing.T) {
	m := withForm(t, &fakeConfig{global: config.Raw{Instructions: ptr("with TDD")}, project: config.Raw{Prompt: ptr("/x {change}")}})
	if r := row(t, m, "Instructions"); strings.Contains(r, "ignored") {
		t.Errorf("on the Global level the Project's prompt does not apply: %q", r)
	}
	wantRow(t, keys(m, "tab"), "Instructions", "with TDD", "ignored because prompt is set")
}

func TestFormEscWithoutChange(t *testing.T) {
	f := &fakeConfig{}
	m := keys(withForm(t, f), "j", "tab", "esc")
	if m.form != nil || len(f.saves) != 0 || f.reloads != 0 {
		t.Errorf("no change: closed %v, saves %v, reloads %d", m.form == nil, f.saves, f.reloads)
	}
}

func TestFormDiscard(t *testing.T) {
	f := &fakeConfig{}
	m := keys(withForm(t, f), "j", "j", "j", " ", "u") // commit
	wantRow(t, m, "Commit plan", "off", "default")
	if m = keys(m, "esc"); m.form != nil || len(f.saves) != 0 || f.reloads != 0 {
		t.Errorf("u discards: saves %v, reloads %d", f.saves, f.reloads)
	}
}

func TestFormSaveFails(t *testing.T) {
	f := &fakeConfig{saveErr: errors.New("disk full")}
	m := keys(withForm(t, f), "j", " ", "esc")
	if m.form == nil || !strings.Contains(m.View(), "disk full") || f.reloads != 0 {
		t.Errorf("a failed save keeps the form open with the error:\n%s", m.View())
	}
}

func TestFormRawFile(t *testing.T) {
	f := &fakeConfig{project: config.Raw{Base: ptr("develop")}}
	m := keys(withForm(t, f), "j", " ", "tab", "j", "right") // worktree off on Global, base main on Project
	args := fakeEditor(t, func() {
		f.project, f.warn = config.Raw{}, "/cfg/projects/x.json: invalid character"
		f.global = config.Raw{Agent: ptr("codex")} // E reads only its level
	})
	m, cmd := pressKey(m, "E")
	if cmd == nil {
		t.Fatal("E must open the editor")
	}
	m = send(m, cmd())
	if got := *args; len(got) != 2 || got[1] != "/cfg/projects/x.json" {
		t.Errorf("E must open the Project file, got %q", got)
	}
	wantRow(t, m, "Base", "current branch", "default")
	wantRow(t, m, "Worktree", "off", "global")
	wantRow(t, m, "Agent", "automatic", "default")
	if !strings.Contains(m.View(), "/cfg/projects/x.json: invalid character") {
		t.Errorf("the broken file's warning must show:\n%s", m.View())
	}
	m = keys(m, "esc")
	if len(f.saves) != 1 || f.saves[0][1] != nil || f.saves[0][0] == nil || f.reloads != 1 {
		t.Errorf("esc saves the Global level alone and reloads: %v, reloads %d", f.saves, f.reloads)
	}
	if !strings.Contains(m.View(), "/cfg/projects/x.json: invalid character") {
		t.Errorf("the Board's footer must show the warning:\n%s", m.View())
	}
}

func TestFormBrokenFileOpens(t *testing.T) {
	m := withForm(t, &fakeConfig{warn: "/cfg/config.json: unexpected EOF"})
	if !strings.Contains(m.View(), "/cfg/config.json: unexpected EOF") {
		t.Errorf("the form must open with the warning:\n%s", m.View())
	}
}

func TestFormReloadsBoard(t *testing.T) {
	f := &fakeConfig{}
	m := keys(board(t, 120, 30, fixture).WithConfig(f.config()), "/", "m", "enter", "2", " ", "j", " ")
	sel := m.cols[m.nav.col][m.nav.sel[m.nav.col]].Name
	m = keys(m, "c", "j", "j", "j", " ", "esc")
	if v := m.View(); strings.Contains(v, "Archived") || m.wave.Size != 1 || len(m.marks) != 0 {
		t.Errorf("the reload must hide Archived, set the wave size and clear the marks over it:\n%s", v)
	}
	if m.filter != "m" || m.cols[m.nav.col][m.nav.sel[m.nav.col]].Name != sel {
		t.Errorf("filter %q and selection must stay", m.filter)
	}
}

func TestFormWithoutDir(t *testing.T) {
	m := board(t, 120, 30, fixture).WithConfig(Config{Levels: func() (config.Raw, config.Raw, string, error) {
		return config.Raw{}, config.Raw{}, "", errors.New("no config directory")
	}})
	m, cmd := pressKey(m, "c")
	if cmd != nil || m.form != nil || !strings.Contains(m.View(), "no config directory") {
		t.Errorf("want a notice and no form:\n%s", m.View())
	}
}

func TestFormIgnoresMouse(t *testing.T) {
	m := withForm(t, &fakeConfig{})
	before := m.View()
	if m = send(m, tea.MouseMsg{X: 1, Y: 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}); m.form == nil || m.View() != before {
		t.Errorf("a click must not change the form:\n%s", m.View())
	}
}

func TestHelpListsSettings(t *testing.T) {
	if v := keys(board(t, 120, 30, fixture), "?").View(); !strings.Contains(v, "settings") {
		t.Errorf("the help must list c as settings:\n%s", v)
	}
}

func TestFormChoiceOverInherited(t *testing.T) {
	m := keys(withForm(t, &fakeConfig{global: config.Raw{Agent: ptr("claude")}}), "tab")
	wantRow(t, m, "Agent", "claude", "global")
	m = keys(m, "left")
	wantRow(t, m, "Agent", "pi", "project")
	m = keys(m, "left") // automatic would show the inherited claude again: skipped
	wantRow(t, m, "Agent", config.Kinds[len(config.Kinds)-1], "project")
	m = keys(m, "right")
	wantRow(t, m, "Agent", "pi", "project")
}

func TestFormSaveFailsHalfway(t *testing.T) {
	f := &fakeConfig{}
	c := f.config()
	c.Save = func(g, p *config.Raw) error {
		f.saves = append(f.saves, [2]*config.Raw{g, p})
		if p != nil {
			return errors.New("disk full")
		}
		return nil
	}
	m := keys(board(t, 120, 30, fixture).WithConfig(c), "c", "j", " ", "tab", " ", "esc") // worktree on both levels
	if m.form == nil || !strings.Contains(m.View(), "disk full") {
		t.Fatalf("the failed Project save keeps the form open:\n%s", m.View())
	}
	m = keys(m, "u", "esc")
	if m.form != nil || f.reloads != 1 || len(f.saves) != 2 {
		t.Errorf("the saved Global level stays saved, and the Board reloads: saves %v, reloads %d", f.saves, f.reloads)
	}
}
