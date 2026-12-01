package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/zeotyn/spec-kanban/internal/board"
	"github.com/zeotyn/spec-kanban/internal/cache"
	"github.com/zeotyn/spec-kanban/internal/config"
	"github.com/zeotyn/spec-kanban/internal/herdr"
	"github.com/zeotyn/spec-kanban/internal/source/speckit"
	"github.com/zeotyn/spec-kanban/internal/start"
	"github.com/zeotyn/spec-kanban/internal/work"
	"github.com/zeotyn/spec-kanban/internal/worktree"
)

// prepareWave runs the Board's part of a wave of changes of proj with cfg, whose Board was opened
// from mainPane: the checks, the plan commits, the worktree and the record. It returns the wave's
// number and the coordinator's tab for wave-launch.
func prepareWave(proj, mainPane string, changes []string, cfg config.Config, run herdr.Runner, src work.Source, g herdr.Runner) (n int, tab string, err error) {
	user := cache.UserDir()
	items, err := loader(cache.Dir(), proj, src, g)() // fresh: a Card may have left Ready since it was marked
	if err != nil {
		return 0, "", err
	}
	branches, _ := g("for-each-ref", "--format=%(refname:lstrip=2)", "refs/heads/wave-*") // none read: the records still count
	n = cache.NextWave(cache.ReadWaves(user, proj), strings.Fields(string(branches)))
	w := cache.Wave{Project: proj, Number: n, Branch: fmt.Sprintf("wave-%d", n), Main: mainPane, State: cache.Dir(), Members: changes}
	_, tab, _, err = start.PrepareWave(proj, n, changes, items, cfg.Base, cfg.Commit, run, src, g, func(pane, path, base string) error {
		w.Coordinator, w.Path, w.Base = pane, path, base
		return cache.WriteWave(user, w)
	})
	return n, tab, err
}

// waveLaunch launches the coordinator of wave n of $KANBAN_PROJECT, prepared by the Board, in tab
// and watches it until its Handoff; it reports a failure with fail.
func waveLaunch(n int, tab string, run herdr.Runner, sourceFor func(string) work.Source) error {
	proj, user := os.Getenv("KANBAN_PROJECT"), cache.UserDir()
	w, ok := waveOf(user, n, proj)
	err, members := fmt.Errorf("unknown wave %d", n), fmt.Sprintf("wave-%d", n)
	if ok {
		err, members = launchCoordinator(w, tab, run, sourceFor(proj)), strings.Join(w.Members, " ")
	}
	if err != nil {
		fail(run, "wave", proj, members, err)
		return err
	}
	start.WatchCoordinator(herdr.AgentName(w.Branch), w.Main, fmt.Sprintf("spec-kanban: wave %d finished", n), coordinatorFinish(user, n, proj), run)
	if w, ok := waveOf(user, n, proj); ok && w.Watcher == os.Getpid() { // a reused pid must not pass for this watcher
		w.Watcher = 0
		_ = cache.WriteWave(user, w)
	}
	return nil
}

// waveOf returns wave n of proj recorded in the user cache dir user.
func waveOf(user string, n int, proj string) (cache.Wave, bool) {
	waves := cache.ReadWaves(user, proj)
	if i := slices.IndexFunc(waves, func(w cache.Wave) bool { return w.Number == n }); i >= 0 {
		return waves[i], true
	}
	return cache.Wave{}, false
}

// launchCoordinator records this process as the watcher of wave w, before its coordinator can run
// kanban wave finish, and launches the coordinator in tab.
func launchCoordinator(w cache.Wave, tab string, run herdr.Runner, src work.Source) error {
	user := cache.UserDir()
	w.Watcher = os.Getpid()
	if err := cache.WriteWave(user, w); err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		cache.RemoveWave(user, w)
		return err
	}
	cfg, _ := config.LoadFor(config.Dir(run), w.Project) // a broken config was already shown by the Board
	return start.LaunchWave(w.Number, w.Path, w.Base, w.Members, start.Kind(cfg.Agent, w.Main, run), self, w.Coordinator, tab, run, src,
		func() { cache.RemoveWave(user, w) })
}

