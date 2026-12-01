// Package start hands a Change to an agent session in its own herdr tab.
package start

import (
	"bytes"
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/zeotyn/spec-kanban/internal/config"
	"github.com/zeotyn/spec-kanban/internal/herdr"
	"github.com/zeotyn/spec-kanban/internal/work"
	"github.com/zeotyn/spec-kanban/internal/worktree"
)

// Worktree holds the worktree settings: whether Start works in the Change's checkout, the
// configured base of a new worktree ("" to detect it), whether Start commits the plan there, and
// Record, which, when set, is told the base of each branch Start creates.
type Worktree struct {
	On     bool
	Base   string
	Commit bool
	Record func(change, base string)
}

// Start sends prompt to a herdr agent of kind named after the Change: Prepare, then Launch when the
// agent has to be started. src reads project's open Items, git runs git inside project.
func Start(project, change, kind, prompt string, wt Worktree, run herdr.Runner, src work.Source, git herdr.Runner) error {
	if err := checkOpen(project, change, src); err != nil {
		return err
	}
	pane, tab, err := Prepare(project, change, wt, run, src, git)
	if err != nil || pane == "" {
		return err
	}
	return Launch(change, kind, prompt, pane, tab, run)
}

// Kind is the agent kind Start launches: configured when set, else the kind herdr reports for the
// agent in pane, else claude. A reported kind herdr cannot start counts as none.
func Kind(configured, pane string, run herdr.Runner) string {
	if configured != "" {
		return configured
	}
	if pane == "" {
		return "claude"
	}
	out, err := run("agent", "get", pane)
	var got struct {
		Result struct {
			Agent struct {
				Agent string `json:"agent"`
			} `json:"agent"`
		} `json:"result"`
	}
	if err != nil || json.Unmarshal(out, &got) != nil || !slices.Contains(config.Kinds, got.Result.Agent.Agent) {
		return "claude"
	}
	return got.Result.Agent.Agent
}

// Prepare returns the pane and tab to launch the agent in, "" for none: it focuses a busy agent tab,
// returns an idle one or opens a new one unfocused (focus moves only in Launch). With wt.On the new
// tab is in the Change's checkout, the one on the branch named like the Change, which herdr creates
// as a worktree when there is none. An agent of that name outside project and its checkouts is
// refused. A new worktree's ref must hold the Change at src's Rel. Before it returns a pane, src
// prepares the checkout the agent works in. git runs git inside project.
func Prepare(project, change string, wt Worktree, run herdr.Runner, src work.Source, git herdr.Runner) (pane, tab string, err error) {
	return prepare(project, change, wt, run, src, git, func(string, string) error { return step(run, "agent", "focus", herdr.AgentName(change)) })
}

// PrepareUnfocused is Prepare refusing an agent of the Change that already runs instead of focusing it.
func PrepareUnfocused(project, change string, wt Worktree, run herdr.Runner, src work.Source, git herdr.Runner) (pane, tab string, err error) {
	return prepare(project, change, wt, run, src, git, func(string, string) error { return fmt.Errorf("%s already runs", change) })
}

// Run sends command to the Change's agent when it holds its pane's foreground: when idle or done, it prompts
// it and focuses its tab; otherwise it sends nothing and returns an error carrying the status. With no
// such agent it places a tab as Prepare does and returns it, for the caller to launch an agent with
// command in. Unlike Start, nothing watches the agent afterwards.
func Run(project, change, command string, wt Worktree, run herdr.Runner, src work.Source, git herdr.Runner) (pane, tab string, err error) {
	return prepare(project, change, wt, run, src, git, func(status, tab string) error {
		if status != "idle" && status != "done" { // done: its turn ended, not yet seen
			return notice{fmt.Errorf("%s is %s: wait until it is idle", change, cmp.Or(status, "unknown"))}
		}
		if err := step(run, "agent", "prompt", herdr.AgentName(change), command); err != nil {
			return err
		}
		return step(run, "tab", "focus", tab)
	})
}

// notice is an error the Board shows in its footer, not as a failure.
type notice struct{ error }

func (notice) Notice() bool { return true }

// prepare is Prepare, calling foreground with the agent's status and tab instead of focusing it.
func prepare(project, change string, wt Worktree, run herdr.Runner, src work.Source, git herdr.Runner, foreground func(status, tab string) error) (pane, tab string, err error) {
	pane, tab, dir, err := place(project, change, wt, run, src, git, foreground)
	if err != nil || pane == "" {
		return "", "", err
	}
	if err := src.Prepare(dir, change); err != nil {
		return "", "", fmt.Errorf("prepare %s in %s: %w", change, dir, err)
	}
	return pane, tab, nil
}

