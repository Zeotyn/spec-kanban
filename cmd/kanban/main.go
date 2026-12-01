// Command kanban is the spec-kanban herdr plugin.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/zeotyn/spec-kanban/internal/board"
	"github.com/zeotyn/spec-kanban/internal/cache"
	"github.com/zeotyn/spec-kanban/internal/config"
	"github.com/zeotyn/spec-kanban/internal/herdr"
	"github.com/zeotyn/spec-kanban/internal/project"
	"github.com/zeotyn/spec-kanban/internal/sidebar"
	"github.com/zeotyn/spec-kanban/internal/source/openspec"
	"github.com/zeotyn/spec-kanban/internal/source/speckit"
	"github.com/zeotyn/spec-kanban/internal/start"
	"github.com/zeotyn/spec-kanban/internal/work"
	"github.com/zeotyn/spec-kanban/internal/worktree"
)

// version is stamped by release builds with -ldflags "-X main.version=<version>".
var version = ""

// versionString is the stamped version, else the module version Go recorded in the build info.
func versionString() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		return info.Main.Version
	}
	return "(devel)"
}

const usage = `kanban — OpenSpec kanban board for herdr

Usage:
  kanban open       Open the Board popup for the invoking pane's project (plugin action)
  kanban board      Show the Board for $KANBAN_PROJECT (set by kanban open)
  kanban start <change>
                    Send the configured prompt for <change> to an agent in a new tab of the current
                    directory's project, or in a worktree of the project on a branch named <change>
  kanban launch <change> <pane> <tab> <kind> <prompt>
                    Focus tab, start an agent of kind in pane, send prompt and watch it until it hands
                    the Change off or goes away (internal, spawned by the Board)
  kanban run <change> <pane> <tab> <kind> <command>
                    Focus tab, start an agent of kind in pane and send command, without watching it
                    (internal, spawned by the Board for Verify and Archive)
  kanban resume <change> <pane> <tab>
                    Focus tab, reopen the session recorded for <change> in pane and watch it like launch
                    (internal, spawned by the Board)
  kanban escalate <change> <reason>
                    Ask the Main agent for a human's help with <change> (run by the Change's agent)
  kanban stage <change> implement|review|fix
                    Record the stage the agent of <change> is in (run by the Change's agent)
  kanban tell <pane> <title> <text>
                    Submit text to the Main agent in pane once its input line is empty, else show title
                    as a notification unless it is empty (internal, spawned by escalate and wave)
  kanban failures [--all]
                    Print the recorded failures of the current directory's project, or of every
                    project with --all, oldest first
  kanban wave start <N> <change>
                    Start <change> as a member of wave N, branched off wave-<N> and handing off to the
                    coordinator (run by the wave's coordinator, like the other wave commands)
  kanban wave drop <N> <change> ["<why>"]
                    Take <change> out of wave N for the reason why; its agent, worktree and branch stay
  kanban wave escalate <N> <reason>
                    Ask the Main agent for a human's help with wave N
  kanban wave finish <N>
                    Hand wave N to the Main agent once every member is archived on wave-<N> or dropped
  kanban wave-launch <N> <tab>
                    Launch the coordinator of wave N, prepared by the Board, in tab and watch it until
                    its Handoff (internal, spawned by the Board)
  kanban wave-member <project> <N> <change> <pane> <kind> <prompt>
                    Start the agent of a member in pane without focus and watch it (internal, spawned
                    by kanban wave start)
  kanban sync       Write every herdr workspace's project summary into its sidebar rows (plugin hook)
  kanban setup [--wait]
                    Add the keybinding and sidebar rows to herdr's config ($HERDR_CONFIG_PATH, else
                    ~/.config/herdr/config.toml), check and reload it; --wait waits for a key at the
                    end (the spec-kanban-setup action)
  kanban --version  Print the version
`