// wave runs kanban wave <command> <N> …, which a wave's coordinator runs in cwd: start, drop,
// escalate or finish. It tells stdout what happened.
func wave(args []string, cwd string, stdout io.Writer, run herdr.Runner, sourceFor func(string) work.Source, git func(string) herdr.Runner) error {
	if len(args) < 2 {
		return fmt.Errorf("wave needs a command and a wave number")
	}
	n, err := strconv.Atoi(args[1])
	if err != nil {
		return fmt.Errorf("wave number %q is not a number", args[1])
	}
	cmd, rest, user := args[0], args[2:], cache.UserDir()
	if !slices.Contains([]string{"start", "drop", "escalate", "finish"}, cmd) {
		return fmt.Errorf("unknown wave command %q", cmd)
	}
	w, ok := cache.FindWave(user, n, cwd)
	switch {
	case !ok:
		return fmt.Errorf("unknown wave %d", n)
	case w.Finished:
		return fmt.Errorf("wave %d is finished", n)
	}
	member := func() (string, error) {
		if len(rest) != 1 && (cmd != "drop" || len(rest) == 0) {
			return "", fmt.Errorf("wave %s needs a wave number and a change name", cmd)
		}
		if !slices.Contains(w.Members, rest[0]) {
			return "", fmt.Errorf("%s is not a member of wave %d", rest[0], n)
		}
		return rest[0], nil
	}
	switch cmd {
	case "start":
		change, err := member()
		if err != nil {
			return err
		}
		if slices.Contains(w.Dropped, change) {
			return fmt.Errorf("%s was dropped from wave %d", change, n)
		}
		return startMember(w, change, stdout, run, sourceFor(w.Project), git(w.Project))
	case "drop":
		change, err := member()
		if err != nil {
			return err
		}
		why, dropped := strings.TrimSpace(strings.Join(rest[1:], " ")), slices.Contains(w.Dropped, change)
		if !dropped {
			w.Dropped = append(w.Dropped, change)
		}
		if why != "" { // dropping again without a reason keeps the old one
			if w.Reasons == nil {
				w.Reasons = map[string]string{}
			}
			w.Reasons[change] = why
		}
		if !dropped || why != "" {
			if err := cache.WriteWave(user, w); err != nil {
				return err
			}
		}
		fmt.Fprintln(stdout, "dropped", change)
		return nil
	case "escalate":
		reason := strings.TrimSpace(strings.Join(rest, " "))
		if reason == "" {
			return fmt.Errorf("wave escalate needs a wave number and a reason")
		}
		coord := herdr.AgentName(w.Branch)
		text := fmt.Sprintf("Wave %d needs a human: %s. Its coordinator %s waits in tab %s, worktree %s on branch %s."+
			` Answer it with herdr agent prompt %s "<answer>", or tell the user exactly what to do.`, n, reason, coord, w.Branch, w.Path, w.Branch, coord)
		tell(run, w.Main, text, fmt.Sprintf("spec-kanban: wave %d needs you", n), " End your turn.", stdout)
		return nil
	}
	src := sourceFor(w.Path) // finish
	var pending []string
	for _, m := range w.Members {
		if !slices.Contains(w.Dropped, m) && !src.ArchivedIn(w.Path, m) {
			pending = append(pending, m)
		}
	}
	if len(pending) > 0 {
		return fmt.Errorf("wave %d is not done: %s is neither archived on %s nor dropped", n, strings.Join(pending, ", "), w.Branch)
	}
	watched := w.Watcher != 0 && syscall.Kill(w.Watcher, 0) == nil // gone when herdr or the machine restarted
	w.Finished, w.HandedOff = true, !watched
	if err := cache.WriteWave(user, w); err != nil {
		return err
	}
	if watched {
		fmt.Fprintf(stdout, "Wave %d is finished. End your turn: your pane closes and the Main agent gets the Handoff.\n", n)
		return nil
	}
	tell(run, w.Main, finishText(w, true), fmt.Sprintf("spec-kanban: wave %d finished", n), "", stdout)
	return nil
}