// place is prepare without the Source's preparation; dir is the checkout of the returned pane.
func place(project, change string, wt Worktree, run herdr.Runner, src work.Source, git herdr.Runner, foreground func(status, tab string) error) (pane, tab, dir string, err error) {
	out, err := run("agent", "get", herdr.AgentName(change))
	switch {
	case err == nil:
		var got struct {
			Result struct {
				Agent struct {
					PaneID string `json:"pane_id"`
					TabID  string `json:"tab_id"`
					Cwd    string `json:"cwd"`
					Status string `json:"agent_status"`
				} `json:"agent"`
			} `json:"result"`
		}
		if err := json.Unmarshal(out, &got); err != nil {
			return "", "", "", fmt.Errorf("agent get: %w", err)
		}
		d := dirs(project, worktree.List(git))
		if cwd := got.Result.Agent.Cwd; cwd != "" && !insideAny(cwd, d) { // no cwd: nothing to check against
			return "", "", "", fmt.Errorf("agent %s already runs in %s", change, cwd)
		}
		a := got.Result.Agent
		running, err := agentRunning(run, a.PaneID)
		if err != nil {
			return "", "", "", err
		}
		if running {
			return "", "", "", foreground(a.Status, a.TabID)
		}
		return a.PaneID, a.TabID, containing(a.Cwd, d), nil
	case !strings.Contains(err.Error(), "agent_not_found"):
		return "", "", "", fmt.Errorf("agent get: %w", err)
	}
	var checkouts []worktree.Checkout
	if wt.On {
		checkouts = worktree.List(git)
	}
	i := slices.IndexFunc(checkouts, func(c worktree.Checkout) bool { return c.Branch == change })
	switch {
	case len(checkouts) == 0 || i >= 0 && filepath.Clean(checkouts[i].Path) == filepath.Clean(project):
		pane, tab, err := newTab(run, "--cwd", project, "--label", change, "--no-focus")
		return pane, tab, project, err
	case i >= 0:
		path := checkouts[i].Path
		out, err := run("worktree", "open", "--cwd", project, "--path", path, "--label", change, "--no-focus")
		if err != nil {
			return "", "", "", fmt.Errorf("worktree open: %w", err)
		}
		var opened struct {
			Result struct {
				AlreadyOpen bool `json:"already_open"`
				Workspace   struct {
					WorkspaceID string `json:"workspace_id"`
				} `json:"workspace"`
			} `json:"result"`
		}
		if err := json.Unmarshal(out, &opened); err != nil {
			return "", "", "", fmt.Errorf("worktree open: %w", err)
		}
		if opened.Result.AlreadyOpen { // its root pane may be in use
			pane, tab, err := newTab(run, "--workspace", opened.Result.Workspace.WorkspaceID, "--cwd", path, "--label", change, "--no-focus")
			return pane, tab, path, err
		}
		pane, tab, err := created("worktree open", out)
		return pane, tab, path, err
	}
	ref, base := change, ""
	if _, err := git("rev-parse", "--verify", "--quiet", "refs/heads/"+change); err != nil {
		ref = worktree.Base(wt.Base, git)
		base = ref
		if wt.Commit {
			if err := commitPlan(git, base, src.Rel(change), change); err != nil {
				return "", "", "", err
			}
		}
	}
	if _, err := git("cat-file", "-e", ref+":"+src.Rel(change)); err != nil {
		return "", "", "", notOn(change, ref)
	}
	pane, tab, dir, err = createWorktree(project, change, base, run)
	if base != "" && base != "HEAD" && wt.Record != nil { // HEAD names no branch to merge back into
		if err != nil { // herdr may have made the branch and then printed broken output
			_, missing := git("rev-parse", "--verify", "--quiet", "refs/heads/"+change)
			if missing != nil {
				return pane, tab, dir, err
			}
		}
		wt.Record(change, base)
	}
	return pane, tab, dir, err
}