func main() {
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var err error
	switch cmd {
	case "open":
		detect, _ := sources(config.Default()) // the config only matters once the Project is found
		err = open(os.Getenv("HERDR_PLUGIN_CONTEXT_JSON"), herdr.Exec, detect)
	case "start":
		if len(os.Args) != 3 {
			fmt.Fprintf(os.Stderr, "kanban: start needs exactly one change name\n\n%s", usage)
			os.Exit(2)
		}
		err = startChange(os.Args[2], os.Stderr, herdr.Exec)
	case "launch":
		if len(os.Args) != 7 {
			fmt.Fprintf(os.Stderr, "kanban: launch needs a change name, a pane, a tab, an agent kind and a prompt\n\n%s", usage)
			os.Exit(2)
		}
		err = launch(os.Args[2], os.Args[3], os.Args[4], os.Args[5], os.Args[6], herdr.Exec)
	case "run":
		if len(os.Args) != 7 {
			fmt.Fprintf(os.Stderr, "kanban: run needs a change name, a pane, a tab, an agent kind and a command\n\n%s", usage)
			os.Exit(2)
		}
		err = runCommand(os.Args[2], os.Args[3], os.Args[4], os.Args[5], os.Args[6], herdr.Exec)
	case "resume":
		if len(os.Args) != 5 {
			fmt.Fprintf(os.Stderr, "kanban: resume needs a change name, a pane and a tab\n\n%s", usage)
			os.Exit(2)
		}
		err = resumeChange(os.Args[2], os.Args[3], os.Args[4], herdr.Exec)
	case "escalate":
		if len(os.Args) < 4 || strings.TrimSpace(strings.Join(os.Args[3:], "")) == "" {
			fmt.Fprintf(os.Stderr, "kanban: escalate needs a change name and a reason\n\n%s", usage)
			os.Exit(2)
		}
		detect, sourceFor := layered(config.Dir(herdr.Exec))
		var cwd string
		if cwd, err = os.Getwd(); err == nil {
			err = escalate(os.Args[2], os.Args[3:], cwd, os.Stdout, herdr.Exec, detect, sourceFor, gitCLI)
		}
	case "stage":
		if len(os.Args) != 4 {
			fmt.Fprintf(os.Stderr, "kanban: stage needs a change name and a stage\n\n%s", usage)
			os.Exit(2)
		}
		detect, sourceFor := layered(config.Dir(herdr.Exec))
		var cwd string
		if cwd, err = os.Getwd(); err == nil {
			err = stage(os.Args[2], os.Args[3], cwd, detect, sourceFor, gitCLI)
		}
	case "tell":
		if len(os.Args) != 5 {
			fmt.Fprintf(os.Stderr, "kanban: tell needs a pane, a title and a text\n\n%s", usage)
			os.Exit(2)
		}
		tellLater(os.Args[2], os.Args[3], os.Args[4], herdr.Exec)
	case "failures":
		if len(os.Args) > 3 || len(os.Args) == 3 && os.Args[2] != "--all" {
			fmt.Fprintf(os.Stderr, "kanban: failures takes no argument but --all\n\n%s", usage)
			os.Exit(2)
		}
		detect, _ := sources(config.Default()) // detect does not depend on the config
		var cwd string
		if cwd, err = os.Getwd(); err == nil {
			err = failures(len(os.Args) == 3, cwd, os.Stdout, detect, gitCLI)
		}
	case "wave", "wave-launch", "wave-member":
		err = waveMain(cmd, os.Args[2:])
	case "board":
		err = showBoard(os.Getenv("KANBAN_PROJECT"))
	case "sync":
		dir := cache.Dir()
		detect, sourceFor := layered(config.Dir(herdr.Exec))
		err = refresh(dir, herdr.Exec, detect, sourceFor, gitCLI)
	case "setup":
		if len(os.Args) > 3 || len(os.Args) == 3 && os.Args[2] != "--wait" {
			fmt.Fprintf(os.Stderr, "kanban: setup takes no argument but --wait\n\n%s", usage)
			os.Exit(2)
		}
		var path string
		if path, err = herdrConfigPath(); err == nil {
			err = setup(path, os.Stdout, herdr.Exec, time.Now())
		}
		if len(os.Args) == 3 {
			if err != nil {
				fmt.Println("kanban:", err)
			}
			waitKey("\nPress any key to close.")
			if err != nil {
				os.Exit(1) // already shown
			}
		}
	case "--version":
		fmt.Println(versionString())
	case "-h", "--help", "":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "kanban: unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "kanban:", err)
		os.Exit(1)
	}
}

// open opens the board pane for the project of the pane the action was invoked from; detect
// recognises a Project.
func open(contextJSON string, run herdr.Runner, detect func(dir string) bool) error {
	var ctx struct {
		FocusedPaneID  string `json:"focused_pane_id"`
		FocusedPaneCwd string `json:"focused_pane_cwd"`
		WorkspaceCwd   string `json:"workspace_cwd"`
	}
	_ = json.Unmarshal([]byte(contextJSON), &ctx) // missing or broken context means no project
	cwd := ctx.FocusedPaneCwd
	if cwd == "" {
		cwd = ctx.WorkspaceCwd
	}
	args := []string{"plugin", "pane", "open", "--plugin", "spec-kanban", "--entrypoint", "board", "--focus"}
	if proj := project.Find(cwd, detect); proj != "" {
		args = append(args, "--cwd", proj, "--env", "KANBAN_PROJECT="+proj)
	}
	if ctx.FocusedPaneID != "" { // the Board starts the agent kind running there
		args = append(args, "--env", "KANBAN_MAIN_PANE="+ctx.FocusedPaneID)
	}
	out, err := run(args...)
	os.Stdout.Write(out) // shows up in herdr plugin log list
	return err
}