// finishText is the finish prompt of wave w, whose members are archived on its branch unless
// dropped. closing asks the Main agent to close the coordinator's pane first, as no watcher does.
func finishText(w cache.Wave, closing bool) string {
	var archived, dropped []string
	for _, m := range w.Members {
		switch {
		case !slices.Contains(w.Dropped, m):
			archived = append(archived, m)
		case w.Reasons[m] != "":
			dropped = append(dropped, m+" ("+w.Reasons[m]+")")
		default:
			dropped = append(dropped, m)
		}
	}
	steps := []string{"Review branch " + w.Branch + " in its worktree " + w.Path + ".", "Merge it into " + w.Base + "."}
	if closing {
		steps = append(steps, "Close the coordinator's pane with herdr pane close "+w.Coordinator+".")
	}
	steps = append(steps, "Remove the worktree with git worktree remove "+w.Path+", never with --force, and keep the branch.",
		"If the merge or the removal does not go through cleanly, stop and tell the user.")
	text := fmt.Sprintf("Wave %d is finished: archived on %s: %s; dropped: %s.", w.Number, w.Branch, list(archived), list(dropped))
	for i, s := range steps {
		text += fmt.Sprintf(" %d. %s", i+1, s)
	}
	return text
}

// coordinatorFinish is WatchCoordinator's finish for wave n of proj in the user cache dir user: the
// finish prompt once the wave is finished, recording the Handoff before it goes out; "" once it went
// out, or when the record is gone.
func coordinatorFinish(user string, n int, proj string) func() (string, bool) {
	return func() (string, bool) {
		w, ok := waveOf(user, n, proj)
		switch {
		case !ok || w.HandedOff:
			return "", true
		case !w.Finished:
			return "", false
		}
		w.HandedOff = true
		_ = cache.WriteWave(user, w) // only wave finish could send it again, and it refuses a finished wave
		return finishText(w, false), true
	}
}

// list joins names with commas, "none" when there are none.
func list(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

// tell submits text to the Main agent in pane main, queues it while the agent's input line is in
// use, else shows it as a herdr notification titled title, and tells stdout which, followed by after.
func tell(run herdr.Runner, main, text, title, after string, stdout io.Writer) {
	taken, queued := tellOrQueue(run, main, title, text)
	if taken {
		fmt.Fprintln(stdout, "Sent to the Main agent."+after)
		return
	}
	if queued {
		fmt.Fprintln(stdout, queuedNote)
		return
	}
	run("notification", "show", title, "--body", text)
	fmt.Fprintln(stdout, "No Main agent took it; herdr shows a notification."+after)
}

// startMember starts change as a member of wave w: as a Start from the Board, but in a worktree
// branched off the wave, without focus, with the coordinator as its Main pane and a prompt that
// forbids archiving. The agent is launched and watched detached, so the coordinator goes on.
func startMember(w cache.Wave, change string, stdout io.Writer, run herdr.Runner, src work.Source, git herdr.Runner) error {
	cfg, warn := config.LoadFor(config.Dir(run), w.Project)
	if warn != nil {
		fmt.Fprintln(os.Stderr, "kanban:", warn)
	}
	pane, _, err := start.PrepareUnfocused(w.Project, change, start.Worktree{On: true, Base: w.Branch, Record: recordBase(w.Project)}, run, src, git)
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	kind := start.Kind(cfg.Agent, w.Coordinator, run)
	prompt := boardPrompt(cfg, src, w.Project, change, kind, self, nil) +
		fmt.Sprintf(" Do not archive %s: the coordinator of wave %d merges and archives it.", change, w.Number)
	if err := spawn("wave-member", w.Project, strconv.Itoa(w.Number), change, pane, kind, prompt); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "started", change)
	return nil
}

