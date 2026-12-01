package start

import (
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zeotyn/spec-kanban/internal/work"
)

func TestCoordinatorPrompt(t *testing.T) {
	got := CoordinatorPrompt("/opt/kanban/bin/kanban", 1, "/wt/wave-1", "main", []string{"f5-bar", "c4-foo"}, src)
	for _, want := range []string{
		"wave 1", "branch wave-1", "worktree /wt/wave-1", "base main",
		"f5-bar (/wt/wave-1/openspec/changes/f5-bar/proposal.md)", "c4-foo (/wt/wave-1/openspec/changes/c4-foo/proposal.md)",
		"/opt/kanban/bin/kanban wave start 1 <change>", `/opt/kanban/bin/kanban wave drop 1 <change> "<why>"`,
		`/opt/kanban/bin/kanban wave escalate 1 "<what you need>"`, "/opt/kanban/bin/kanban wave finish 1",
		"merged into wave-1", "right away", "resolve every conflict yourself", "run the Project's tests", "/opsx:archive <change>",
		"never with --force", "keep its branch", "3. Drop a member you cannot make work, giving the reason with the drop command", "only when you cannot decide",
		"archived on wave-1 or dropped, then end your turn; your pane closes after that",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "final report") {
		t.Errorf("prompt asks for a report nobody reads once the pane closes:\n%s", got)
	}
	if strings.Contains(got, "\n") {
		t.Errorf("prompt spans lines:\n%s", got)
	}
	if q := CoordinatorPrompt("/my apps/kanban", 2, "/wt", "main", []string{"a", "b"}, src); !strings.Contains(q, `'/my apps/kanban' wave finish 2`) {
		t.Errorf("binary with a space is not quoted:\n%s", q)
	}
}