// startChange starts change from a shell through run; a config warning goes to stderr and Start goes on.
func startChange(change string, stderr io.Writer, run herdr.Runner) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	detect, _ := sources(config.Default()) // detect does not depend on the config
	proj := project.Find(cwd, detect)
	cfg, warn := config.LoadFor(config.Dir(run), proj) // the global config alone without a Project
	if warn != nil {
		fmt.Fprintln(stderr, "kanban:", warn)
	}
	if proj == "" {
		return fmt.Errorf("no OpenSpec or Spec Kit project at or above %s", cwd)
	}
	_, sourceFor := sources(cfg)
	src := sourceFor(proj)
	kind := start.Kind(cfg.Agent, os.Getenv("HERDR_PANE_ID"), run)
	wt := start.Worktree{On: cfg.Worktree, Base: cfg.Base, Commit: cfg.Commit, Record: recordBase(proj)}
	return start.Start(proj, change, kind, cfg.PromptFor(change, src.Prompt(proj, kind)), wt, run, src, gitCLI(proj))
}

// recordBase records the base of each branch Start creates for proj where the Handoff and the Spec Kit
// merge check find it; a lost record only leaves them to the base by the rule.
func recordBase(proj string) func(change, base string) {
	return func(change, base string) { _ = cache.WriteBase(cache.UserDir(), proj, change, base) }
}

// handoffBase is the base the Handoff of change merges into: base (a wave member's wave branch), else
// the one recorded when Start created its branch, else configured; "" leaves it to the rule.
func handoffBase(proj, change, base, configured string) string {
	recorded, _ := cache.ReadBase(cache.UserDir(), proj, change)
	return cmp.Or(base, recorded, configured)
}