// commitPlan commits the uncommitted files under rel, and only those, as "docs: plan <change>" when the
// checkout is on the local branch base; otherwise it commits nothing. It returns git's error, with rel
// unstaged again after a failed commit.
func commitPlan(git herdr.Runner, base, rel, change string) error {
	if out, err := git("branch", "--show-current"); err != nil || strings.TrimSpace(string(out)) != base {
		return nil
	}
	if out, err := git("status", "--porcelain", "--", rel); err != nil || len(bytes.TrimSpace(out)) == 0 {
		return err
	}
	if _, err := git("add", "--", rel); err != nil {
		return err
	}
	if _, err := git("commit", "-m", "docs: plan "+change, "--", rel); err != nil {
		git("reset", "-q", "--", rel) // a failed unstage leaves the index as the user could, so git's error wins
		return err
	}
	return nil
}

// notOn is the refusal of a Change missing from ref.
func notOn(change, ref string) error {
	return fmt.Errorf(`%s is not on %s: commit it there, set base, or set "commit": true`, change, ref)
}

// createWorktree has herdr create a worktree of project on branch, new from base unless base is "",
// in an unfocused workspace labelled branch, and returns its root pane, tab and path.
func createWorktree(project, branch, base string, run herdr.Runner) (pane, tab, path string, err error) {
	args := []string{"worktree", "create", "--cwd", project, "--branch", branch}
	if base != "" {
		args = append(args, "--base", base)
	}
	out, err := run(append(args, "--label", branch, "--no-focus")...)
	if err != nil {
		return "", "", "", fmt.Errorf("worktree create: %w", err)
	}
	var made struct {
		Result struct {
			Worktree struct {
				Path string `json:"path"`
			} `json:"worktree"`
			RootPane struct {
				Cwd string `json:"cwd"`
			} `json:"root_pane"`
		} `json:"result"`
	}
	_ = json.Unmarshal(out, &made) // created reports broken output
	path = cmp.Or(made.Result.Worktree.Path, made.Result.RootPane.Cwd)
	if pane, tab, err = created("worktree create", out); err == nil && path == "" {
		err = fmt.Errorf("worktree create: no worktree path in %s", out)
	}
	return pane, tab, path, err
}

// newTab runs tab create with args and returns its root pane and tab.
func newTab(run herdr.Runner, args ...string) (pane, tab string, err error) {
	out, err := run(append([]string{"tab", "create"}, args...)...)
	if err != nil {
		return "", "", fmt.Errorf("tab create: %w", err)
	}
	return created("tab create", out)
}

// created reads the root pane and tab from what tab create, worktree create or worktree open printed.
func created(cmd string, out []byte) (pane, tab string, err error) {
	var got struct {
		Result struct {
			RootPane struct {
				PaneID string `json:"pane_id"`
				TabID  string `json:"tab_id"`
			} `json:"root_pane"`
			Tab struct {
				TabID string `json:"tab_id"`
			} `json:"tab"`
		} `json:"result"`
	}
	err = json.Unmarshal(out, &got)
	pane, tab = got.Result.RootPane.PaneID, got.Result.Tab.TabID
	if tab == "" {
		tab = got.Result.RootPane.TabID
	}
	if err != nil || pane == "" || tab == "" {
		return "", "", fmt.Errorf("%s: no pane or tab id in %s", cmd, out)
	}
	return pane, tab, nil
}

// Launch focuses tab, waits for the shell prompt of pane, starts an agent of kind named <change> in
// it, waits until it is ready and sends prompt.
func Launch(change, kind, prompt, pane, tab string, run herdr.Runner) error {
	if _, err := run("tab", "focus", tab); err != nil {
		return fmt.Errorf("tab focus: %w", err)
	}
	return LaunchUnfocused(change, kind, prompt, pane, run)
}

// LaunchUnfocused is Launch without focusing the tab: the shell-ready probe needs no focus.
func LaunchUnfocused(change, kind, prompt, pane string, run herdr.Runner) error {
	if err := ready(change, pane, run); err != nil {
		return err
	}
	if busy, err := startAgent(run, change, kind, pane); busy {
		return fmt.Errorf("herdr kept refusing the pane as busy in tab %q, %s was not started and the prompt was not sent: %w%s", change, kind, err, tail(pane, run))
	} else if err != nil {
		return fmt.Errorf("%s did not become ready in tab %q, the prompt was not sent: %w%s", kind, change, err, tail(pane, run))
	}
	if _, err := run("agent", "prompt", herdr.AgentName(change), prompt); err != nil {
		return fmt.Errorf("%s runs in tab %q but the prompt was not sent: %w", kind, change, err)
	}
	if kind == "claude" {
		return submitted(run, change, pane, prompt)
	}
	return nil
}

