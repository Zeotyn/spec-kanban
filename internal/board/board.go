// Package board is the Board UI: a Project's Changes in Phase columns with vim-style navigation.
package board

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/zeotyn/spec-kanban/internal/config"
	"github.com/zeotyn/spec-kanban/internal/detail"
	"github.com/zeotyn/spec-kanban/internal/editor"
	"github.com/zeotyn/spec-kanban/internal/herdr"
	"github.com/zeotyn/spec-kanban/internal/theme"
	"github.com/zeotyn/spec-kanban/internal/work"
)

const (
	minColWidth     = 20 // below this per column the Board shows one column at a time
	chromeLines     = 6  // header, blank, column title, rule, footer, blank above footer
	borderMinHeight = 13 // chromeLines, two scroll markers and one bordered Card
)

// editedMsg reports that the editor started from the Board has exited.
type editedMsg struct{ err error }

type loadedMsg struct {
	changes []work.Item
	waves   map[string]int // Change name → number of the active wave it is a member of
	err     error
}

// agentsMsg carries the names of the running herdr agents, the Changes that wait for the user and
// the stages that hold.
type agentsMsg struct {
	running, waiting map[string]bool
	stages           map[string]work.Stage
	err              error
}

// startedMsg reports that Start has returned.
type startedMsg struct{ err error }

// Notice is an error the Board shows as a footer notice instead of in the failure box, like a busy agent.
type Notice interface{ Notice() bool }

// Wave is what the Board needs for waves.
type Wave struct {
	Size    int                          // the most Cards that may be marked; 0 is no limit
	Blocked string                       // "" or the notice when no wave can start
	Of      func() map[string]int        // Change name → number of the active wave it is a member of; read with each load; may be nil
	Start   func(changes []string) error // starts a wave of the Changes, like start; may be nil
	Base    func() string                // the branch a wave starts from, "" when unknown; may be nil
}

// Config is what the Board needs for S and the settings form c opens; any func may be nil (S's line
// starts empty, c does nothing, base offers no branches, E does nothing).
type Config struct {
	Text     func(change string) string                                     // the configured text S's line starts with
	Levels   func() (global, project config.Raw, warning string, err error) // both levels as on disk, "" or a broken file's warning
	Save     func(global, project *config.Raw) error                        // writes the levels that are not nil
	Branches func() []string                                                // the Project's local branches
	Path     func(project bool) (string, error)                             // a level's file for E, created when missing
	Reload   func() (hide [columns]bool, wave Wave, warning string)         // the config read again, "" or its warning
}

// key is a key and what it does, for the help.
type key struct{ key, desc string }

// segment is a footer entry: key and faint description in the full footer, short in the short one;
// a click on it presses action, when set.
type segment struct{ key, desc, short, action string }

var footerKeys = []segment{{"h/l", "column", "h/l", ""}, {"j/k", "card", "j/k", ""}, {"⏎", "details", "⏎", "enter"},
	{"e", "edit tasks", "e", "e"}, {"s", "start", "s", "s"}, {"/", "filter", "/", "/"}, {"gg/G", "first/last", "gg/G", ""},
	{"ctrl+d/u", "half page", "^d/^u", ""}, {"1-5", "column", "1-5", ""}, {"r", "reload", "r", "r"}, {"?", "help", "?", "?"},
	{"q", "close", "q", "q"}}

// shortApart is the first footer segment that the short footer sets apart with " · " instead of a space.
const shortApart = 9

// helpGroups lists every key by view; README's keys table says the same.
var helpGroups = []struct {
	title string
	keys  []key
}{
	{"Board", []key{{"h/l j/k", "column, card"}, {"gg/G", "first/last card"}, {"ctrl+d/u", "half page down/up"}, {"1-5", "column by number"},
		{"enter", "details"}, {"e/c", "edit tasks, settings"},
		{"s/S/v/a", "start, adjusted start, verify, archive"}, {"space", "mark for a wave"},
		{"/ n/N", "filter by name, next/previous match"}, {"esc", "clear the filter, else marks, else close"}, {"r/o", "reload, sort by name, date, default"}, {"?/q", "this help, close"},
		{"✓●○ ■", "stage done, current, to come; stopped"}}},
	{"Filter prompt", []key{{"enter/esc", "keep/clear the filter"}, {"backspace", "delete, close when empty"}}},
	{"Details", []key{{"1-4, tab", "switch document"}, {"shift+tab", "previous document"}, {"j/k gg/G", "scroll, top/end"},
		{"ctrl+d/u", "half page down/up"}, {"e", "edit the document"}, {"q/esc", "back to the Board"}}},
}

// action is a Card action after Start: its key, the Source's step, its Card menu entry and the
// footer's verb while it is handed over.
type action struct {
	key   string
	step  work.Action
	entry string
	verb  string
}