// showBoard runs the Board UI. No cwd fallback: herdr starts the pane in the plugin root,
// which is itself an OpenSpec project. The callbacks read cfg when they run: c reloads it.
// The Source is chosen at opening.
func showBoard(proj string) error {
	dir, cfgDir := cache.Dir(), config.Dir(herdr.Exec)
	cfg, warn := config.LoadFor(cfgDir, proj)
	notice := boardNotice(warn, cache.UserDir(), proj, time.Now())
	_, sourceFor := sources(cfg)
	src := sourceFor(proj)
	git := gitCLI(proj)
	wt := func() start.Worktree {
		return start.Worktree{On: cfg.Worktree, Base: cfg.Base, Commit: cfg.Commit, Record: recordBase(proj)}
	}
	startOne := func(change string, text *string) error { // no checkOpen: the Board only offers open Changes, and it costs ~0.65 s
		pane, tab, err := start.Prepare(proj, change, wt(), herdr.Exec, src, git)
		if err != nil || pane == "" {
			return err
		}
		kind := start.Kind(cfg.Agent, os.Getenv("KANBAN_MAIN_PANE"), herdr.Exec) // resolved on s, not on open
		self, err := os.Executable()
		if err != nil {
			return err
		}
		return spawn("launch", change, pane, tab, kind, boardPrompt(cfg, src, proj, change, kind, self, text))
	}
	act := func(change string, a work.Action) error { // the Source's command alone: prompt and instructions are for Start
		command := src.Command(a, change)
		pane, tab, err := start.Run(proj, change, command, wt(), herdr.Exec, src, git)
		if err != nil || pane == "" {
			return err
		}
		kind := start.Kind(cfg.Agent, os.Getenv("KANBAN_MAIN_PANE"), herdr.Exec)
		return spawn("run", change, pane, tab, kind, command)
	}
	reopenable := func(change string) bool { return start.ResumeArgs(cache.ReadSession(dir, proj, change)) != nil }
	resumable := func(change string) (string, bool) {
		return cache.ReadSession(dir, proj, change).Agent, reopenable(change)
	}
	resume := func(change string) error {
		pane, tab, err := start.Prepare(proj, change, wt(), herdr.Exec, src, git)
		if err != nil || pane == "" {
			return err
		}
		if !reopenable(change) { // a Running badge without a record, and the agent was idle
			return fmt.Errorf("no reopenable session for %s", change)
		}
		return spawn("resume", change, pane, tab)
	}
	// a failure the Board shows in its box is logged, like one after it closed
	logStart := func(change string, text *string) error { return shown("start", proj, change, startOne(change, text)) }
	logResume := func(change string) error { return shown("resume", proj, change, resume(change)) }
	logAct := func(change string, a work.Action) error { return shown("run", proj, change, act(change, a)) }
	_, err := tea.NewProgram(board.New(proj, func(it work.Item) work.Docs { return src.Docs(proj, it) }, loader(dir, proj, src, git), time.Now, cache.Read(dir, proj), lookup(proj, dir, cache.UserDir(), herdr.Exec, git), logStart,
		resumable, logResume, logAct, lacking(src), cfg.Hide, notice, versionString(), boardWave(cfg, src, proj)).WithConfig(boardConfig(cfgDir, &cfg, src, proj)), tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	return err
}

// boardConfig is the Board's Config for proj with the configs in dir: S's text and Reload go through
// cfg, which the Board's other callbacks read too. The settings form edits the global config.json and
// proj's Project config.
func boardConfig(dir string, cfg *config.Config, src work.Source, proj string) board.Config {
	return board.Config{
		Text:   func(change string) string { return startText(*cfg, change) },
		Levels: func() (config.Raw, config.Raw, string, error) { return config.Levels(dir, proj) },
		Save: func(global, project *config.Raw) error {
			if global != nil {
				if err := config.Save(dir, "", *global); err != nil {
					return err
				}
			}
			if project != nil {
				return config.Save(dir, proj, *project)
			}
			return nil
		},
		Branches: func() []string {
			out, err := gitCLI(proj)("for-each-ref", "--format=%(refname:lstrip=2)", "refs/heads")
			if err != nil {
				return nil
			}
			return strings.Fields(string(out))
		},
		Path: func(project bool) (string, error) {
			if project {
				return config.File(dir, proj)
			}
			return config.File(dir, "")
		},
		Reload: func() ([5]bool, board.Wave, string) {
			c, warn := config.LoadFor(dir, proj)
			*cfg = c
			if warn != nil {
				return c.Hide, boardWave(c, src, proj), warn.Error()
			}
			return c.Hide, boardWave(c, src, proj), ""
		},
	}
}

// boardNotice is the notice the Board of proj opens with at now: the config warning when there is
// one, else proj's newest failure in the failure log in user since the last opening (24 hours ago
// when there was none), which it records as now. A record that cannot be read or written means no
// notice; a broken one is replaced.
func boardNotice(warn error, user, proj string, now time.Time) string {
	if warn != nil {
		return warn.Error() // the opening is not recorded, so the failure shows next time
	}
	since, err := cache.ReadOpened(user, proj)
	if errors.Is(err, fs.ErrNotExist) {
		since, err = now.Add(-24*time.Hour), nil
	}
	if cache.WriteOpened(user, proj, now) != nil || err != nil {
		return ""
	}
	var last *cache.Failure
	for _, f := range cache.ReadFailures(user) { // oldest first
		if f.Project == proj && f.Time.After(since) {
			last = &f
		}
	}
	if last == nil {
		return ""
	}
	first, _, _ := strings.Cut(last.Error, "\n")
	return fmt.Sprintf("%s failed %s %s ago: %s", last.Step, last.Change, age(now.Sub(last.Time)), first)
}

// age is d rounded down to seconds, minutes, hours or days: 40s, 4m, 2h, 3d.
func age(d time.Duration) string {
	switch d = max(d, 0); {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d/time.Second))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d/time.Hour))
	}
	return fmt.Sprintf("%dd", int(d/(24*time.Hour)))
}

// lookup returns the Board's agent lookup: the names of proj's Running agents, and the Changes
// whose attention marker and the stages in user that still hold for those agents and the Items
// cached in dir.
func lookup(proj, dir, user string, run, git herdr.Runner) func() (running, waiting map[string]bool, stages map[string]work.Stage, err error) {
	return func() (map[string]bool, map[string]bool, map[string]work.Stage, error) {
		agents, err := start.Running(proj, run, git) // nil on error: only Handoff markers hold, stages are current
		names := map[string]bool{}
		for name := range agents {
			names[name] = true
		}
		items := cache.Read(dir, proj)
		return names, start.Waiting(cache.ReadMarks(user, proj), agents, items), start.Stages(cache.ReadStages(user, proj), agents, items), err
	}
}

// boardPrompt is the prompt of a Start from the Board: what kanban start sends, then the sentences
// that tell the agent how to report its stage and how to escalate with the plugin binary self. A non-nil text (S's line)
// replaces the configured prompt when one is set, else the instructions; blank, it means the
// Source's prompt alone.
func boardPrompt(cfg config.Config, src work.Source, proj, change, kind, self string, text *string) string {
	if text != nil {
		t := strings.TrimSpace(*text)
		if cfg.Prompt == "" || t == "" {
			cfg.Prompt, cfg.Instructions = "", t
		} else {
			cfg.Prompt = t
		}
	}
	return cfg.PromptFor(change, src.Prompt(proj, kind)) + " " + start.StageSentence(self, change) + " " + start.Sentence(self, change)
}