// submitted makes sure the claude agent of change in pane took prompt, whose Enter Claude Code may
// lose while it settles. It checks every second for 5 s, then up to 3 times sends Enter and checks
// every second for 2 s more. The prompt is taken when the agent works or its input box is empty, holds other text
// (typed by the user) or cannot be read; it still sits there while the box starts with its first 20
// characters.
func submitted(run herdr.Runner, change, pane, prompt string) error {
	head := []rune(strings.TrimSpace(prompt))
	head = head[:min(20, len(head))]
	taken := func() bool {
		if a, err := getAgent(run, herdr.AgentName(change)); err == nil && a.Status == "working" {
			return true
		}
		out, err := run("pane", "read", pane, "--source", "visible", "--format", "ansi")
		if err != nil {
			return true
		}
		text, found := inputBox(string(out))
		return !found || text == "" || !strings.HasPrefix(text, string(head))
	}
	poll := func(d time.Duration) bool { // checks after each second: Claude may not show the text at once
		for end := now().Add(d); now().Before(end); {
			if sleep(time.Second); taken() {
				return true
			}
		}
		return false
	}
	if poll(5 * time.Second) {
		return nil
	}
	for range 3 {
		run("pane", "send-keys", pane, "enter") // a lost Enter shows in the next check
		if poll(2 * time.Second) {
			return nil
		}
	}
	return fmt.Errorf("the prompt was typed but not submitted in tab %s%s", change, tail(pane, run))
}

// Agent is a named herdr agent as agent list reports it.
type Agent struct {
	Name   string `json:"name"`
	Cwd    string `json:"cwd"`
	Status string `json:"agent_status"`
}