// actions are the Card actions after Start, in Card menu order.
var actions = []action{{"v", work.Verify, "✓ Verify  v", "verifying"}, {"a", work.Archive, "⇥ Archive  a", "archiving"}}

func actionOf(k string) action {
	return actions[slices.IndexFunc(actions, func(a action) bool { return a.key == k })]
}

// Model shows the Board of one Project; an empty project means none was found.
type Model struct {
	project       string
	docs          func(work.Item) work.Docs
	load          func() ([]work.Item, error)
	agents        func() (running, waiting map[string]bool, stages map[string]work.Stage, err error) // names of the running herdr agents, Changes that wait, stages that hold
	start         func(change string, text *string) error                                            // text is S's line, nil for s
	config        Config
	resumable     func(change string) (kind string, ok bool) // the recorded agent kind ("" if none) and whether it can be reopened
	resume        func(change string) error
	act           func(change string, a work.Action) error // hand the Source's command for a to an agent
	lacks         func(a work.Action) string               // why the Source cannot do a, "" when it names its command
	now           func() time.Time
	loading       bool
	loaded        bool // a load has succeeded at least once
	err           error
	all           [columns][]work.Item // every Change by Phase
	cols          [columns][]work.Item // the Changes of all that match filter
	filter        string
	sort          work.Sort             // order of the open columns, Default each time the Board opens
	prompting     bool                  // keys go to the filter prompt
	startFor      string                // the Change S's line starts, "" when the line is closed
	startText     string                // S's line
	running       map[string]bool       // names of running herdr agents, kept across loads
	waiting       map[string]bool       // Changes that wait for the user, kept across loads
	stages        map[string]work.Stage // stages that hold, kept across loads
	starting      string                // the Change being started; keys other than ctrl+c are ignored meanwhile
	verb          string                // what is done to starting, "" for a Start
	wave          Wave
	waves         map[string]int  // Change name → number of its active wave, from the last load
	marks         map[string]bool // names of the Ready Changes marked for a wave
	asking        bool            // the wave box asks whether to start a wave of the marks
	waving        bool            // starting is a wave of the marks
	failed        string          // the error the failure box shows, "" when it is closed; the next key or click closes it
	failedStep    string          // the step that runs or last ran: start, resume, verify, archive or wave
	nav           nav
	detail        *detail.Model // the open detail view, nil on the Board
	form          *form         // the open settings form, nil on the Board
	detailOf      work.Item     // the Change the detail shows, matched by name and archive state
	stale         bool          // something changed while a load ran; load again when it ends
	notice        string        // one-line message in place of the footer, cleared by the next key
	hide          [columns]bool // Phases whose columns are not shown
	help          bool          // the key help is shown; the next key closes it
	menu          *menu         // the open Card menu; the next key or click closes it
	version       string        // shown in the help
	width, height int
}

// New builds the Board; docs reads an Item's documents. A non-nil snapshot (the cached last load) is shown while Init loads afresh.
// agents, start, resumable, resume, act and lacks may be nil (no badges, s does nothing, no record to
// resume, v and a do nothing, the Source names every command).
// hide marks Phases not shown as columns; notice replaces the footer until the first key; version is shown in the help;
// wave marks Cards for a wave and starts it.
func New(project string, docs func(work.Item) work.Docs, load func() ([]work.Item, error), now func() time.Time, snapshot []work.Item,
	agents func() (running, waiting map[string]bool, stages map[string]work.Stage, err error), start func(change string, text *string) error,
	resumable func(change string) (string, bool), resume func(change string) error, act func(change string, a work.Action) error,
	lacks func(a work.Action) string, hide [columns]bool, notice, version string, wave Wave) Model {
	m := Model{project: project, docs: docs, load: load, agents: agents, start: start, resumable: resumable, resume: resume, act: act, lacks: lacks,
		now: now, hide: hide, notice: notice, wave: wave,
		version: version, loading: project != "", width: 120, height: 30}
	if snapshot != nil {
		m.all, m.loaded = work.Group(snapshot, work.Default), true
		m.refilter()
	}
	return m
}

// WithConfig gives the Board what it needs for S and c.
func (m Model) WithConfig(c Config) Model {
	m.config = c
	return m
}

func (m Model) Init() tea.Cmd {
	if m.project == "" {
		return nil
	}
	return tea.Batch(m.reload, m.lookup())
}

// lookup asks for the Running agents, or returns nil without a lookup.
func (m Model) lookup() tea.Cmd {
	if m.agents == nil {
		return nil
	}
	return func() tea.Msg {
		running, waiting, stages, err := m.agents()
		return agentsMsg{running, waiting, stages, err}
	}
}