// startText is what S's line holds for change: the configured prompt for it, else the instructions.
func startText(cfg config.Config, change string) string {
	if cfg.Prompt != "" {
		return strings.ReplaceAll(cfg.Prompt, "{change}", change)
	}
	return cfg.Instructions
}

// lacking returns why src cannot do an action, "" when it names the action's command.
func lacking(src work.Source) func(work.Action) string {
	return func(a work.Action) string {
		if src.Command(a, "") != "" {
			return ""
		}
		name := "OpenSpec"
		if _, ok := src.(*speckit.Source); ok {
			name = "Spec Kit"
		}
		return name + " has no " + string(a)
	}
}

// spawn runs kanban with args detached in its own session, so it outlives the Board's popup.
// Only the child moves focus, so a popup that closes on focus loss cannot kill the Board before the spawn.
var spawn = func(args ...string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(self, args...)
	cmd.Env = childEnv(os.Environ())
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// childEnv drops HERDR_PANE_ID and HERDR_TAB_ID from env: the popup they name is gone.
func childEnv(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		return strings.HasPrefix(kv, "HERDR_PANE_ID=") || strings.HasPrefix(kv, "HERDR_TAB_ID=")
	})
}

// fail reports that step of change of proj failed with err: it logs it and shows a herdr
// notification, since nobody reads a detached command's stderr.
func fail(run herdr.Runner, step, proj, change string, err error) {
	logFailure(step, proj, change, err)
	run("notification", "show", "spec-kanban: "+step+" failed", "--body", err.Error()+"\n\nDetails: kanban failures")
}

// logFailure appends a record that step of change of proj failed with err to the failure log,
// ignoring a write error.
func logFailure(step, proj, change string, err error) {
	_ = cache.AppendFailure(cache.UserDir(), cache.Failure{Time: time.Now(), Project: proj, Change: change, Step: step, Error: err.Error()})
}

// shown returns err of step of change of proj, which the Board shows in its failure box unless it
// is a notice: such a failure is logged and the Board's opening recorded, so the next opening does
// not show it again.
func shown(step, proj, change string, err error) error {
	var n board.Notice
	if err != nil && !(errors.As(err, &n) && n.Notice()) {
		logFailure(step, proj, change, err)
		_ = cache.WriteOpened(cache.UserDir(), proj, time.Now())
	}
	return err
}

// launch prepares the agent's first reports, runs start.Launch and reports a failure with fail. A
// Start from the Board is then watched.
func launch(change, pane, tab, kind, prompt string, run herdr.Runner) error {
	reportable(os.Getenv("KANBAN_PROJECT"), change, os.Getenv("KANBAN_MAIN_PANE"))
	if err := start.Launch(change, kind, prompt, pane, tab, run); err != nil {
		fail(run, "start", os.Getenv("KANBAN_PROJECT"), change, err)
		return err
	}
	watch(os.Getenv("KANBAN_PROJECT"), change, os.Getenv("KANBAN_MAIN_PANE"), "", false, run)
	return nil
}

// watch records the Main pane of change for Escalation, clears its attention marker, and watches
// the agent of change until it hands off or goes away; only for the Board (proj set). base overrides
// the configured base unless it is "".
func watch(proj, change, mainPane, base string, resumed bool, run herdr.Runner) {
	if proj == "" {
		return
	}
	cfgDir := config.Dir(run)
	cfg, _ := config.LoadFor(cfgDir, proj) // a broken config was already shown by the Board
	_, sourceFor := sources(cfg)
	src := sourceFor(proj)
	detect, layeredFor := layered(cfgDir) // the sidebar pass after a marker syncs every Project
	dir, git, loadGit := cache.Dir(), gitCLI(proj), gitCLI(proj)
	if !cfg.Worktree { // the agent works in the Project: a leftover checkout of the Change must not supply its Progress
		loadGit = func(...string) ([]byte, error) { return nil, errors.New("worktree off") }
	}
	user := cache.UserDir()                           // where kanban escalate finds them
	_ = cache.WriteMain(user, proj, change, mainPane) // a lost record only leaves Escalation to the marker
	cache.ClearMark(user, proj, change)
	start.Watch(start.Watched{Project: proj, Change: change, Main: mainPane, Base: handoffBase(proj, change, base, cfg.Base), On: cfg.Worktree, Resumed: resumed,
		Load:      loader(dir, proj, src, loadGit),
		Source:    src,
		Record:    func(s herdr.Session) { _ = cache.WriteSession(dir, proj, change, s) }, // a lost record only stops resume from the Board
		Escalated: func() bool { return cache.ReadMarks(user, proj)[change] == "escalation" },
		Mark:      marker(proj, change, run, detect, layeredFor, gitCLI),
		Clear:     func() { cache.ClearMark(user, proj, change) },
		HandedOff: func() { _ = cache.WriteStage(user, proj, change, "handoff") }, // a lost stage only hides the line
	}, run, git)
}