// waveMember launches the agent of member change of wave n of proj in pane without focus, reports a
// failure with fail, and watches it as the Board's watcher would, with the coordinator
// as its Main pane and the wave branch as its base.
func waveMember(proj string, n int, change, pane, kind, prompt string, run herdr.Runner) error {
	w, ok := waveOf(cache.UserDir(), n, proj) // exact: proj is the wave's Project
	err := fmt.Errorf("unknown wave %d", n)
	if ok {
		reportable(w.Project, change, w.Coordinator)
		err = start.LaunchUnfocused(change, kind, prompt, pane, run)
	}
	if err != nil {
		fail(run, "start", proj, change, err)
		return err
	}
	if w.State != "" { // the coordinator's pane has no $HERDR_PLUGIN_STATE_DIR; the Board reads sessions there
		os.Setenv("HERDR_PLUGIN_STATE_DIR", w.State)
	}
	watch(w.Project, change, w.Coordinator, w.Branch, false, run)
	return nil
}

// waveMain runs the wave commands of main with args.
func waveMain(cmd string, args []string) error {
	_, sourceFor := layered(config.Dir(herdr.Exec))
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	switch cmd {
	case "wave-launch":
		if len(args) != 2 {
			return usageError("wave-launch needs a wave number and a tab")
		}
		n, err := strconv.Atoi(args[0])
		if err != nil {
			return usageError("wave-launch needs a wave number and a tab")
		}
		return waveLaunch(n, args[1], herdr.Exec, sourceFor)
	case "wave-member":
		if len(args) != 6 {
			return usageError("wave-member needs a project, a wave number, a change name, a pane, an agent kind and a prompt")
		}
		n, err := strconv.Atoi(args[1])
		if err != nil {
			return usageError("wave-member needs a wave number")
		}
		return waveMember(args[0], n, args[2], args[3], args[4], args[5], herdr.Exec)
	}
	if len(args) < 2 || args[0] == "escalate" && strings.TrimSpace(strings.Join(args[2:], "")) == "" {
		return usageError("wave needs start|drop|escalate|finish, a wave number and a change name or reason")
	}
	return wave(args, cwd, os.Stdout, herdr.Exec, sourceFor, gitCLI)
}

// usageError prints msg and the usage to stderr and exits 2, as main does for other commands.
func usageError(msg string) error {
	fmt.Fprintf(os.Stderr, "kanban: %s\n\n%s", msg, usage)
	os.Exit(2)
	return nil
}

// boardWave is what the Board of proj needs for waves: the size, why none can start, the badges
// from the wave records, and the detached wave start.
func boardWave(cfg config.Config, src work.Source, proj string) board.Wave {
	blocked := ""
	if _, ok := src.(*speckit.Source); ok {
		blocked = "waves need OpenSpec"
	} else if !cfg.Worktree {
		blocked = "waves need worktree on"
	}
	return board.Wave{Size: cfg.Wave(), Blocked: blocked,
		Of:   func() map[string]int { return cache.Badges(cache.ReadWaves(cache.UserDir(), proj)) },
		Base: sync.OnceValue(func() string { return worktree.Base(cfg.Base, gitCLI(proj)) }),
		Start: func(changes []string) error {
			n, tab, err := prepareWave(proj, os.Getenv("KANBAN_MAIN_PANE"), changes, cfg, herdr.Exec, src, gitCLI(proj))
			if err == nil {
				if err = spawn("wave-launch", strconv.Itoa(n), tab); err != nil {
					cache.RemoveWave(cache.UserDir(), cache.Wave{Project: proj, Number: n})
				}
			}
			return shown("wave", proj, strings.Join(changes, " "), err)
		},
	}
}