func (m Model) reload() tea.Msg {
	changes, err := m.load()
	var waves map[string]int
	if m.wave.Of != nil {
		waves = m.wave.Of()
	}
	return loadedMsg{changes, waves, err}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.form != nil {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			return m.formKey(msg)
		case textEditedMsg:
			return m.textEdited(msg), nil
		case rawEditedMsg:
			return m.rawEdited(msg), nil
		case tea.MouseMsg:
			return m, nil
		}
	}
	if msg, ok := msg.(tea.MouseMsg); ok {
		return m.mouse(msg)
	}
	if k, ok := msg.(tea.KeyMsg); ok && m.menu != nil {
		open := *m.menu
		m.menu, m.notice = nil, ""
		switch {
		case slices.Contains(open.keys, k.String()):
			return m.choose(open.card, k.String())
		case k.String() == "ctrl+c":
			return m, tea.Quit
		}
		return m, nil
	}
	if k, ok := msg.(tea.KeyMsg); ok && m.failed != "" {
		m.failed = ""
		if k.String() == "ctrl+c" {
			return m, tea.Quit
		}
		return m, nil
	}
	if k, ok := msg.(tea.KeyMsg); ok && m.starting == "" && !m.prompting && m.startFor == "" {
		switch {
		case m.help && k.String() == "ctrl+c":
			return m, tea.Quit
		case m.help:
			m.help = false
			return m, nil
		case k.String() == "?":
			m.help, m.notice, m.nav.pendingG = true, "", false
			if m.detail != nil { // ? is no detail key: it only clears the detail's pending g and notice
				d, _ := m.detail.Update(k)
				m.detail = &d
			}
			return m, nil
		}
	}
	if m.detail != nil {
		switch msg.(type) {
		case detail.CloseMsg:
			m.detail = nil
			return m, nil
		case detail.EditedMsg:
			d, cmd := m.detail.Update(msg)
			m.detail = &d
			m, reload := m.refresh() // the edit may have changed the Card too
			return m, tea.Batch(cmd, reload)
		case tea.KeyMsg:
			d, cmd := m.detail.Update(msg)
			m.detail = &d
			return m, cmd
		case tea.WindowSizeMsg:
			d, _ := m.detail.Update(msg)
			m.detail = &d // and fall through so the Board resizes too
		}
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		for c := range columns {
			m.nav.fit(c, len(m.cols[c]), m.visible())
		}
	case loadedMsg:
		m.loading, m.err = false, msg.err
		first := !m.loaded
		if msg.err == nil {
			m.all, m.loaded, m.waves = work.Group(msg.changes, m.sort), true, msg.waves
			for name := range m.marks { // a Card that left Ready loses its mark
				if !slices.ContainsFunc(m.all[work.Ready], func(c work.Item) bool { return c.Name == name }) {
					delete(m.marks, name)
				}
			}
			m.refilter()
			m.follow()
		}
		var again tea.Cmd
		if first && m.loaded { // without a snapshot the lookup had no Items for Handoff markers
			again = m.lookup()
		}
		if m.stale {
			m.stale = false
			next, cmd := m.refresh()
			return next, tea.Batch(cmd, again)
		}
		if again != nil {
			return m, again
		}
	case agentsMsg:
		if msg.err == nil { // outside herdr there are simply no badges
			m.running = msg.running
		}
		m.waiting = msg.waiting // without herdr only Handoff markers
		m.stages = msg.stages   // without herdr all current
		names := names(m.cols)
		m.nav.keep(names, names, m.visible()) // a stage line makes Cards taller
	case startedMsg:
		if msg.err == nil {
			return m, tea.Quit
		}
		if n := Notice(nil); errors.As(msg.err, &n) && n.Notice() {
			m.notice = msg.err.Error()
		} else {
			m.failed = msg.err.Error()
		}
		m.starting, m.verb, m.waving = "", "", false
		return m, m.lookup() // a half-done Start may have left an agent behind
	case detail.EditedMsg: // the detail closed before the editor reported back
		return m.refresh()
	case editedMsg:
		if msg.err != nil {
			m.notice = "editor failed: " + msg.err.Error()
		}
		return m.refresh()
	case tea.KeyMsg:
		if m.starting != "" { // quitting now would leave a half-started agent behind
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
			return m, nil
		}
		m.notice = ""
		if m.prompting {
			return m.prompt(msg)
		}
		if m.startFor != "" {
			return m.startLine(msg)
		}
		if m.asking {
			return m.ask(msg)
		}
		switch k := msg.String(); {
		case k == "esc" && m.filter != "":
			m.nav.pendingG, m.filter = false, ""
			m.refilter()
		case k == "esc" && len(m.marks) > 0:
			m.nav.pendingG, m.marks = false, nil
		case k == " ":
			m.nav.pendingG = false
			if col := m.cols[m.nav.col]; len(col) > 0 {
				m.mark(col[m.nav.sel[m.nav.col]].Name)
			}
		case k == "q" || k == "esc" || k == "ctrl+c":
			return m, tea.Quit
		case k == "/":
			m.nav.pendingG, m.prompting = false, true
		case k == "o":
			m.nav.pendingG, m.sort = false, m.sort.Next()
			m.all = work.Group(slices.Concat(m.all[:]...), m.sort)
			m.refilter()
		case k == "n" && m.filter != "":
			m.nav.match(1, m.counts(), m.visible())
		case k == "N" && m.filter != "":
			m.nav.match(-1, m.counts(), m.visible())
		case k == "enter":
			m.nav.pendingG = false
			if col := m.cols[m.nav.col]; len(col) > 0 {
				c := col[m.nav.sel[m.nav.col]]
				d := detail.New(func() work.Docs { return m.docs(c) }, c, detailHeader(c, work.Phase(m.nav.col)), m.width, m.height)
				m.detail, m.detailOf = &d, c
			}
		case k == "e":
			m.nav.pendingG = false
			if col := m.cols[m.nav.col]; len(col) > 0 {
				return m.edit(col[m.nav.sel[m.nav.col]])
			}
		case k == "s" && len(m.marks) >= 2:
			m.nav.pendingG = false
			m.notice = m.wave.Blocked
			m.asking = m.notice == ""
		case k == "s":
			m.nav.pendingG = false
			if col := m.cols[m.nav.col]; len(col) > 0 {
				return m.startCard(col[m.nav.sel[m.nav.col]], work.Phase(m.nav.col))
			}
		case k == "S":
			m.nav.pendingG = false
			if col := m.cols[m.nav.col]; len(col) > 0 {
				return m.startWith(col[m.nav.sel[m.nav.col]], work.Phase(m.nav.col))
			}
		case k == "c":
			m.nav.pendingG = false
			return m.openForm()
		case k == "v" || k == "a":
			m.nav.pendingG = false
			if col := m.cols[m.nav.col]; len(col) > 0 {
				return m.actCard(col[m.nav.sel[m.nav.col]], work.Phase(m.nav.col), actionOf(k))
			}
		case k == "r" && m.project != "":
			m.nav.pendingG = false
			m, cmd := m.refresh()
			return m, tea.Batch(cmd, m.lookup())
		default:
			m.nav.key(k, m.counts(), m.visible())
		}
	}
	return m, nil
}