// reportable clears the stage of change of proj and records its Main pane before its agent starts,
// which may run kanban stage at once: that finds proj through the Main record. Only for the Board
// (proj set); watch records the Main pane again for a resume.
func reportable(proj, change, mainPane string) {
	if proj != "" {
		user := cache.UserDir()
		cache.ClearStage(user, proj, change)
		_ = cache.WriteMain(user, proj, change, mainPane) // a lost record only puts the stage in the worktree
	}
}

// runCommand runs start.Launch with command and reports a failure with fail; nothing watches the agent.
func runCommand(change, pane, tab, kind, command string, run herdr.Runner) error {
	err := start.Launch(change, kind, command, pane, tab, run)
	if err != nil {
		fail(run, "run", os.Getenv("KANBAN_PROJECT"), change, err)
	}
	return err
}

// resumeChange reopens the session recorded for change of $KANBAN_PROJECT, reports a failure with
// fail, and watches a resume from the Board.
func resumeChange(change, pane, tab string, run herdr.Runner) error {
	s := cache.ReadSession(cache.Dir(), os.Getenv("KANBAN_PROJECT"), change)
	if err := start.Resume(change, s, pane, tab, run); err != nil {
		fail(run, "resume", os.Getenv("KANBAN_PROJECT"), change, err)
		return err
	}
	watch(os.Getenv("KANBAN_PROJECT"), change, os.Getenv("KANBAN_MAIN_PANE"), "", true, run)
	return nil
}

// escalate hands change to its Main agent because it cannot go on without a human, for reason (its
// words joined by spaces), and tells stdout who received it. cwd is a checkout the Change's agent
// works in; the Project is the first of it and its git repository's checkouts that holds a Main
// record for change, else cwd's checkout.
func escalate(change string, reason []string, cwd string, stdout io.Writer, run herdr.Runner,
	detect func(string) bool, sourceFor func(string) work.Source, git func(string) herdr.Runner) error {
	checkout, proj, mainPane, err := owner(change, cwd, detect, sourceFor, git)
	if err != nil {
		return err
	}
	dir, user, src := cache.Dir(), cache.UserDir(), sourceFor(proj)
	progress := ""
	changes, _ := loader(dir, proj, src, git(proj))() // without Progress the prompt only leaves it out
	for _, c := range changes {
		if c.Name == change && c.Phase != work.Archived {
			progress = fmt.Sprintf(" (%d/%d tasks)", c.Done, c.Total)
		}
	}
	where := ""
	if filepath.Clean(checkout) != filepath.Clean(proj) {
		where = ", worktree " + checkout + " on branch " + change
	}
	agent := herdr.AgentName(change)
	text := fmt.Sprintf("%s needs a human%s: %s. Its agent %s waits in tab %s%s."+
		" 1. Read its open tasks in %s. 2. If you may do the step yourself, do it and tick its task; otherwise tell the user exactly what to do and wait for them."+
		` 3. Then tell its agent to continue: herdr agent prompt %s "<what changed>". Do not close its tab; when all tasks are done, the normal Handoff follows.`,
		change, progress, strings.Join(reason, " "), agent, change, where, filepath.Join(checkout, src.Rel(change), "tasks.md"), agent)
	_ = cache.WriteMark(user, proj, change, "escalation") // a lost marker only lets a Stall follow
	switch taken, queued := tellOrQueue(run, mainPane, "", text); {
	case taken:
		fmt.Fprintln(stdout, "Sent to the Main agent. End your turn.")
	case queued:
		fmt.Fprintln(stdout, queuedNote)
	default:
		fmt.Fprintln(stdout, "No Main agent took it; the Board and the sidebar show ⚑. End your turn.")
	}
	_ = refresh(dir, run, detect, sourceFor, git) // the sidebar shows the marker without waiting for a herdr event
	return nil
}

