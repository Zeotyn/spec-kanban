package sidebar

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/zeotyn/spec-kanban/internal/herdr"
	"github.com/zeotyn/spec-kanban/internal/project"
	"github.com/zeotyn/spec-kanban/internal/start"
	"github.com/zeotyn/spec-kanban/internal/work"
)

// maxLoads bounds concurrent Project loads; with cold caches each may start 8 openspec processes.
const maxLoads = 4

// Sync runs one pass: it reports the summary of every herdr workspace's Project, clears it for
// workspaces without one and leaves workspaces alone whose Project fails to load. It returns
// herdr's error when it cannot list workspaces or panes, else the joined load and report errors.
// detect accepts a Project directory (a Source's Detect). waiting returns the Changes of a loaded
// Project that wait for the user and the stages that hold, given herdr's agents from one agent list
// per pass (nil when that failed).
func Sync(run herdr.Runner, detect func(dir string) bool, load func(project string) ([]work.Item, error),
	waiting func(project string, agents []start.Agent, changes []work.Item) (map[string]bool, map[string]work.Stage)) error {
	var workspaces struct {
		Result struct {
			Workspaces []struct {
				ID string `json:"workspace_id"`
			} `json:"workspaces"`
		} `json:"result"`
	}
	var panes struct {
		Result struct {
			Panes []struct {
				Workspace     string `json:"workspace_id"`
				Cwd           string `json:"cwd"`
				ForegroundCwd string `json:"foreground_cwd"`
				Focused       bool   `json:"focused"`
			} `json:"panes"`
		} `json:"result"`
	}
	for _, l := range []struct {
		args []string
		v    any
	}{{[]string{"workspace", "list"}, &workspaces}, {[]string{"pane", "list"}, &panes}} {
		out, err := run(l.args...)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(out, l.v); err != nil {
			return fmt.Errorf("herdr %s %s: %w", l.args[0], l.args[1], err)
		}
	}

	agents, _ := start.Agents(run) // without them only Handoff markers count

	shown := map[string]string{} // workspace → Project
	for _, p := range panes.Result.Panes {
		dir := p.ForegroundCwd
		if dir == "" {
			dir = p.Cwd
		}
		if proj := project.Find(dir, detect); proj != "" && (shown[p.Workspace] == "" || p.Focused) {
			shown[p.Workspace] = proj
		}
	}

	type result struct {
		changes []work.Item
		waiting map[string]bool
		stages  map[string]work.Stage
		err     error
	}
	results := map[string]*result{}
	var wg sync.WaitGroup
	slots := make(chan struct{}, maxLoads)
	for _, proj := range shown {
		if results[proj] != nil {
			continue
		}
		r := &result{}
		results[proj] = r
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if r.changes, r.err = load(proj); r.err == nil {
				r.waiting, r.stages = waiting(proj, agents, r.changes)
			}
		}()
	}
	wg.Wait()

	var errs []error
	for proj, r := range results {
		if r.err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", proj, r.err))
		}
	}
	for _, w := range workspaces.Result.Workspaces {
		args := []string{"workspace", "report-metadata", w.ID, "--source", "spec-kanban"}
		if proj := shown[w.ID]; proj == "" {
			args = append(args, "--clear-token", "kanban_change", "--clear-token", "kanban_stage", "--clear-token", "kanban")
		} else if r := results[proj]; r.err != nil {
			continue // keep the last summary through a transient failure
		} else {
			change, phases := Summary(r.changes, r.waiting)
			args = append(args, token("kanban_change", change)...)
			args = append(append(args, token("kanban_stage", Stage(r.changes, r.stages))...), "--token", "kanban="+phases)
		}
		if _, err := run(args...); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// token returns the arguments that report value as token, or clear it when value is "".
func token(name, value string) []string {
	if value == "" {
		return []string{"--clear-token", name}
	}
	return []string{"--token", name + "=" + value}
}