func TestWave(t *testing.T) {
	items := []work.Item{{Name: "f5-bar", Phase: work.Ready}, {Name: "c4-foo", Phase: work.Ready}, {Name: "m9-x", Phase: work.InProgress}}
	members := []string{"f5-bar", "c4-foo"}
	create := "worktree create --cwd " + proj + " --branch wave-1 --base main --label wave-1 --no-focus"
	path := "/Users/U758014/.herdr/worktrees/spec-kanban/m1-board-view" // worktree-create.json
	coord := "agent start wave-1 --kind claude --pane w3:p1 --timeout 60000"
	text := CoordinatorPrompt("/opt/kanban", 1, path, "main", members, src)
	committed := map[string]string{"cat-file -e main:openspec/changes/f5-bar": "", "cat-file -e main:openspec/changes/c4-foo": ""}
	t.Run("started", func(t *testing.T) {
		h := &fakeHerdr{t: t, out: map[string]string{"worktree create": "worktree-create.json"}}
		var recorded string
		pane, tab, got, err := PrepareWave(proj, 1, members, items, "", false, h.run, src, gitWith(committed, proj, "main").run,
			func(pane, path, base string) error {
				recorded = pane + " " + path + " " + base + " after " + h.calls[len(h.calls)-1]
				return nil
			})
		if err != nil || pane != "w3:p1" || tab != "w3:t1" || got != path {
			t.Fatalf("got %q %q %q %v", pane, tab, got, err)
		}
		if want := []string{create}; !reflect.DeepEqual(h.calls, want) {
			t.Errorf("prepared with herdr calls %q, want %q", h.calls, want)
		}
		if want := "w3:p1 " + path + " main after " + create; recorded != want {
			t.Errorf("recorded %q, want %q: before the coordinator can run kanban wave", recorded, want)
		}
		h.calls = nil
		if err := LaunchWave(1, path, "main", members, "claude", "/opt/kanban", pane, tab, h.run, src, func() { t.Error("forgot") }); err != nil {
			t.Fatal(err)
		}
		want := []string{`pane run w3:p1  echo kanban-rea""dy-n`, "pane wait-output w3:p1 --match kanban-ready-n --timeout 2000",
			coord, "agent prompt wave-1 " + text, "agent get wave-1", "pane read w3:p1 --source visible --format ansi", "tab focus w3:t1"}
		if !reflect.DeepEqual(h.calls, want) {
			t.Errorf("herdr calls\n got %q\nwant %q", h.calls, want)
		}
	})
	t.Run("member not in Ready", func(t *testing.T) {
		h := &fakeHerdr{t: t}
		_, _, _, err := PrepareWave(proj, 1, []string{"f5-bar", "m9-x"}, items, "", false, h.run, src, gitWith(committed, proj, "main").run,
			func(string, string, string) error { t.Error("recorded"); return nil })
		if err == nil || err.Error() != "m9-x is not in Ready" || len(h.calls) != 0 {
			t.Errorf("got %v, calls %q", err, h.calls)
		}
	})
	t.Run("member not open", func(t *testing.T) {
		_, _, _, err := PrepareWave(proj, 1, []string{"f5-bar", "gone"}, items, "", false, (&fakeHerdr{t: t}).run, src, gitWith(committed, proj, "main").run,
			func(string, string, string) error { return nil })
		if err == nil || err.Error() != `"gone" is not an open change of `+filepath.Base(proj) {
			t.Errorf("got %v", err)
		}
	})
	t.Run("worktree fails", func(t *testing.T) {
		h := &fakeHerdr{t: t, fail: map[string]error{"worktree create": errors.New("branch exists")}}
		_, _, _, err := PrepareWave(proj, 1, members, items, "", false, h.run, src, gitWith(committed, proj, "main").run,
			func(string, string, string) error { t.Error("recorded"); return nil })
		if err == nil || err.Error() != "worktree create: branch exists" {
			t.Errorf("got %v", err)
		}
	})
	t.Run("coordinator fails: record forgotten", func(t *testing.T) {
		h := &fakeHerdr{t: t, out: map[string]string{"pane read": "pane-read.txt"}, fail: map[string]error{"agent start": errors.New("timeout")}}
		forgot := false
		err := LaunchWave(1, path, "main", members, "claude", "/opt/kanban", "w3:p1", "w3:t1", h.run, src, func() { forgot = true })
		if err == nil || !strings.Contains(err.Error(), `claude did not become ready in tab "wave-1"`) || !forgot || slices.Contains(h.calls, "tab focus w3:t1") {
			t.Errorf("got %v, forgot %v, calls %q", err, forgot, h.calls)
		}
	})
	t.Run("member not on the base", func(t *testing.T) {
		h := &fakeHerdr{t: t}
		_, _, _, err := PrepareWave(proj, 1, members, items, "", false, h.run, src, gitWith(map[string]string{"cat-file -e main:openspec/changes/f5-bar": ""}, proj, "main").run,
			func(string, string, string) error { t.Error("recorded"); return nil })
		if err == nil || err.Error() != `c4-foo is not on main: commit it there, set base, or set "commit": true` || len(h.calls) != 0 {
			t.Errorf("got %v, calls %q", err, h.calls)
		}
	})
	t.Run("commit on: each member committed before the branch", func(t *testing.T) {
		out := map[string]string{"branch --show-current": "main\n"}
		for _, m := range members {
			rel := "openspec/changes/" + m
			out["status --porcelain -- "+rel] = "?? " + rel + "/\n"
			out["add -- "+rel] = ""
			out["commit -m docs: plan "+m+" -- "+rel] = ""
		}
		for k, v := range committed {
			out[k] = v
		}
		g := gitWith(out, proj, "main")
		h := &fakeHerdr{t: t, out: map[string]string{"worktree create": "worktree-create.json"}}
		_, _, _, err := PrepareWave(proj, 1, members, items, "", true, h.run, src, g.run,
			func(string, string, string) error { return nil })
		if err != nil {
			t.Fatal(err)
		}
		var commits []string
		for _, c := range g.calls {
			if strings.HasPrefix(c, "commit ") {
				commits = append(commits, c)
			}
		}
		if want := []string{"commit -m docs: plan f5-bar -- openspec/changes/f5-bar", "commit -m docs: plan c4-foo -- openspec/changes/c4-foo"}; !reflect.DeepEqual(commits, want) {
			t.Errorf("commits %q, want %q", commits, want)
		}
	})
	t.Run("commit on: a member with its own branch is not committed", func(t *testing.T) {
		out := map[string]string{"branch --show-current": "main\n", "rev-parse --verify --quiet refs/heads/f5-bar": "1234\n",
			"status --porcelain -- openspec/changes/c4-foo": ""}
		for k, v := range committed {
			out[k] = v
		}
		g := gitWith(out, proj, "main")
		h := &fakeHerdr{t: t, out: map[string]string{"worktree create": "worktree-create.json"}}
		if _, _, _, err := PrepareWave(proj, 1, members, items, "", true, h.run, src, g.run,
			func(string, string, string) error { return nil }); err != nil {
			t.Fatal(err)
		}
		for _, c := range g.calls {
			if strings.Contains(c, "openspec/changes/f5-bar") && !strings.HasPrefix(c, "cat-file") {
				t.Errorf("f5-bar has its own branch, but git ran %q", c)
			}
		}
	})
	t.Run("commit fails: no branch", func(t *testing.T) {
		out := map[string]string{"branch --show-current": "main\n", "status --porcelain -- openspec/changes/f5-bar": "?? x\n", "add -- openspec/changes/f5-bar": ""}
		h := &fakeHerdr{t: t}
		_, _, _, err := PrepareWave(proj, 1, members, items, "", true, h.run, src, gitWith(out, proj, "main").run,
			func(string, string, string) error { t.Error("recorded"); return nil })
		if err == nil || err.Error() != "exit status 1" || len(h.calls) != 0 {
			t.Errorf("got %v, calls %q", err, h.calls)
		}
	})
	t.Run("record fails", func(t *testing.T) {
		h := &fakeHerdr{t: t, out: map[string]string{"worktree create": "worktree-create.json"}}
		_, _, _, err := PrepareWave(proj, 1, members, items, "", false, h.run, src, gitWith(committed, proj, "main").run,
			func(string, string, string) error { return errors.New("disk full") })
		if err == nil || err.Error() != "record wave 1: disk full" || len(h.calls) != 1 {
			t.Errorf("got %v, calls %q", err, h.calls)
		}
	})
}