// mark marks the selected Card's Change name for a wave, or unmarks it, or explains why not.
func (m *Model) mark(name string) {
	switch {
	case m.marks[name]:
		delete(m.marks, name)
	case m.nav.col != int(work.Ready):
		m.notice = "only Ready cards join a wave"
	case m.wave.Size > 0 && len(m.marks) >= m.wave.Size:
		m.notice = fmt.Sprintf("a wave holds at most %d changes", m.wave.Size)
	default:
		if m.marks == nil {
			m.marks = map[string]bool{}
		}
		m.marks[name] = true
	}
}

// ask answers the question whether to start a wave of the marks: y starts it in a command, any other key
// keeps the marks; ctrl+c closes the Board.
func (m Model) ask(msg tea.KeyMsg) (Model, tea.Cmd) {
	m.asking = false
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "y":
		if m.wave.Start == nil {
			return m, nil
		}
		changes := m.marked()
		m.starting, m.waving, m.failedStep = "wave", true, "wave"
		return m, func() tea.Msg { return startedMsg{m.wave.Start(changes)} }
	}
	return m, nil
}

// marked is the names of the marked Changes in Board order.
func (m Model) marked() []string {
	var changes []string
	for _, c := range m.all[work.Ready] {
		if m.marks[c.Name] {
			changes = append(changes, c.Name)
		}
	}
	return changes
}

// prompt applies a key to the filter prompt: text is typed, Backspace deletes or closes the empty
// prompt, Enter closes it keeping the filter, Esc closes it clearing the filter.
func (m Model) prompt(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyEnter:
		m.prompting = false
	case tea.KeyEsc:
		m.prompting, m.filter = false, ""
	case tea.KeyBackspace:
		if m.filter == "" {
			m.prompting = false
		}
	}
	m.filter = typed(m.filter, msg)
	m.refilter()
	return m, nil
}