// owner returns the checkout at or above cwd that the agent of change works in, the Project of
// change and its Main pane: the first of the checkout and its git repository's checkouts that holds
// a Main record for change, else the checkout without one. It fails when change is not open there.
func owner(change, cwd string, detect func(string) bool, sourceFor func(string) work.Source, git func(string) herdr.Runner) (checkout, proj, mainPane string, err error) {
	checkout = project.Find(cwd, detect)
	if checkout == "" {
		return "", "", "", fmt.Errorf("no OpenSpec or Spec Kit project at or above %s", cwd)
	}
	proj = checkout
	for _, p := range checkouts(checkout, git(checkout)) {
		if pane, ok := cache.ReadMain(cache.UserDir(), p, change); ok {
			proj, mainPane = p, pane
			break
		}
	}
	open, err := sourceFor(proj).Open(proj)
	if err != nil {
		return "", "", "", err
	}
	if !slices.Contains(open, change) {
		return "", "", "", fmt.Errorf("%q is not an open change of %s", change, filepath.Base(proj))
	}
	return checkout, proj, mainPane, nil
}

// stage records that the agent of change, working in cwd, is in stage name: implement, review or
// fix. The Project is the one escalate tells.
func stage(change, name, cwd string, detect func(string) bool, sourceFor func(string) work.Source, git func(string) herdr.Runner) error {
	if name == "handoff" || !slices.Contains(work.Stages, name) {
		return fmt.Errorf("unknown stage %q: report implement, review or fix", name)
	}
	_, proj, _, err := owner(change, cwd, detect, sourceFor, git)
	if err != nil {
		return err
	}
	return cache.WriteStage(cache.UserDir(), proj, change, name)
}

// queuedNote is what a subcommand prints when it handed its prompt to a detached kanban tell.
const queuedNote = "Queued for the Main agent. End your turn."

// tellOrQueue submits text to the Main agent in pane main at once, or, while its input line is in
// use, hands it to a detached kanban tell, whose notification title is title.
func tellOrQueue(run herdr.Runner, main, title, text string) (taken, queued bool) {
	taken, waiting := start.TellNow(run, main, os.Getenv("HERDR_PANE_ID"), text)
	return taken, waiting && spawn("tell", main, title, text) == nil
}

// tellLater submits text to the Main agent in pane main once its input line is empty, else shows
// title as a herdr notification with text unless title is "".
func tellLater(main, title, text string, run herdr.Runner) {
	if !start.Tell(run, main, "", text) && title != "" {
		run("notification", "show", title, "--body", text)
	}
}

// checkouts returns checkout, then the other checkouts of its git repository, with their symlinks
// resolved like the Board's Project; a checkout that cannot be resolved is left out.
func checkouts(checkout string, git herdr.Runner) []string {
	var got []string
	for _, c := range append([]worktree.Checkout{{Path: checkout}}, worktree.List(git)...) {
		if p, err := filepath.EvalSymlinks(c.Path); err == nil {
			got = append(got, p)
		}
	}
	return got
}

// failures prints the recorded failures to stdout, oldest first: all of them, else those of cwd's
// Project, which is the first of cwd's checkout and its repository's other checkouts that has any.
func failures(all bool, cwd string, stdout io.Writer, detect func(string) bool, git func(string) herdr.Runner) error {
	log := cache.ReadFailures(cache.UserDir())
	if !all {
		checkout := project.Find(cwd, detect)
		if checkout == "" {
			return fmt.Errorf("no OpenSpec or Spec Kit project at or above %s", cwd)
		}
		var mine []cache.Failure
		for _, p := range checkouts(checkout, git(checkout)) {
			for _, f := range log {
				if f.Project == p {
					mine = append(mine, f)
				}
			}
			if mine != nil {
				break
			}
		}
		log = mine
	}
	if len(log) == 0 {
		fmt.Fprintln(stdout, "no failures")
	}
	for _, f := range log {
		fmt.Fprintf(stdout, "%s  %s  %s  %s\n  %s\n\n", f.Time.Local().Format("2006-01-02 15:04:05"), f.Step, f.Change, f.Project,
			strings.ReplaceAll(strings.TrimRight(f.Error, "\r\n"), "\n", "\n  "))
	}
	return nil
}

// marker returns what sets the attention marker of change of proj for a reason and then runs one
// sidebar pass: a Stall happens without a herdr event that would refresh the sidebar.
func marker(proj, change string, run herdr.Runner, detect func(string) bool, sourceFor func(string) work.Source, git func(string) herdr.Runner) func(why string) {
	return func(why string) {
		_ = cache.WriteMark(cache.UserDir(), proj, change, why) // a lost marker only hides the ⚑
		_ = refresh(cache.Dir(), run, detect, sourceFor, git)
	}
}