// Agents returns herdr's agents in one agent list call.
func Agents(run herdr.Runner) ([]Agent, error) {
	out, err := run("agent", "list")
	if err != nil {
		return nil, fmt.Errorf("agent list: %w", err)
	}
	var list struct {
		Result struct {
			Agents []Agent `json:"agents"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, fmt.Errorf("agent list: %w", err)
	}
	return list.Result.Agents, nil
}

// InProject returns name → agent_status of the agents that work in project, one of its checkouts
// (read by git inside project) or below them. Only agents started with a name count, and Start
// names them herdr.AgentName of their Change.
func InProject(agents []Agent, project string, git herdr.Runner) map[string]string {
	got, d := map[string]string{}, dirs(project, worktree.List(git))
	for _, a := range agents {
		if a.Name != "" && insideAny(a.Cwd, d) {
			got[a.Name] = a.Status
		}
	}
	return got
}

// Running returns InProject of herdr's agents: the Running agents of project with their status.
func Running(project string, run, git herdr.Runner) (map[string]string, error) {
	agents, err := Agents(run)
	if err != nil {
		return nil, err
	}
	return InProject(agents, project, git), nil
}

// Waiting returns the Changes whose attention marker in marks (Change → reason) still holds, given
// the Project's agents (InProject, nil when herdr could not be asked) and its Items: an Escalation
// or Stall while the Change's agent exists and does not work, a Handoff while the Change is open.
func Waiting(marks, agents map[string]string, items []work.Item) map[string]bool {
	got := map[string]bool{}
	for change, why := range marks {
		shown := false
		switch why {
		case "escalation", "stall":
			status, ok := agents[herdr.AgentName(change)]
			shown = ok && status != "working"
		case "handoff":
			shown = slices.ContainsFunc(items, func(it work.Item) bool { return it.Name == change && it.Phase != work.Archived })
		}
		if shown {
			got[change] = true
		}
	}
	return got
}

// Stages returns the stages in recs (Change → recorded stage) that hold, given the Project's agents
// (InProject, nil when herdr could not be asked) and its Items: those of open Changes, stopped when
// the Change's agent is not among agents, except at handoff and when herdr could not be asked.
func Stages(recs map[string]work.Stage, agents map[string]string, items []work.Item) map[string]work.Stage {
	got := map[string]work.Stage{}
	for change, s := range recs {
		if !slices.ContainsFunc(items, func(it work.Item) bool { return it.Name == change && it.Phase != work.Archived }) {
			continue
		}
		_, present := agents[herdr.AgentName(change)]
		s.Stopped = agents != nil && !present && s.Name != "handoff"
		got[change] = s
	}
	return got
}

// dirs returns project and the paths of checkouts, the directories its agents work in.
func dirs(project string, checkouts []worktree.Checkout) []string {
	d := []string{project}
	for _, c := range checkouts {
		d = append(d, c.Path)
	}
	return d
}

// containing returns the longest of dirs that dir is or lies below, dirs[0] when none is or dir is "".
func containing(dir string, dirs []string) string {
	best := dirs[0]
	for _, d := range dirs {
		if dir != "" && insideAny(dir, []string{d}) && len(filepath.Clean(d)) > len(filepath.Clean(best)) {
			best = d
		}
	}
	return best
}

// insideAny reports whether dir is one of dirs or lies below one.
func insideAny(dir string, dirs []string) bool {
	dir = filepath.Clean(dir)
	return slices.ContainsFunc(dirs, func(d string) bool {
		d = filepath.Clean(d)
		return dir == d || strings.HasPrefix(dir, d+string(filepath.Separator))
	})
}

// agentRunning reports whether anything but the shell holds the foreground of pane: the agent, or a
// program the user started there, which is focused rather than overwritten. Its argv0 says nothing,
// since node-based agents show up as node.
func agentRunning(run herdr.Runner, pane string) (bool, error) {
	out, err := run("pane", "process-info", "--pane", pane)
	if err != nil {
		return false, fmt.Errorf("pane process-info: %w", err)
	}
	var info struct {
		Result struct {
			ProcessInfo struct {
				ShellPID int `json:"shell_pid"`
				Group    int `json:"foreground_process_group_id"`
			} `json:"process_info"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &info); err != nil || info.Result.ProcessInfo.ShellPID == 0 {
		return false, fmt.Errorf("pane process-info: unexpected output %s", out)
	}
	return info.Result.ProcessInfo.Group != info.Result.ProcessInfo.ShellPID, nil
}

// checkOpen fails unless change is an open Change of project.
func checkOpen(project, change string, src work.Source) error {
	names, err := src.Open(project)
	if err != nil {
		return err
	}
	if !slices.Contains(names, change) {
		return fmt.Errorf("%q is not an open change of %s", change, filepath.Base(project))
	}
	return nil
}

func step(run herdr.Runner, args ...string) error {
	if _, err := run(args...); err != nil {
		return fmt.Errorf("%s %s: %w", args[0], args[1], err)
	}
	return nil
}

// nonce returns six hex characters that tell one probe of ready from another; tests swap it.
var nonce = func() string {
	b := make([]byte, 3)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// ready waits until the shell of pane is at its prompt, which herdr does not report: it types an
// echo whose output, unlike the typed line, holds the marker, and waits for the marker; after 2 s
// without it, it types the next one, up to 30 times. The leading space answers an rc's question
// with "no" and keeps the line out of the shell's history. A refused pane run ends the wait at once;
// a shell that answers no probe is reported with the last wait's error and the lines of change's tab.
func ready(change, pane string, run herdr.Runner) error {
	var err error
	for range 30 {
		n := nonce()
		if _, err := run("pane", "run", pane, ` echo kanban-rea""dy-`+n); err != nil {
			return fmt.Errorf("pane run: %w", err)
		}
		if _, err = run("pane", "wait-output", pane, "--match", "kanban-ready-"+n, "--timeout", "2000"); err == nil {
			return nil
		}
	}
	return fmt.Errorf("shell did not reach its prompt in tab %q: %w%s", change, err, tail(pane, run))
}

// tail returns the last 8 non-empty lines of pane as the end of an error, or why they are missing.
func tail(pane string, run herdr.Runner) string {
	out, err := run("pane", "read", pane, "--source", "recent-unwrapped", "--lines", "20")
	if err != nil {
		return fmt.Sprintf("; pane could not be read: %v", err)
	}
	var lines []string
	for l := range strings.SplitSeq(string(out), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return "; pane shows: " + strings.Join(lines[max(0, len(lines)-8):], " | ")
}

// startAgent starts kind as the agent of change in pane, with extra appended to herdr's agent start.
// herdr refuses a pane whose shell is still drawing its prompt as agent_pane_busy, which the marker
// of ready cannot rule out, so such a refusal is tried again every 250 ms for up to 5 s. It returns
// the last error, and whether herdr still refused the pane as busy.
func startAgent(run herdr.Runner, change, kind, pane string, extra ...string) (bool, error) {
	args := append([]string{"agent", "start", herdr.AgentName(change), "--kind", kind, "--pane", pane, "--timeout", "60000"}, extra...)
	for end := now().Add(5 * time.Second); ; sleep(250 * time.Millisecond) {
		_, err := run(args...)
		if busy := err != nil && strings.Contains(err.Error(), `"code":"agent_pane_busy"`); !busy || !now().Before(end) {
			return busy, err
		}
	}
}