// startLine applies a key to S's line: text is typed as in the filter prompt, Backspace closes the
// empty line, Enter starts its Change with the line, Esc closes it.
func (m Model) startLine(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyEsc:
		m.startFor = ""
	case tea.KeyBackspace:
		if m.startText == "" {
			m.startFor = ""
		}
	case tea.KeyEnter:
		change, text := m.startFor, m.startText
		m.startFor = ""
		if m.start == nil {
			return m, nil
		}
		m.starting, m.failedStep = change, "start"
		return m, func() tea.Msg { return startedMsg{m.start(change, &text)} }
	}
	m.startText = typed(m.startText, msg)
	return m, nil
}

// typed is s after a typing key: Backspace deletes the last character, text is added; other keys leave s.
func typed(s string, msg tea.KeyMsg) string {
	switch msg.Type {
	case tea.KeyBackspace:
		if r := []rune(s); len(r) > 0 {
			return string(r[:len(r)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		for _, r := range msg.Runes { // a paste may carry newlines and control characters
			if unicode.IsPrint(r) {
				s += string(r)
			}
		}
	}
	return s
}

// refilter shows the Changes matching the filter in the shown columns, keeping each column's selection by name.
func (m *Model) refilter() {
	old := m.cols
	m.cols = [columns][]work.Item{}
	for p, col := range m.all {
		for _, c := range col {
			if !m.hide[p] && matches(c.Name, m.filter) {
				m.cols[p] = append(m.cols[p], c)
			}
		}
	}
	m.nav.keep(names(old), names(m.cols), m.visible())
}

// refresh starts a load unless one is running, so an older result cannot overwrite a newer one.
func (m Model) refresh() (Model, tea.Cmd) {
	if m.loading {
		m.stale = true
		return m, nil
	}
	if m.project == "" {
		return m, nil
	}
	m.loading = true
	return m, m.reload
}

// follow moves the open details and the Card menu to the freshly loaded Change, matched by name and archive state.
func (m *Model) follow() {
	fresh := func(old work.Item) work.Item {
		for _, col := range m.all {
			for _, c := range col {
				if c.Name == old.Name && (c.Phase == work.Archived) == (old.Phase == work.Archived) {
					return c
				}
			}
		}
		return old
	}
	if m.detail != nil {
		m.detailOf = fresh(m.detailOf)
		d := m.detail.WithHeader(detailHeader(m.detailOf, m.detailOf.Phase))
		m.detail = &d
	}
	if m.menu != nil {
		next := *m.menu
		next.card = fresh(next.card)
		m.menu = &next
	}
}

// edit opens c's tasks file in the editor, or explains why not.
func (m Model) edit(c work.Item) (Model, tea.Cmd) {
	if c.Phase == work.Archived {
		m.notice = "archived changes are read-only"
		return m, nil
	}
	docs := m.docs(c)
	tasks := docs.Tabs[docs.Tasks].Files[0]
	if _, err := os.Stat(tasks); err != nil {
		m.notice = "no tasks to edit"
		return m, nil
	}
	return m, editor.Open(func(err error) tea.Msg { return editedMsg{err} }, tasks)
}

// startCard Starts c in a command, or explains why its Phase p cannot be started.
func (m Model) startCard(c work.Item, p work.Phase) (Model, tea.Cmd) {
	switch p {
	case work.Draft:
		m.notice = c.Name + " is a draft: plan it first"
	case work.Review:
		kind, ok := "", false
		if m.resumable != nil && m.resume != nil {
			kind, ok = m.resumable(c.Name)
		}
		switch {
		case ok || (m.running[herdr.AgentName(c.Name)] && m.resume != nil):
			m.starting, m.failedStep = c.Name, "resume"
			return m, func() tea.Msg { return startedMsg{m.resume(c.Name)} }
		case kind != "":
			m.notice = "resume not supported for " + kind
		default:
			m.notice = "all tasks of " + c.Name + " are done"
		}
	case work.Archived:
		m.notice = "archived changes cannot be started"
	default:
		if m.start == nil {
			return m, nil
		}
		m.starting, m.failedStep = c.Name, "start"
		return m, func() tea.Msg { return startedMsg{m.start(c.Name, nil)} }
	}
	return m, nil
}

// adjustable reports whether S opens its line on c in Phase p: a Ready or In Progress Card without a running agent.
func (m Model) adjustable(c work.Item, p work.Phase) bool {
	return (p == work.Ready || p == work.InProgress) && !m.running[herdr.AgentName(c.Name)]
}

// startWith opens S's line for c in Phase p, focuses its running agent as s does, or explains why not.
func (m Model) startWith(c work.Item, p work.Phase) (Model, tea.Cmd) {
	switch {
	case len(m.marks) >= 2:
		m.notice = "S starts one change: clear the marks first"
	case m.running[herdr.AgentName(c.Name)]:
		return m.startCard(c, p)
	case !m.adjustable(c, p):
		m.notice = "S starts a Ready or In Progress change"
	default:
		m.startFor, m.startText = c.Name, ""
		if m.config.Text != nil {
			m.startText = m.config.Text(c.Name)
		}
	}
	return m, nil
}

// reloadConfig reads the config again: hidden Phases, the wave and the warning in the footer; marks
// over a lowered wave size go.
func (m *Model) reloadConfig() {
	if m.config.Reload == nil {
		return
	}
	var warning string
	m.hide, m.wave, warning = m.config.Reload()
	if m.wave.Size > 0 && len(m.marks) > m.wave.Size {
		m.marks = nil
	}
	m.notice = warning
	m.refilter()
}

// lacking is why the Source cannot do a, "" when it names its command.
func (m Model) lacking(a work.Action) string {
	if m.lacks == nil {
		return ""
	}
	return m.lacks(a)
}

// actCard hands the Source's command for a on c to an agent in a command, or explains why not.
func (m Model) actCard(c work.Item, p work.Phase, a action) (Model, tea.Cmd) {
	switch lacks := m.lacking(a.step); {
	case m.act == nil:
	case lacks != "":
		m.notice = lacks
	case p != work.Review:
		m.notice = c.Name + " is not in Review"
	default:
		m.starting, m.verb, m.failedStep = c.Name, a.verb, string(a.step)
		return m, func() tea.Msg { return startedMsg{m.act(c.Name, a.step)} }
	}
	return m, nil
}

// detailHeader sums up a Change for the detail view: name, milestone, Progress and Phase or archive date.
func detailHeader(c work.Item, p work.Phase) string {
	parts := []string{c.Name}
	if b := milestone(c.Name); b != "" {
		parts = append(parts, b)
	}
	switch {
	case c.Phase == work.Archived:
		parts = append(parts, strings.TrimSpace("archived "+c.ArchivedOn))
	case c.Total > 0:
		parts = append(parts, fmt.Sprintf("%d/%d", c.Done, c.Total), p.String())
	default:
		parts = append(parts, "no tasks", p.String())
	}
	return strings.Join(parts, "  ")
}

func names(cols [columns][]work.Item) [columns][]string {
	var n [columns][]string
	for i, col := range cols {
		for _, c := range col {
			n[i] = append(n[i], c.Name)
		}
	}
	return n
}

func (m Model) counts() [columns]int {
	var n [columns]int
	for i, col := range m.cols {
		n[i] = len(col)
	}
	return n
}

// bordered reports whether the Board is high enough to draw Cards as boxes.
func (m Model) bordered() bool { return m.height >= borderMinHeight }

// cardLines is a Card's height: a box around three lines, or three lines and a blank one; one more
// with a stage line.
func (m Model) cardLines(c work.Item) int {
	n := 4
	if m.bordered() {
		n = 5
	}
	if m.staged(c) {
		n++
	}
	return n
}

// staged reports whether c shows a stage line: it is open and has a stage.
func (m Model) staged(c work.Item) bool {
	_, ok := m.stages[c.Name]
	return ok && c.Phase != work.Archived
}

// visible is how many Cards fit in a column, leaving one line each for the scroll markers; while any
// Card shows a stage line, as many as fit with one each.
func (m Model) visible() int {
	tallest := m.cardLines(work.Item{})
	for _, col := range m.cols {
		if slices.ContainsFunc(col, m.staged) {
			tallest++
			break
		}
	}
	return max(1, (m.height-chromeLines-2)/tallest)
}

func (m Model) View() string {
	v := m.view()
	if m.menu != nil {
		box, x, y := m.menu.box(m.width, m.height)
		v = overlay(v, box, x, y)
	}
	return v
}

func (m Model) view() string {
	if m.help {
		return m.helpView()
	}
	if m.form != nil {
		return m.formView()
	}
	if m.detail != nil {
		return m.detail.View()
	}
	if m.project == "" {
		return "No project here.\n\n" +
			"Open the board from a pane inside a project (a directory containing openspec/changes, or .specify and specs).\n\n" +
			"q close\n"
	}
	footer, _ := m.footer()
	if m.prompting {
		footer = lipgloss.NewStyle().MaxWidth(m.width).Render("/" + m.filter + "█")
	}
	if m.startFor != "" {
		footer = lipgloss.NewStyle().MaxWidth(m.width).Render("start> " + m.startText + "█")
	}
	if m.notice != "" {
		footer = lipgloss.NewStyle().MaxWidth(m.width).Render(m.notice)
	}
	if m.starting != "" {
		footer = lipgloss.NewStyle().MaxWidth(m.width).Render(cmp.Or(m.verb, "starting") + " " + m.starting + "…") // "starting wave…" too
	}
	body := m.body()
	switch {
	case m.failed != "":
		body = m.placed(m.box(m.failedStep+" failed", m.failed, "any key closes"))
	case m.asking || m.waving:
		lines := m.marked()
		if m.wave.Base != nil && m.wave.Base() != "" {
			lines = append(lines, "from "+m.wave.Base())
		}
		last := "y start · any other key cancels"
		if m.waving {
			last = "starting wave…"
		}
		body = m.placed(m.box(fmt.Sprintf("start wave of %d?", len(m.marks)), strings.Join(lines, "\n"), last))
	}
	return m.header() + "\n\n" + body + "\n\n" + footer // no trailing newline: the view fills the height exactly
}

// box frames title, body wrapped to the box and last as the wave box and the failure box: the help's frame,
// at most 60 cells wide or the view's width minus 4.
func (m Model) box(title, body, last string) string {
	inner := max(1, min(60, m.width-4)-4) // less the frame and a space on each side
	// fit the body's area less the frame, the title, the last line and the blank lines; failures.log has it all
	body = lipgloss.NewStyle().Width(min(inner, lipgloss.Width(body))).MaxHeight(max(1, m.height-10)).Render(body)
	text := theme.AccentBold.Render(title) + "\n\n" + body + "\n\n" + last
	text = lipgloss.NewStyle().Width(min(inner, lipgloss.Width(text))).Render(text)
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.Dim).Padding(0, 1).Render(text)
}

// placed centers box in the body's area.
func (m Model) placed(box string) string {
	return lipgloss.Place(m.width, max(1, m.height-4), lipgloss.Center, lipgloss.Center, box)
}

// body is what the Board shows between the header and the footer.
func (m Model) body() string {
	switch {
	case m.err != nil:
		// openspec errors can be long or multi-line; keep them inside the view
		return lipgloss.NewStyle().Width(m.width).MaxHeight(max(1, m.height-6)).Render(m.err.Error()) + "\n\nr retry · q close"
	case !m.loaded:
		return "Loading changes…"
	}
	return lipgloss.NewStyle().MaxHeight(max(1, m.height-4)).Render(m.columns()) // too low for one Card: cut it
}

// helpView renders the key help, framed when the frame fits, else cut to the view.
func (m Model) helpView() string {
	lines := []string{"spec-kanban " + m.version + " · any key closes"}
	for _, g := range helpGroups {
		lines = append(lines, "", theme.AccentBold.Render(g.title))
		for _, k := range g.keys {
			lines = append(lines, fmt.Sprintf("  %-13s", k.key)+theme.Faint.Render(k.desc))
		}
	}
	text := strings.Join(lines, "\n")
	if lipgloss.Height(text)+2 <= m.height && lipgloss.Width(text)+2 <= m.width {
		return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.Dim).Render(text)
	}
	return lipgloss.NewStyle().MaxWidth(m.width).MaxHeight(m.height).Render(text)
}

func (m Model) header() string {
	title := "spec-kanban · " + filepath.Base(m.project)
	if m.filter != "" {
		title += " · /" + m.filter
	}
	if m.loading && m.loaded { // before the first load the body says so
		title += " · refreshing…"
	}
	var done, total int
	for _, col := range m.all[:work.Archived] {
		for _, c := range col {
			done, total = done+c.Done, total+max(c.Total, 0)
		}
	}
	if total == 0 || m.err != nil {
		return title
	}
	progress := fmt.Sprintf("%d/%d %d%%", done, total, (done*200+total)/(2*total)) // rounded
	// a long filter must not push Progress off
	title = lipgloss.NewStyle().MaxWidth(max(0, m.width-lipgloss.Width(progress)-1)).Render(title)
	gap := max(1, m.width-lipgloss.Width(title)-lipgloss.Width(progress))
	return title + strings.Repeat(" ", gap) + progress
}

func (m Model) columns() string {
	l := m.layout()
	if l.single {
		return m.column(l.col, l.w, l.title)
	}
	parts := make([]string, 0, 2*columns-1)
	for i := range columns {
		if l.x[i] < 0 {
			continue
		}
		if len(parts) > 0 {
			parts = append(parts, " ")
		}
		parts = append(parts, m.column(i, l.w, fmt.Sprintf("%s %d", work.Phase(i), len(m.cols[i]))))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

// column renders column i at width w under title.
func (m Model) column(i, w int, title string) string {
	colour := lipgloss.NewStyle().Foreground(phaseColor(work.Phase(i)))
	lines := []string{colour.Render(title), colour.Render(strings.Repeat("─", w))}
	cards, off, vis := m.cols[i], m.nav.off[i], m.visible()
	if len(cards) == 0 {
		lines = append(lines, "nothing here")
	}
	if off > 0 {
		lines = append(lines, fmt.Sprintf("↑ %d more", off))
	}
	end := min(len(cards), off+vis)
	for j := off; j < end; j++ {
		lines = append(lines, m.card(cards[j], work.Phase(i), w, i == m.nav.col && j == m.nav.sel[i])...)
	}
	if end < len(cards) {
		lines = append(lines, fmt.Sprintf("↓ %d more", len(cards)-end))
	}
	return lipgloss.NewStyle().Width(w).Render(strings.Join(lines, "\n"))
}

// card renders a box around three lines, the selected one thick in the accent colour; below
// borderMinHeight three lines and a blank one, the selected Card marked with ▌. A Card marked for a
// wave has a ✓ before its name, else an open Card whose Change waits for the user a red ⚑, else one
// with a Running agent a green ●. A member of an active wave has a dim ≋<N> before its milestone badge.
func (m Model) card(c work.Item, p work.Phase, w int, selected bool) []string {
	inner := w - 1
	if m.bordered() {
		inner = w - 2
	}
	glyph := ""
	switch {
	case c.Phase == work.Archived:
	case m.marks[c.Name]:
		glyph = lipgloss.NewStyle().Foreground(theme.Accent).Render("✓")
	case m.waiting[c.Name]:
		glyph = lipgloss.NewStyle().Foreground(theme.Attention).Render("⚑")
	case m.running[herdr.AgentName(c.Name)]:
		glyph = lipgloss.NewStyle().Foreground(theme.Running).Render("●")
	}
	firstW := inner
	if glyph != "" {
		firstW -= 2 // "● "
	}
	var badges, styled []string // each segment is styled apart so one's reset does not end another's style
	if n := m.waves[c.Name]; n > 0 && c.Phase != work.Archived {
		badges = append(badges, fmt.Sprintf("≋%d", n))
		styled = append(styled, lipgloss.NewStyle().Foreground(theme.Dim).Render(badges[0]))
	}
	if b := milestone(c.Name); b != "" {
		badges = append(badges, b)
		styled = append(styled, lipgloss.NewStyle().Foreground(theme.Milestone).Render(b))
	}
	badge := strings.Join(badges, " ")
	nameW := firstW
	if badge != "" {
		nameW = firstW - lipgloss.Width(badge) - 1
	}
	name := FitName(c.Name, nameW)
	first := lipgloss.NewStyle().Bold(true).Render(name)
	if badge != "" {
		first += strings.Repeat(" ", max(1, firstW-lipgloss.Width(name)-lipgloss.Width(badge))) + strings.Join(styled, " ")
	}
	if glyph != "" {
		first = glyph + " " + first
	}
	var second, stage, third string
	switch {
	case c.Phase == work.Archived && c.ArchivedOn != "":
		second = "archived " + c.ArchivedOn
		if len(second) > inner { // a 20-cell column has no room for both
			second = c.ArchivedOn
		}
		second = theme.Faint.Render(second)
	case c.Phase == work.Archived:
		second = theme.Faint.Render("archived")
	default:
		second = progressBar(c.Done, c.Total, max(3, min(10, inner-8)), phaseColor(p))
		if s, ok := m.stages[c.Name]; ok {
			stage = lipgloss.NewStyle().MaxWidth(inner).Render(StageLine(s, inner))
		}
		marks, created, aged := "", c.Created, age(m.now().Sub(c.Modified))
		if p == work.Draft || p == work.Ready {
			marks = planMarks(c.Artifacts) + "  "
		}
		if strings.HasPrefix(created, m.now().Format("2006-")) {
			created = created[5:] // the year is the current one
		}
		third = marks + aged
		if dated := marks + created + " · " + aged; created != "" && lipgloss.Width(dated) <= inner {
			third = dated // a narrow Card drops the date before the age is cut
		}
		third = theme.Faint.Render(third)
	}
	if m.bordered() {
		border, colour := lipgloss.RoundedBorder(), theme.Dim
		if selected {
			border, colour = lipgloss.ThickBorder(), theme.Accent
		}
		// cut first: Width would wrap a long line into a taller box
		content := lipgloss.NewStyle().MaxWidth(inner).Render(strings.Join(lines(first, second, stage, third), "\n"))
		box := lipgloss.NewStyle().Border(border).BorderForeground(colour).Width(inner).Render(content)
		return strings.Split(box, "\n")
	}
	mark := " "
	if selected {
		mark = "▌"
	}
	var got []string
	for _, l := range lines(first, second, stage, third) {
		got = append(got, mark+l)
	}
	return append(got, "")
}

// lines are a Card's lines: first, second, the stage line when there is one, and third.
func lines(first, second, stage, third string) []string {
	if stage == "" {
		return []string{first, second, third}
	}
	return []string{first, second, stage, third}
}