// refresh runs one sidebar pass, as kanban sync does, caching loads in dir. Its lock lives in
// cache.UserDir, which kanban sync, the watcher and kanban escalate share: a worker's pane has no
// $HERDR_PLUGIN_STATE_DIR, and an older pass must not report after a newer one. Without a user
// cache dir it locks in dir.
func refresh(dir string, run herdr.Runner, detect func(string) bool, sourceFor func(string) work.Source, git func(string) herdr.Runner) error {
	return sidebar.Coalesce(cmp.Or(cache.UserDir(), dir), func() error {
		return sidebar.Sync(run, detect, syncLoad(dir, sourceFor, git), syncWaiting(cache.UserDir(), git))
	})
}

// syncWaiting returns the Changes of proj whose attention marker in user still holds for herdr's
// agents (nil when agent list failed) and proj's Items, and the stages in user that hold for them.
// A Change's stage is looked up in proj, then in the other checkouts of its git repository, where
// the Board's Project records it for an agent in a worktree.
func syncWaiting(user string, git func(proj string) herdr.Runner) func(string, []start.Agent, []work.Item) (map[string]bool, map[string]work.Stage) {
	return func(proj string, agents []start.Agent, changes []work.Item) (map[string]bool, map[string]work.Stage) {
		marks, stages := cache.ReadMarks(user, proj), map[string]work.Stage{}
		for _, p := range checkouts(proj, git(proj)) {
			for change, s := range cache.ReadStages(user, p) {
				if _, ok := stages[change]; !ok {
					stages[change] = s
				}
			}
		}
		var in map[string]string // nil: only Handoff markers hold, stages are current
		needed := len(stages) > 0
		for _, why := range marks {
			needed = needed || why != "handoff"
		}
		if needed && agents != nil { // InProject runs git: only when a marker or a stage needs it
			in = start.InProject(agents, proj, git(proj))
		}
		return start.Waiting(marks, in, changes), start.Stages(stages, in, changes)
	}
}

// loader reads the Project's Changes and those worked on in its other checkouts, reusing cached
// planning state, and caches every successful load.
func loader(dir, proj string, src work.Source, git herdr.Runner) func() ([]work.Item, error) {
	return func() ([]work.Item, error) {
		known := map[string]work.Item{}
		for _, c := range cache.Read(dir, proj) { // re-read each time, so every refresh reuses the newest load
			if c.Phase != work.Archived { // an archived Change may share an open one's name
				known[c.Name] = c
			}
		}
		changes, err := src.Load(proj, worktree.List(git), known)
		if err == nil {
			_ = cache.Write(dir, proj, changes) // cache problems never break the Board
		}
		return changes, err
	}
}

// syncLoad loads a Project for the sidebar through the Board's loader and its Source, so every sync
// warms the Board's cache.
func syncLoad(dir string, sourceFor func(proj string) work.Source, git func(proj string) herdr.Runner) func(string) ([]work.Item, error) {
	return func(proj string) ([]work.Item, error) { return loader(dir, proj, sourceFor(proj), git(proj))() }
}

// sources returns detect, which accepts a dir any Source recognises, and sourceFor, which picks
// proj's Source: Spec Kit when it recognises proj and cfg prefers it or OpenSpec does not, else OpenSpec.
func sources(cfg config.Config) (detect func(dir string) bool, sourceFor func(proj string) work.Source) {
	op, sk := openspec.New(openspecCLI), speckit.New(gitCLI, cfg.Base, func(p string) map[string]string { return cache.ReadBases(cache.UserDir(), p) })
	detect = func(dir string) bool { return op.Detect(dir) || sk.Detect(dir) }
	sourceFor = func(proj string) work.Source {
		if sk.Detect(proj) && (cfg.Source == "speckit" || !op.Detect(proj)) {
			return sk
		}
		return op
	}
	return detect, sourceFor
}

// layered is sources for callers that find their Project first: detect does not depend on the
// config, and sourceFor picks each Project's Source with its settings layered from the configs in dir.
func layered(dir string) (detect func(dir string) bool, sourceFor func(proj string) work.Source) {
	detect, _ = sources(config.Default())
	return detect, func(proj string) work.Source {
		cfg, _ := config.LoadFor(dir, proj) // the Board and kanban start show a broken config
		_, sourceFor := sources(cfg)
		return sourceFor(proj)
	}
}

// openspecCLI runs the openspec CLI inside proj.
func openspecCLI(proj string) herdr.Runner {
	return func(args ...string) ([]byte, error) { return herdr.Run("openspec", proj, args...) }
}

// gitCLI runs git inside proj.
func gitCLI(proj string) herdr.Runner {
	return func(args ...string) ([]byte, error) { return herdr.Run("git", proj, args...) }
}
