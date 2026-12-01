package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zeotyn/spec-kanban/internal/cache"
	"github.com/zeotyn/spec-kanban/internal/config"
	"github.com/zeotyn/spec-kanban/internal/herdr"
	"github.com/zeotyn/spec-kanban/internal/source/openspec"
	"github.com/zeotyn/spec-kanban/internal/source/speckit"
	"github.com/zeotyn/spec-kanban/internal/start"
	"github.com/zeotyn/spec-kanban/internal/work"
)

func TestOpen(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	proj := filepath.Join(root, "proj")
	if err := os.MkdirAll(filepath.Join(proj, "openspec/changes"), 0o755); err != nil {
		t.Fatal(err)
	}
	base := []string{"plugin", "pane", "open", "--plugin", "spec-kanban", "--entrypoint", "board", "--focus"}
	withProject := append(append([]string{}, base...), "--cwd", proj, "--env", "KANBAN_PROJECT="+proj)

	tests := []struct {
		name, context string
		want          []string
	}{
		{"focused pane in project", `{"focused_pane_cwd":"` + proj + `/openspec","workspace_cwd":"` + root + `"}`, withProject},
		{"workspace cwd fallback", `{"workspace_cwd":"` + proj + `"}`, withProject},
		{"no project", `{"focused_pane_cwd":"` + root + `"}`, base},
		{"no context", ``, base},
		{"focused pane", `{"focused_pane_id":"w2:p1J","focused_pane_cwd":"` + root + `"}`, append(append([]string{}, base...), "--env", "KANBAN_MAIN_PANE=w2:p1J")},
		{"focused pane in project", `{"focused_pane_id":"w2:p1J","focused_pane_cwd":"` + proj + `"}`, append(append([]string{}, withProject...), "--env", "KANBAN_MAIN_PANE=w2:p1J")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			run := func(args ...string) ([]byte, error) { got = args; return nil, nil }
			if err := open(tt.context, run, openspec.New(nil).Detect); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("herdr args\n got %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestOpenHerdrError(t *testing.T) {
	run := func(args ...string) ([]byte, error) { return nil, errors.New("ui_busy") }
	err := open(`{}`, run, openspec.New(nil).Detect)
	if err == nil || !strings.Contains(err.Error(), "ui_busy") {
		t.Fatalf("want herdr error, got %v", err)
	}
}

func TestLoader(t *testing.T) {
	proj, dir := t.TempDir(), filepath.Join(t.TempDir(), "cache")
	if err := os.MkdirAll(filepath.Join(proj, "openspec/changes/a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, "openspec/changes/a/proposal.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var (
		mu    sync.Mutex
		calls []string
	)
	fail := false
	run := func(args ...string) ([]byte, error) {
		mu.Lock()
		calls = append(calls, strings.Join(args, " "))
		mu.Unlock()
		if fail {
			return nil, errors.New("boom")
		}
		if args[0] == "list" {
			return []byte(`{"changes":[{"name":"a","totalTasks":2,"lastModified":"2026-10-28T10:00:00Z"}]}`), nil
		}
		return []byte(`{"isPlanningComplete":true,"artifacts":[{"id":"proposal","status":"done"}]}`), nil
	}
	load := loader(dir, proj, openspec.New(func(string) herdr.Runner { return run }), noGit)

	if _, err := load(); err != nil || len(cache.Read(dir, proj)) != 1 {
		t.Fatalf("first load must succeed and write the cache: %v, %v", err, cache.Read(dir, proj))
	}
	calls = nil
	if _, err := load(); err != nil || !reflect.DeepEqual(sorted(calls), []string{"--version", "list --json"}) {
		t.Errorf("second load must reuse the cache and call only version and list, got %q, %v", calls, err)
	}
	before, _ := os.ReadFile(filepath.Join(dir, mustOnly(t, dir)))
	fail = true
	if _, err := load(); err == nil {
		t.Fatal("want the openspec error")
	}
	if after, _ := os.ReadFile(filepath.Join(dir, mustOnly(t, dir))); string(after) != string(before) {
		t.Error("a failed load must leave the cache unchanged")
	}
}

func TestLoaderUnwritableCache(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	run := func(...string) ([]byte, error) {
		return []byte(`{"changes":[{"name":"a","completedTasks":1,"totalTasks":2}]}`), nil
	}
	if changes, err := loader(dir, t.TempDir(), openspec.New(func(string) herdr.Runner { return run }), noGit)(); err != nil || len(changes) != 1 {
		t.Errorf("an unwritable cache must not break loading: %v, %v", changes, err)
	}
}

// mustOnly returns the single file name in dir.
func mustOnly(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("want exactly one cache file in %s: %v %v", dir, entries, err)
	}
	return entries[0].Name()
}

// noGit fails like git outside a repository.
func noGit(...string) ([]byte, error) { return nil, errors.New("fatal: not a git repository") }

func sorted(s []string) []string { return slices.Sorted(slices.Values(s)) }

func TestSyncLoadWritesBoardCache(t *testing.T) {
	proj, dir := t.TempDir(), t.TempDir()
	var ranIn string
	cli := func(p string) herdr.Runner {
		ranIn = p
		return func(...string) ([]byte, error) {
			return []byte(`{"changes":[{"name":"a","completedTasks":1,"totalTasks":2}]}`), nil
		}
	}
	changes, err := syncLoad(dir, func(string) work.Source { return openspec.New(cli) }, func(string) herdr.Runner { return noGit })(proj)
	if err != nil || len(changes) != 1 || ranIn != proj {
		t.Fatalf("want one Change read in %s, got %v, %v (ran in %q)", proj, changes, err, ranIn)
	}
	if got := cache.Read(dir, proj); !reflect.DeepEqual(got, changes) {
		t.Errorf("the Board's cache must hold the sync's load\n got %v\nwant %v", got, changes)
	}
}

// noPane keeps the pane calls of Launch and Resume, the probe of the prompt, the read for an error
// and the read of the input box, from run: internal/start tests them.
func noPane(run herdr.Runner) herdr.Runner {
	return func(args ...string) ([]byte, error) {
		if args[0] == "pane" {
			return nil, nil
		}
		return run(args...)
	}
}

func TestLaunchNotifiesOnFailure(t *testing.T) {
	user := userDir(t)
	t.Setenv("KANBAN_PROJECT", "/x/proj") // a failed Launch is not watched
	var calls [][]string
	run := func(args ...string) ([]byte, error) {
		calls = append(calls, args)
		if args[0] == "agent" && args[1] == "start" {
			return nil, errors.New("timeout")
		}
		return nil, nil
	}
	err := launch("m1-board-view", "w2:p1J", "w2:tG", "codex", "/opsx-apply m1-board-view", noPane(run))
	if err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("want the Launch error, got %v", err)
	}
	want := []string{"notification", "show", "spec-kanban: start failed", "--body", err.Error() + "\n\nDetails: kanban failures"}
	if len(calls) != 3 || !reflect.DeepEqual(calls[2], want) {
		t.Errorf("herdr calls %q, want tab focus, agent start then %q", calls, want)
	}
	recorded(t, user, "/x/proj", "m1-board-view", "start", err)
}

func TestLaunchSucceedsQuietly(t *testing.T) {
	t.Setenv("KANBAN_PROJECT", "") // not from the Board: not watched
	var calls [][]string
	run := func(args ...string) ([]byte, error) { calls = append(calls, args); return nil, nil }
	if err := launch("m1-board-view", "w2:p1J", "w2:tG", "codex", "/opsx-apply m1-board-view with TDD", noPane(run)); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"tab", "focus", "w2:tG"},
		{"agent", "start", "m1-board-view", "--kind", "codex", "--pane", "w2:p1J", "--timeout", "60000"},
		{"agent", "prompt", "m1-board-view", "/opsx-apply m1-board-view with TDD"},
	}
	if !reflect.DeepEqual(calls, want) {
		t.Errorf("want kind and prompt passed through and no notification\n got %q\nwant %q", calls, want)
	}
}

func TestLaunchWatches(t *testing.T) {
	proj, dir := t.TempDir(), userDir(t)
	t.Setenv("HERDR_PLUGIN_STATE_DIR", t.TempDir()) // set for the watcher, absent in the worker's pane
	t.Setenv("KANBAN_PROJECT", proj)
	t.Setenv("KANBAN_MAIN_PANE", "w1:p9")
	t.Setenv("HERDR_PLUGIN_CONFIG_DIR", t.TempDir())
	if err := cache.WriteMark(dir, proj, "m1-board-view", "handoff"); err != nil { // left over from an earlier run
		t.Fatal(err)
	}
	if err := cache.WriteStage(dir, proj, "m1-board-view", "fix"); err != nil {
		t.Fatal(err)
	}
	var calls []string
	run := func(args ...string) ([]byte, error) {
		calls = append(calls, strings.Join(args, " "))
		if args[0] == "agent" && args[1] == "start" && cache.ReadStages(dir, proj) != nil {
			t.Error("New Start: the stage must be cleared before the agent starts, which may report one at once")
		}
		if args[0] == "agent" && args[1] == "prompt" {
			if got, _ := cache.ReadMain(dir, proj, "m1-board-view"); got != "w1:p9" {
				t.Error("the Main record must exist before the prompt: kanban stage finds the Project through it")
			}
		}
		if args[0] == "agent" && args[1] == "get" {
			return nil, errors.New("agent_not_found") // the agent went away: watching ends
		}
		return nil, nil
	}
	if err := launch("m1-board-view", "w2:p1J", "w2:tG", "claude", "/opsx:apply m1-board-view", noPane(run)); err != nil {
		t.Fatal(err)
	}
	if want := "agent get m1-board-view"; len(calls) != 5 || calls[3] != want || calls[4] != want {
		t.Errorf("want Launch's three calls and its check that the prompt went in, then %q; got %q", want, calls)
	}
	if got, _ := cache.ReadMain(dir, proj, "m1-board-view"); got != "w1:p9" {
		t.Errorf("Main pane record %q, want w1:p9", got)
	}
	if cache.ReadMarks(dir, proj) != nil {
		t.Error("New Start: a leftover marker must be cleared before watching")
	}
}

func TestHandoffBase(t *testing.T) {
	user, proj := userDir(t), t.TempDir()
	if got := handoffBase(proj, "m1", "", "release/2.x"); got != "release/2.x" {
		t.Errorf("no record: got %q, want the configured base", got)
	}
	if got := handoffBase(proj, "m1", "wave-1", "release/2.x"); got != "wave-1" {
		t.Errorf("no record: got %q, want the wave's base", got)
	}
	if err := cache.WriteBase(user, proj, "m1", "develop"); err != nil { // Branch switched after Start: the record wins
		t.Fatal(err)
	}
	if got := handoffBase(proj, "m1", "", "release/2.x"); got != "develop" {
		t.Errorf("recorded: got %q, want develop", got)
	}
	if got := handoffBase(proj, "m1", "wave-1", "release/2.x"); got != "wave-1" {
		t.Errorf("a wave member that reused its branch: got %q, want the wave's base", got)
	}
}

func TestRunCommand(t *testing.T) {
	t.Setenv("KANBAN_PROJECT", t.TempDir()) // from the Board, and still not watched
	var calls []string
	run := func(args ...string) ([]byte, error) { calls = append(calls, strings.Join(args, " ")); return nil, nil }
	if err := runCommand("m1-board-view", "w2:p1J", "w2:tG", "claude", "/opsx:verify m1-board-view", noPane(run)); err != nil {
		t.Fatal(err)
	}
	want := []string{"tab focus w2:tG", "agent start m1-board-view --kind claude --pane w2:p1J --timeout 60000", "agent prompt m1-board-view /opsx:verify m1-board-view", "agent get m1-board-view"}
	if !reflect.DeepEqual(calls, want) {
		t.Errorf("want Launch only, no watcher\n got %q\nwant %q", calls, want)
	}
}

func TestRunCommandNotifiesOnFailure(t *testing.T) {
	user := userDir(t)
	t.Setenv("KANBAN_PROJECT", "/x/proj")
	var calls [][]string
	run := func(args ...string) ([]byte, error) {
		calls = append(calls, args)
		if args[0] == "agent" && args[1] == "start" {
			return nil, errors.New("timeout")
		}
		return nil, nil
	}
	err := runCommand("m1-board-view", "w2:p1J", "w2:tG", "claude", "/opsx:archive m1-board-view", noPane(run))
	if err == nil {
		t.Fatal("want the Launch error")
	}
	want := []string{"notification", "show", "spec-kanban: run failed", "--body", err.Error() + "\n\nDetails: kanban failures"}
	if len(calls) != 3 || !reflect.DeepEqual(calls[2], want) {
		t.Errorf("herdr calls %q, want tab focus, agent start then %q", calls, want)
	}
	recorded(t, user, "/x/proj", "m1-board-view", "run", err)
}

func TestResumeNotifiesOnFailure(t *testing.T) {
	user := userDir(t)
	t.Setenv("KANBAN_PROJECT", "/x/proj")
	t.Setenv("HERDR_PLUGIN_STATE_DIR", t.TempDir()) // no record
	var calls [][]string
	run := func(args ...string) ([]byte, error) { calls = append(calls, args); return nil, nil }
	err := resumeChange("m1-board-view", "w2:p1J", "w2:tG", run)
	if err == nil {
		t.Fatal("want an error without a record")
	}
	want := [][]string{{"notification", "show", "spec-kanban: resume failed", "--body", err.Error() + "\n\nDetails: kanban failures"}}
	if !reflect.DeepEqual(calls, want) {
		t.Errorf("herdr calls %q, want %q", calls, want)
	}
	recorded(t, user, "/x/proj", "m1-board-view", "resume", err)
}

// recorded checks that the failure log in user holds exactly one record: step of change of proj
// failing with err.
func recorded(t *testing.T, user, proj, change, step string, err error) {
	t.Helper()
	got := cache.ReadFailures(user)
	if len(got) != 1 || got[0].Project != proj || got[0].Change != change || got[0].Step != step || got[0].Error != err.Error() ||
		time.Since(got[0].Time) > time.Minute {
		t.Errorf("failure log %+v, want one record of %s %s %s: %v", got, step, change, proj, err)
	}
}

func TestFailUnwritableCache(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}
	user := userDir(t)
	if err := os.MkdirAll(filepath.Dir(user), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Dir(user), 0o500); err != nil { // spec-kanban cannot be created
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(filepath.Dir(user), 0o700) })
	var calls []string
	run := func(args ...string) ([]byte, error) { calls = append(calls, strings.Join(args, " ")); return nil, nil }
	fail(run, "start", "/x/proj", "m1-board-view", errors.New("timeout"))
	if want := []string{"notification show spec-kanban: start failed --body timeout\n\nDetails: kanban failures"}; !reflect.DeepEqual(calls, want) {
		t.Errorf("herdr calls %q, want %q", calls, want)
	}
	if got := cache.ReadFailures(user); got != nil {
		t.Errorf("failure log %v, want none", got)
	}
}

func TestResumeRecordedSession(t *testing.T) {
	tests := []struct {
		name, proj string
		watched    bool
	}{
		{"from the Board: watched", "/x/proj", true},
		{"without $KANBAN_PROJECT: not watched", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir, state := userDir(t), t.TempDir()
			t.Setenv("HERDR_PLUGIN_STATE_DIR", state)
			t.Setenv("KANBAN_PROJECT", tt.proj)
			t.Setenv("KANBAN_MAIN_PANE", "w1:p9")
			t.Setenv("HERDR_PLUGIN_CONFIG_DIR", t.TempDir())
			if err := cache.WriteSession(state, tt.proj, "m1-board-view", herdr.Session{Agent: "claude", Kind: "id", Value: "abc"}); err != nil {
				t.Fatal(err)
			}
			if err := cache.WriteMark(dir, tt.proj, "m1-board-view", "escalation"); err != nil {
				t.Fatal(err)
			}
			if err := cache.WriteStage(dir, tt.proj, "m1-board-view", "review"); err != nil {
				t.Fatal(err)
			}
			var calls []string
			run := func(args ...string) ([]byte, error) {
				calls = append(calls, strings.Join(args, " "))
				if args[0] == "agent" && args[1] == "get" {
					return nil, errors.New("agent_not_found") // the agent went away: watching ends
				}
				return nil, nil
			}
			if err := resumeChange("m1-board-view", "w2:p1J", "w2:tG", noPane(run)); err != nil {
				t.Fatal(err)
			}
			want := []string{"tab focus w2:tG", "agent start m1-board-view --kind claude --pane w2:p1J --timeout 60000 -- --resume abc"}
			main := ""
			if tt.watched {
				want, main = append(want, "agent get m1-board-view"), "w1:p9"
			}
			if !reflect.DeepEqual(calls, want) {
				t.Errorf("herdr calls %q, want %q", calls, want)
			}
			if got, _ := cache.ReadMain(dir, tt.proj, "m1-board-view"); got != main {
				t.Errorf("Main pane record %q, want %q", got, main)
			}
			if (cache.ReadMarks(dir, tt.proj) != nil) == tt.watched {
				t.Errorf("marker kept: %v, want %v", tt.watched, !tt.watched)
			}
			if got := cache.ReadStages(dir, tt.proj)["m1-board-view"]; got != (work.Stage{Name: "review", Round: 1}) {
				t.Errorf("a resume must keep the stage, got %v", got)
			}
		})
	}
}

func TestChildEnvDropsPopupIDs(t *testing.T) {
	got := childEnv([]string{"HOME=/h", "HERDR_PANE_ID=w2:p9", "KANBAN_PROJECT=/p", "HERDR_SOCKET=/s", "HERDR_TAB_ID=w2:t9", "KANBAN_MAIN_PANE=w2:p1"})
	if want := []string{"HOME=/h", "KANBAN_PROJECT=/p", "HERDR_SOCKET=/s", "KANBAN_MAIN_PANE=w2:p1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStartChangeWarnsAboutBrokenConfig(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"prompt": "go on"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HERDR_PLUGIN_CONFIG_DIR", dir)
	t.Chdir(t.TempDir()) // no project: startChange stops before herdr
	var stderr strings.Builder
	if err := startChange("m1-board-view", &stderr, nil); err == nil || !strings.Contains(err.Error(), "no OpenSpec or Spec Kit project at or above") {
		t.Fatalf("want the no-project error, got %v", err)
	}
	if got := stderr.String(); !strings.Contains(got, filepath.Join(dir, "config.json")) || !strings.Contains(got, "{change}") {
		t.Errorf("stderr %q lacks the warning naming the file and the problem", got)
	}
}

func TestVersionString(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })

	version = "9.9.9"
	if got := versionString(); got != "9.9.9" {
		t.Errorf("stamped: got %q, want 9.9.9", got)
	}
	version = ""
	info, _ := debug.ReadBuildInfo()
	if got := versionString(); got != info.Main.Version {
		t.Errorf("unstamped: got %q, want the build info's %q", got, info.Main.Version)
	}
}

func TestLoaderReadsOtherCheckouts(t *testing.T) {
	proj, wt, dir := t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(wt, "openspec", "changes", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) ([]byte, error) {
		if args[0] == "rev-parse" {
			return []byte("\n"), nil
		}
		return []byte("worktree " + proj + "\nbranch refs/heads/main\n\nworktree " + wt + "\nbranch refs/heads/a\n"), nil
	}
	cli := func(p string) herdr.Runner {
		done := map[string]string{proj: "1", wt: "2"}[p]
		return func(...string) ([]byte, error) {
			return []byte(`{"changes":[{"name":"a","completedTasks":` + done + `,"totalTasks":2}]}`), nil
		}
	}
	changes, err := loader(dir, proj, openspec.New(cli), git)()
	if err != nil || len(changes) != 1 || changes[0].Done != 2 || changes[0].Dir != wt {
		t.Errorf("want a read in its worktree %s, got %+v, %v", wt, changes, err)
	}
}

// mkdirs creates dirs below root.
func mkdirs(t *testing.T, root string, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSources(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, "openspec/changes", "speckit/.specify", "speckit/specs", "both/openspec/changes", "both/.specify", "both/specs", "none/.specify")
	tests := []struct {
		dir, prefer string
		detect      bool
		speckit     bool // sourceFor picks Spec Kit
	}{
		{"", "", true, false},
		{"speckit", "", true, true},
		{"both", "", true, false},
		{"both", "openspec", true, false},
		{"both", "speckit", true, true},
		{"", "speckit", true, false},
		{"none", "", false, false},
	}
	for _, tt := range tests {
		detect, sourceFor := sources(config.Config{Source: tt.prefer})
		dir := filepath.Join(root, tt.dir)
		if got := detect(dir); got != tt.detect {
			t.Errorf("detect(%q) = %v", tt.dir, got)
		}
		if _, got := sourceFor(dir).(*speckit.Source); got != tt.speckit {
			t.Errorf("sourceFor(%q) with source %q: Spec Kit %v, want %v", tt.dir, tt.prefer, got, tt.speckit)
		}
	}
}

func TestStartChangeKeepsPromptOverInstructions(t *testing.T) {
	cfgDir, proj := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(cfgDir, "config.json"), []byte(`{"prompt": "go {change}", "instructions": "with ponytail", "worktree": false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	mkdirs(t, proj, ".specify", "specs/001-a")
	if err := os.WriteFile(filepath.Join(proj, "specs/001-a/spec.md"), []byte("# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tab, err := os.ReadFile(filepath.Join("..", "..", "testdata", "herdr", "tab-create.json"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HERDR_PLUGIN_CONFIG_DIR", cfgDir)
	t.Setenv("HERDR_PANE_ID", "")
	t.Chdir(proj)
	var calls []string
	run := func(args ...string) ([]byte, error) {
		calls = append(calls, strings.Join(args, " "))
		switch args[0] + " " + args[1] {
		case "agent get":
			return nil, errors.New("agent_not_found")
		case "tab create":
			return tab, nil
		}
		return nil, nil
	}
	var stderr strings.Builder
	if err := startChange("001-a", &stderr, run); err != nil {
		t.Fatal(err)
	}
	if got := stderr.String(); !strings.Contains(got, "instructions is ignored because prompt is set") {
		t.Errorf("stderr %q lacks the warning", got)
	}
	if !slices.Contains(calls, "agent prompt f-001-a go 001-a") {
		t.Errorf("herdr calls %q lack the configured prompt without the escalation sentence", calls)
	}
}

func TestStartChangeUsesProjectConfig(t *testing.T) {
	cfgDir, wt := t.TempDir(), t.TempDir()
	proj, err := filepath.EvalSymlinks(t.TempDir()) // the path project.Find returns from the cwd
	if err != nil {
		t.Fatal(err)
	}
	mkdirs(t, proj, ".specify", "specs/001-a")
	if err := os.WriteFile(filepath.Join(proj, "specs/001-a/spec.md"), []byte("# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q", "-b", "develop"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "plan"}, {"switch", "-qc", "feature"}} {
		if out, err := gitCLI(proj)(args...); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	sum := sha256.Sum256([]byte(proj))
	files := map[string]string{
		"config.json": `{"instructions": "with ponytail", "worktree": false}`,
		filepath.Join("projects", hex.EncodeToString(sum[:])[:16]+".json"): fmt.Sprintf(`{"project": %q, "base": "develop", "instructions": "with TDD", "worktree": true}`, proj),
	}
	for name, content := range files {
		mkdirs(t, cfgDir, filepath.Dir(name))
		if err := os.WriteFile(filepath.Join(cfgDir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HERDR_PLUGIN_CONFIG_DIR", cfgDir)
	t.Setenv("HERDR_PANE_ID", "")
	t.Chdir(proj)
	var calls []string
	run := func(args ...string) ([]byte, error) {
		calls = append(calls, strings.Join(args, " "))
		switch args[0] + " " + args[1] {
		case "agent get":
			return nil, errors.New("agent_not_found")
		case "worktree create":
			return fmt.Appendf(nil, `{"result":{"worktree":{"path":%q},"root_pane":{"pane_id":"w1:p1","tab_id":"w1:t1"}}}`, wt), nil
		}
		return nil, nil
	}
	var stderr strings.Builder
	if err := startChange("001-a", &stderr, run); err != nil {
		t.Fatal(err)
	}
	if stderr.Len() > 0 {
		t.Errorf("unexpected warning %q", stderr.String())
	}
	if !slices.ContainsFunc(calls, func(c string) bool {
		return strings.HasPrefix(c, "worktree create") && strings.Contains(c, "--base develop")
	}) {
		t.Errorf("herdr calls %q lack a worktree from the Project's base develop", calls)
	}
	if !slices.ContainsFunc(calls, func(c string) bool { return strings.HasPrefix(c, "agent prompt") && strings.HasSuffix(c, " with TDD") }) {
		t.Errorf("herdr calls %q lack the Project's instructions", calls)
	}
}

func TestLacking(t *testing.T) {
	op, sk := lacking(openspec.New(nil)), lacking(speckit.New(nil, "", nil))
	if got := op(work.Verify) + op(work.Archive); got != "" {
		t.Errorf("OpenSpec names both commands, got %q", got)
	}
	if got := sk(work.Verify); got != "Spec Kit has no verify" {
		t.Errorf("Spec Kit verify: %q", got)
	}
	if got := sk(work.Archive); got != "Spec Kit has no archive" {
		t.Errorf("Spec Kit archive: %q", got)
	}
}

func TestBoardPrompt(t *testing.T) {
	const self = "/opt/herdr/plugins/spec-kanban/kanban"
	sentence := func(change string) string {
		return " Run " + self + " stage " + change + " implement when you start implementing, " + self + " stage " + change + " review before each review round and " +
			self + " stage " + change + " fix before fixing what a review found." +
			" If you cannot continue without a human, run " + self + " escalate " + change + ` "<what you need>" and end your turn.`
	}
	sk := t.TempDir()
	tests := []struct {
		name   string
		cfg    config.Config
		src    work.Source
		change string
		text   *string // S's line, nil for s
		want   string
	}{
		{"Start a Ready Change", config.Config{}, openspec.New(nil), "m1-board-view", nil, "/opsx:apply m1-board-view"},
		{"Start with a configured prompt", config.Config{Prompt: "/opsx:apply {change} with ponytail, TDD, subagents and review loops"}, openspec.New(nil), "m1-board-view", nil,
			"/opsx:apply m1-board-view with ponytail, TDD, subagents and review loops"},
		{"Start with configured instructions", config.Config{Instructions: "with ponytail, TDD, subagents and review loops"}, openspec.New(nil), "m1-board-view", nil,
			"/opsx:apply m1-board-view with ponytail, TDD, subagents and review loops"},
		{"Start a Spec Kit Feature", config.Config{}, speckit.New(nil, "", nil), "001-user-login-email", nil, "/speckit-implement"},
		{"S replaces the instructions", config.Config{Instructions: "with TDD"}, openspec.New(nil), "m16-adjust-start-and-config", ptr("with TDD, no new dependencies"),
			"/opsx:apply m16-adjust-start-and-config with TDD, no new dependencies"},
		{"S without instructions configured", config.Config{}, openspec.New(nil), "m1-board-view", ptr("quickly"), "/opsx:apply m1-board-view quickly"},
		{"S with an empty line", config.Config{Instructions: "with TDD"}, openspec.New(nil), "m1-board-view", ptr(""), "/opsx:apply m1-board-view"},
		{"S replaces the prompt", config.Config{Prompt: "/opsx:apply {change} quickly"}, openspec.New(nil), "m1-board-view", ptr("/opsx:apply m1-board-view slowly"),
			"/opsx:apply m1-board-view slowly"},
		{"S with a blank line", config.Config{Instructions: "with TDD"}, openspec.New(nil), "m1-board-view", ptr("  "), "/opsx:apply m1-board-view"},
		{"S with a blank line and a prompt", config.Config{Prompt: "/opsx:apply {change} quickly"}, openspec.New(nil), "m1-board-view", ptr(" "), "/opsx:apply m1-board-view"},
		{"S with an empty line and a prompt", config.Config{Prompt: "/opsx:apply {change} quickly"}, openspec.New(nil), "m1-board-view", ptr(""), "/opsx:apply m1-board-view"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, want := boardPrompt(tt.cfg, tt.src, sk, tt.change, "claude", self, tt.text), tt.want+sentence(tt.change); got != want {
				t.Errorf("prompt\n got %q\nwant %q", got, want)
			}
		})
	}
}

func ptr(s string) *string { return &s }

func TestStartText(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.Config
		want string
	}{
		{"nothing configured", config.Config{}, ""},
		{"instructions", config.Config{Instructions: "with TDD"}, "with TDD"},
		{"prompt", config.Config{Prompt: "/opsx:apply {change} quickly"}, "/opsx:apply m1-board-view quickly"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := startText(tt.cfg, "m1-board-view"); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

const queued = "Queued for the Main agent. End your turn.\n"

// stubSpawn replaces spawn for the test and returns where it records the args of the last call.
func stubSpawn(t *testing.T) *[]string {
	var spawned []string
	old := spawn
	spawn = func(args ...string) error { spawned = args; return nil }
	t.Cleanup(func() { spawn = old })
	return &spawned
}

func TestTellLater(t *testing.T) {
	const text = "Wave 1 is finished."
	tests := []struct {
		name, title string
		main        bool
		want        []string
	}{
		{"Main agent takes it", "spec-kanban: wave 1 finished", true, []string{"agent get w1:p9", readScreen, "agent prompt w1:p9 " + text}},
		{"not taken: notification", "spec-kanban: wave 1 finished", false, []string{"agent get w1:p9", "notification show spec-kanban: wave 1 finished --body " + text}},
		{"not taken without a title: nothing", "", false, []string{"agent get w1:p9"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls []string
			tellLater("w1:p9", tt.title, text, recorder(&calls, tt.main))
			if !reflect.DeepEqual(calls, tt.want) {
				t.Errorf("herdr calls\n got %q\nwant %q", calls, tt.want)
			}
		})
	}
}

func TestEscalate(t *testing.T) {
	raw := t.TempDir() // git names it as created; on macOS /var is a symlink to /private/var
	root, err := filepath.EvalSymlinks(raw)
	if err != nil {
		t.Fatal(err)
	}
	proj, wt := filepath.Join(root, "proj"), filepath.Join(root, "wt")
	mkdirs(t, proj, "openspec/changes/m1-board-view")
	mkdirs(t, wt, "openspec/changes/m1-board-view")
	const change, pane = "m1-board-view", "w1:p9"
	detect, _ := sources(config.Config{})
	cli := func(string) herdr.Runner {
		return func(args ...string) ([]byte, error) {
			return []byte(`{"changes":[{"name":"m1-board-view","completedTasks":3,"totalTasks":7}]}`), nil
		}
	}
	sourceFor := func(string) work.Source { return openspec.New(cli) }
	git := func(string) herdr.Runner {
		return func(args ...string) ([]byte, error) {
			if args[0] == "rev-parse" {
				return []byte("\n"), nil
			}
			return []byte("worktree " + filepath.Join(raw, "proj") + "\nbranch refs/heads/main\n\nworktree " + filepath.Join(raw, "wt") + "\nbranch refs/heads/" + change + "\n"), nil
		}
	}
	reason := strings.Fields("needs npm publish and a git tag")
	rest := func(tasks string) string {
		return " 1. Read its open tasks in " + tasks + ". 2. If you may do the step yourself, do it and tick its task; otherwise tell the user exactly what to do and wait for them." +
			` 3. Then tell its agent to continue: herdr agent prompt m1-board-view "<what changed>". Do not close its tab; when all tasks are done, the normal Handoff follows.`
	}
	head := "m1-board-view needs a human (3/7 tasks): needs npm publish and a git tag. Its agent m1-board-view waits in tab m1-board-view"
	inWT := head + ", worktree " + wt + " on branch m1-board-view." + rest(wt+"/openspec/changes/m1-board-view/tasks.md")
	inProj := head + "." + rest(proj+"/openspec/changes/m1-board-view/tasks.md")
	const onlyMarker = "No Main agent took it; the Board and the sidebar show ⚑. End your turn.\n"
	tests := []struct {
		name, cwd, main, change string
		want                    []string
		out                     string
		project                 string // where Start recorded the Main pane; proj when ""
	}{
		{"Worker cannot publish", filepath.Join(wt, "openspec"), pane, change,
			[]string{"agent get " + pane, readScreen, "agent prompt " + pane + " " + inWT}, "Sent to the Main agent. End your turn.\n", ""},
		{"Without a worktree", proj, pane, change,
			[]string{"agent get " + pane, readScreen, "agent prompt " + pane + " " + inProj}, "Sent to the Main agent. End your turn.\n", ""},
		{"No Main agent", proj, "", change, nil, onlyMarker, ""},
		{"User typing: queued", proj, pane, change, []string{"agent get " + pane, readScreen}, queued, ""},
		{"No Main agent in a worktree", wt, "", change, nil, onlyMarker, ""},
		{"Board opened in the linked worktree", wt, "", change, nil, onlyMarker, wt},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := userDir(t)                  // the worker's pane has no $HERDR_PLUGIN_STATE_DIR
			t.Setenv("HERDR_PANE_ID", "w2:p1") // the worker's own pane
			if tt.project == "" {
				tt.project = proj
			}
			if err := cache.WriteMain(dir, tt.project, change, tt.main); err != nil { // "" from a shell pane
				t.Fatal(err)
			}
			spawned := stubSpawn(t)
			screen := emptyBox
			if tt.out == queued {
				screen = typedBox
			}
			var calls []string
			run := func(args ...string) ([]byte, error) {
				calls = append(calls, strings.Join(args, " "))
				if args[0] == "pane" && args[1] == "read" {
					return []byte(screen), nil
				}
				if args[0] == "agent" && args[1] == "get" {
					if cache.ReadMarks(dir, tt.project)[change] != "escalation" {
						t.Error("the marker must be set before the Main agent is told: its next settle must lead to no Stall")
					}
					return []byte(`{"result":{"agent":{"agent":"claude","agent_status":"idle","pane_id":"` + pane + `"}}}`), nil
				}
				return nil, nil
			}
			var out strings.Builder
			if err := escalate(tt.change, reason, tt.cwd, &out, run, detect, sourceFor, git); err != nil {
				t.Fatal(err)
			}
			if want := append(tt.want, "workspace list"); !reflect.DeepEqual(calls, want) { // then one sidebar pass, no notification
				t.Errorf("herdr calls\n got %q\nwant %q", calls, want)
			}
			if out.String() != tt.out {
				t.Errorf("printed %q, want %q", out.String(), tt.out)
			}
			if got := cache.ReadMarks(dir, tt.project)[change]; got != "escalation" {
				t.Errorf("marker %q, want escalation for the Project", got)
			}
			var want []string // the marker already stands for a prompt never taken
			if tt.out == queued {
				want = []string{"tell", pane, "", inProj}
			}
			if !reflect.DeepEqual(*spawned, want) {
				t.Errorf("spawned\n got %q\nwant %q", *spawned, want)
			}
		})
	}
	t.Run("Unknown Change", func(t *testing.T) {
		dir := userDir(t)
		var calls []string
		run := func(args ...string) ([]byte, error) { calls = append(calls, strings.Join(args, " ")); return nil, nil }
		var out strings.Builder
		err := escalate("m1-bord-view", reason, proj, &out, run, detect, sourceFor, git)
		if err == nil || !strings.Contains(err.Error(), "m1-bord-view") || len(calls) != 0 || out.Len() != 0 || cache.ReadMarks(dir, proj) != nil {
			t.Errorf("want an error naming m1-bord-view and nothing sent, got %v, %q, %q", err, calls, out.String())
		}
	})
}

func TestStage(t *testing.T) {
	raw := t.TempDir() // git names it as created; on macOS /var is a symlink to /private/var
	root, err := filepath.EvalSymlinks(raw)
	if err != nil {
		t.Fatal(err)
	}
	proj, wt := filepath.Join(root, "proj"), filepath.Join(root, "wt")
	mkdirs(t, proj, "openspec/changes/m1-board-view")
	mkdirs(t, wt, "openspec/changes/m1-board-view")
	const change = "m1-board-view"
	detect, _ := sources(config.Config{})
	cli := func(string) herdr.Runner {
		return func(args ...string) ([]byte, error) { return []byte(`{"changes":[{"name":"m1-board-view"}]}`), nil }
	}
	sourceFor := func(string) work.Source { return openspec.New(cli) }
	git := func(string) herdr.Runner {
		return func(args ...string) ([]byte, error) {
			if args[0] == "rev-parse" {
				return []byte("\n"), nil
			}
			return []byte("worktree " + filepath.Join(raw, "proj") + "\nbranch refs/heads/main\n\nworktree " + filepath.Join(raw, "wt") + "\nbranch refs/heads/" + change + "\n"), nil
		}
	}
	t.Run("Agent in a worktree", func(t *testing.T) {
		user := userDir(t)
		if err := cache.WriteMain(user, proj, change, "w1:p9"); err != nil {
			t.Fatal(err)
		}
		if err := stage(change, "review", filepath.Join(wt, "openspec"), detect, sourceFor, git); err != nil {
			t.Fatal(err)
		}
		if got := cache.ReadStages(user, proj); !reflect.DeepEqual(got, map[string]work.Stage{change: {Name: "review", Round: 1}}) {
			t.Errorf("stages of the Board's Project %v, want review 1", got)
		}
		if got := cache.ReadMarks(user, proj); got != nil {
			t.Errorf("the attention marker must stay alone, got %v", got)
		}
	})
	t.Run("Without a Main record", func(t *testing.T) {
		user := userDir(t)
		if err := stage(change, "implement", wt, detect, sourceFor, git); err != nil {
			t.Fatal(err)
		}
		if got := cache.ReadStages(user, wt); !reflect.DeepEqual(got, map[string]work.Stage{change: {Name: "implement"}}) {
			t.Errorf("stages of the checkout %v, want implement", got)
		}
	})
	for _, tt := range []struct{ name, change, stage, want string }{
		{"Unknown stage", change, "test", "implement, review or fix"},
		{"Handoff is not reported", change, "handoff", "implement, review or fix"},
		{"Unknown Change", "m1-bord-view", "review", "m1-bord-view"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			user := userDir(t)
			err := stage(tt.change, tt.stage, proj, detect, sourceFor, git)
			if err == nil || !strings.Contains(err.Error(), tt.want) || cache.ReadStages(user, proj) != nil {
				t.Errorf("want an error naming %q and nothing recorded, got %v", tt.want, err)
			}
		})
	}
}

func TestLookup(t *testing.T) {
	proj, dir, user := "/x/proj", t.TempDir(), t.TempDir()
	for change, why := range map[string]string{"m1-escalated": "escalation", "m2-stalled": "stall", "m3-handed-off": "handoff", "m4-archived": "handoff"} {
		if err := cache.WriteMark(user, proj, change, why); err != nil {
			t.Fatal(err)
		}
	}
	if err := cache.Write(dir, proj, []work.Item{{Name: "m3-handed-off", Phase: work.Review}, {Name: "m4-archived", Phase: work.Archived},
		{Name: "m1-escalated", Phase: work.InProgress}, {Name: "m5-gone", Phase: work.InProgress}}); err != nil {
		t.Fatal(err)
	}
	for change, name := range map[string]string{"m1-escalated": "review", "m3-handed-off": "handoff", "m4-archived": "handoff", "m5-gone": "fix"} {
		if err := cache.WriteStage(user, proj, change, name); err != nil {
			t.Fatal(err)
		}
	}
	list := `{"result":{"agents":[{"name":"m1-escalated","cwd":"/x/proj","agent_status":"idle"},{"name":"m2-stalled","cwd":"/x/proj","agent_status":"working"}]}}`
	run := func(...string) ([]byte, error) { return []byte(list), nil }
	running, waiting, stages, err := lookup(proj, dir, user, run, noGit)()
	if err != nil || !reflect.DeepEqual(running, map[string]bool{"m1-escalated": true, "m2-stalled": true}) ||
		!reflect.DeepEqual(waiting, map[string]bool{"m1-escalated": true, "m3-handed-off": true}) ||
		!reflect.DeepEqual(stages, map[string]work.Stage{"m1-escalated": {Name: "review", Round: 1}, "m3-handed-off": {Name: "handoff"}, "m5-gone": {Name: "fix", Stopped: true}}) {
		t.Errorf("got %v, %v, %v, %v", running, waiting, stages, err)
	}
	fail := func(...string) ([]byte, error) { return nil, errors.New("herdr not running") }
	if _, waiting, stages, err := lookup(proj, dir, user, fail, noGit)(); err == nil || !reflect.DeepEqual(waiting, map[string]bool{"m3-handed-off": true}) ||
		stages["m5-gone"] != (work.Stage{Name: "fix"}) {
		t.Errorf("herdr unavailable: want only the Handoff marker, current stages and the error, got %v, %v, %v", waiting, stages, err)
	}
}

func TestSyncWaiting(t *testing.T) {
	user := t.TempDir()
	for change, why := range map[string]string{"m1-escalated": "escalation", "m3-handed-off": "handoff"} {
		if err := cache.WriteMark(user, "/x/proj", change, why); err != nil {
			t.Fatal(err)
		}
	}
	items := []work.Item{{Name: "m1-escalated", Phase: work.InProgress}, {Name: "m3-handed-off", Phase: work.Review}}
	waiting := syncWaiting(user, func(string) herdr.Runner { return noGit })
	if got, _ := waiting("/x/proj", []start.Agent{{Name: "m1-escalated", Cwd: "/x/proj", Status: "idle"}}, items); len(got) != 2 {
		t.Errorf("want both waiting, got %v", got)
	}
	if got, _ := waiting("/x/proj", nil, items); !reflect.DeepEqual(got, map[string]bool{"m3-handed-off": true}) {
		t.Errorf("agent list failed: want only the Handoff marker, got %v", got)
	}
}

// TestSyncStages: a worktree workspace shows the stage the Board's Project recorded.
func TestSyncStages(t *testing.T) {
	raw := t.TempDir() // git names it as created; on macOS /var is a symlink to /private/var
	root, err := filepath.EvalSymlinks(raw)
	if err != nil {
		t.Fatal(err)
	}
	proj, wt, user := filepath.Join(root, "proj"), filepath.Join(root, "wt"), t.TempDir()
	mkdirs(t, proj, "openspec/changes")
	mkdirs(t, wt, "openspec/changes")
	git := func(string) herdr.Runner {
		return func(args ...string) ([]byte, error) {
			if args[0] == "rev-parse" {
				return []byte("\n"), nil
			}
			return []byte("worktree " + filepath.Join(raw, "proj") + "\nbranch refs/heads/main\n\nworktree " + filepath.Join(raw, "wt") + "\nbranch refs/heads/m17\n"), nil
		}
	}
	for _, s := range []struct{ proj, change, name string }{{proj, "m17", "review"}, {proj, "m17", "fix"}, {proj, "m17", "review"}, {wt, "m9", "implement"}, {proj, "m9", "fix"}} {
		if err := cache.WriteStage(user, s.proj, s.change, s.name); err != nil {
			t.Fatal(err)
		}
	}
	items := []work.Item{{Name: "m17", Phase: work.Review}, {Name: "m9", Phase: work.InProgress}}
	waiting := syncWaiting(user, git)
	working := []start.Agent{{Name: "m17", Cwd: wt, Status: "working"}, {Name: "m9", Cwd: wt, Status: "idle"}}
	if _, got := waiting(wt, working, items); !reflect.DeepEqual(got, map[string]work.Stage{"m17": {Name: "review", Round: 2}, "m9": {Name: "implement"}}) {
		t.Errorf("want the Board's review 2 and the workspace's own record first, got %v", got)
	}
	if _, got := waiting(wt, []start.Agent{}, items); !reflect.DeepEqual(got, map[string]work.Stage{"m17": {Name: "review", Round: 2, Stopped: true}, "m9": {Name: "implement", Stopped: true}}) {
		t.Errorf("agents gone: want stopped, got %v", got)
	}
	if _, got := waiting(wt, nil, items); got["m17"] != (work.Stage{Name: "review", Round: 2}) {
		t.Errorf("agent list failed: want current, got %v", got)
	}
}

// TestMarker: a marker the watcher sets is followed by one sidebar pass.
func TestMarker(t *testing.T) {
	dir := userDir(t)
	var calls []string
	run := func(args ...string) ([]byte, error) { calls = append(calls, strings.Join(args, " ")); return nil, nil }
	detect, sourceFor := sources(config.Config{})
	marker("/x/proj", "m1-board-view", run, detect, sourceFor, func(string) herdr.Runner { return noGit })("stall")
	if got := cache.ReadMarks(dir, "/x/proj"); !reflect.DeepEqual(got, map[string]string{"m1-board-view": "stall"}) {
		t.Errorf("markers %v, want m1-board-view: stall", got)
	}
	if want := []string{"workspace list"}; !reflect.DeepEqual(calls, want) {
		t.Errorf("herdr calls %q, want one sidebar pass %q", calls, want)
	}
}

// TestEscalateUsage runs main in a child process: a missing reason exits 2 with the usage.
func TestEscalateUsage(t *testing.T) {
	if args := os.Getenv("KANBAN_TEST_ARGS"); args != "" {
		os.Args = append([]string{"kanban"}, strings.Split(args, "|")...)
		main()
		return
	}
	for _, args := range []string{"escalate|m1-board-view", "escalate|m1-board-view| ", "stage|m1-board-view", "stage|m1-board-view|review|fix"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestEscalateUsage$")
		cmd.Env = append(os.Environ(), "KANBAN_TEST_ARGS="+args)
		out, err := cmd.CombinedOutput()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 2 || !strings.Contains(string(out), "kanban stage <change> implement|review|fix") {
			t.Errorf("%q: want exit 2 with the usage, got %v: %s", args, err, out)
		}
	}
}

// userDir points the user cache directory, where Main and escalation records live, at a temp dir
// and unsets the plugin state directory, as in a worker's pane.
func userDir(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("HERDR_PLUGIN_STATE_DIR", "")
	return cache.UserDir()
}

func TestFailures(t *testing.T) {
	user, raw := userDir(t), t.TempDir() // git names checkouts as created; on macOS /var is a symlink to /private/var
	root, err := filepath.EvalSymlinks(raw)
	if err != nil {
		t.Fatal(err)
	}
	a, wt, b, c := filepath.Join(root, "a"), filepath.Join(root, "wt"), filepath.Join(root, "b"), filepath.Join(root, "c")
	for _, p := range []string{a, wt, b, c} {
		mkdirs(t, p, "openspec/changes", "internal")
	}
	at := time.Date(2026, 11, 13, 10, 0, 0, 0, time.UTC)
	logged := []cache.Failure{
		{Time: at, Project: a, Change: "m1-board-view", Step: "start", Error: "timeout"},
		{Time: at.Add(time.Minute), Project: b, Change: "f2-x", Step: "run", Error: "nope"},
		{Time: at.Add(2 * time.Minute), Project: a, Change: "c1-greet c2-farewell", Step: "wave", Error: "shell did not reach its prompt\nlast line"},
	}
	for _, f := range logged {
		if err := cache.AppendFailure(user, f); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.OpenFile(filepath.Join(user, "failures.log"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("{broken\n")
	f.Close()
	if err := cache.AppendFailure(user, cache.Failure{Time: at.Add(3 * time.Minute), Step: "start", Change: "m2", Error: "no project\n"}); err != nil {
		t.Fatal(err)
	}
	logged = append(logged, cache.Failure{Time: at.Add(3 * time.Minute), Step: "start", Change: "m2", Error: "no project"}) // printed without the trailing newline
	printed := func(f cache.Failure) string {
		return f.Time.Local().Format("2006-01-02 15:04:05") + "  " + f.Step + "  " + f.Change + "  " + f.Project + "\n  " + strings.ReplaceAll(f.Error, "\n", "\n  ") + "\n\n"
	}
	detect, _ := sources(config.Config{})
	git := func(dir string) herdr.Runner {
		return func(args ...string) ([]byte, error) {
			if dir == filepath.Join(root, "c") {
				return nil, errors.New("not a git repository")
			}
			if args[0] == "rev-parse" {
				return []byte("\n"), nil
			}
			return []byte("worktree " + filepath.Join(raw, "a") + "\nbranch refs/heads/main\n\nworktree " + filepath.Join(raw, "wt") + "\nbranch refs/heads/m1-board-view\n"), nil
		}
	}
	tests := []struct {
		name, cwd string
		all       bool
		want      string
	}{
		{"current Project", filepath.Join(a, "internal"), false, printed(logged[0]) + printed(logged[2])},
		{"worktree", filepath.Join(wt, "internal"), false, printed(logged[0]) + printed(logged[2])},
		{"all", root, true, printed(logged[0]) + printed(logged[1]) + printed(logged[2]) + printed(logged[3])},
		{"nothing recorded", c, false, "no failures\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			if err := failures(tt.all, tt.cwd, &out, detect, git); err != nil || out.String() != tt.want {
				t.Errorf("got %v\n%s\nwant\n%s", err, out.String(), tt.want)
			}
		})
	}
	if err := failures(false, root, &strings.Builder{}, detect, git); err == nil || !strings.Contains(err.Error(), "no OpenSpec or Spec Kit project") {
		t.Errorf("outside any Project: got %v", err)
	}
}

// TestFailuresUsage runs main in a child process: any argument but --all exits 2 with the usage.
func TestFailuresUsage(t *testing.T) {
	if args := os.Getenv("KANBAN_TEST_ARGS"); args != "" {
		os.Args = append([]string{"kanban"}, strings.Split(args, "|")...)
		main()
		return
	}
	for _, args := range []string{"failures|-a", "failures|--all|x"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestFailuresUsage$")
		cmd.Env = append(os.Environ(), "KANBAN_TEST_ARGS="+args)
		out, err := cmd.CombinedOutput()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 2 || !strings.Contains(string(out), "kanban failures [--all]") {
			t.Errorf("%q: want exit 2 with the usage, got %v: %s", args, err, out)
		}
	}
}

func TestBoardNotice(t *testing.T) {
	const proj = "/code/a"
	now := time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	failed := func(user string, ago time.Duration, proj string) {
		t.Helper()
		f := cache.Failure{Time: now.Add(-ago), Project: proj, Change: "s001-plugin-bundles-hooks", Step: "run",
			Error: "shell did not reach its prompt in tab s001-plugin-bundles-hooks\nlast line of the pane"}
		if err := cache.AppendFailure(user, f); err != nil {
			t.Fatal(err)
		}
	}
	const shown = "run failed s001-plugin-bundles-hooks 4m ago: shell did not reach its prompt in tab s001-plugin-bundles-hooks"

	t.Run("shown once", func(t *testing.T) {
		user := t.TempDir()
		if err := cache.WriteOpened(user, proj, now.Add(-time.Hour)); err != nil {
			t.Fatal(err)
		}
		failed(user, 2*time.Hour, proj) // before the last opening
		failed(user, 4*time.Minute+59*time.Second, proj)
		if got := boardNotice(nil, user, proj, now); got != shown {
			t.Errorf("got %q, want %q", got, shown)
		}
		if got := boardNotice(nil, user, proj, now.Add(time.Second)); got != "" {
			t.Errorf("second opening: got %q, want none", got)
		}
	})
	t.Run("config warning first", func(t *testing.T) {
		user := t.TempDir()
		failed(user, 4*time.Minute, proj)
		if got := boardNotice(errors.New("config.json: invalid"), user, proj, now); got != "config.json: invalid" {
			t.Errorf("got %q, want the config warning", got)
		}
		if got := boardNotice(nil, user, proj, now); got != shown {
			t.Errorf("next opening: got %q, want %q", got, shown)
		}
	})
	t.Run("shown in the failure box", func(t *testing.T) {
		user := t.TempDir()
		failed(user, 4*time.Minute+59*time.Second, proj)
		if err := cache.AppendFailure(user, cache.Failure{Time: now.Add(-time.Minute), Project: proj, Change: "x", Step: "start", Error: "boom", Shown: true}); err != nil {
			t.Fatal(err)
		}
		if got := boardNotice(nil, user, proj, now); got != shown {
			t.Errorf("got %q, want the older unseen failure %q", got, shown)
		}
	})
	t.Run("another Project's failure", func(t *testing.T) {
		user := t.TempDir()
		failed(user, 4*time.Minute, "/code/b")
		if got := boardNotice(nil, user, proj, now); got != "" {
			t.Errorf("got %q, want none", got)
		}
	})
	t.Run("first opening", func(t *testing.T) {
		user := t.TempDir()
		failed(user, 25*time.Hour, proj)
		if got := boardNotice(nil, user, proj, now); got != "" {
			t.Errorf("older than 24 hours: got %q, want none", got)
		}
		user = t.TempDir()
		failed(user, 3*time.Hour+59*time.Minute, proj)
		if got, want := boardNotice(nil, user, proj, now), "run failed s001-plugin-bundles-hooks 3h ago: shell did not reach its prompt in tab s001-plugin-bundles-hooks"; got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
	t.Run("unreadable log or record", func(t *testing.T) {
		user := t.TempDir()
		if err := os.Mkdir(filepath.Join(user, "failures.log"), 0o755); err != nil { // a directory cannot be read as a file
			t.Fatal(err)
		}
		if got := boardNotice(nil, user, proj, now); got != "" {
			t.Errorf("unreadable log: got %q, want none", got)
		}
		if got, err := cache.ReadOpened(user, proj); err != nil || !got.Equal(now) {
			t.Errorf("unreadable log: opening %v, %v, want %v recorded", got, err, now)
		}
		user = t.TempDir()
		failed(user, 4*time.Minute, proj)
		if err := cache.WriteOpened(user, proj, now); err != nil {
			t.Fatal(err)
		}
		records, _ := filepath.Glob(filepath.Join(user, "opened", "*"))
		if len(records) != 1 || os.WriteFile(records[0], []byte("garbage"), 0o600) != nil {
			t.Fatalf("opening records %v", records)
		}
		if got := boardNotice(nil, user, proj, now); got != "" {
			t.Errorf("broken opening record: got %q, want none", got)
		}
		if got := boardNotice(nil, user, proj, now.Add(time.Second)); got != "" {
			t.Errorf("after a broken opening record: got %q, want none, the record repaired at %v", got, now)
		}
		if got, err := cache.ReadOpened(user, proj); err != nil || !got.Equal(now.Add(time.Second)) {
			t.Errorf("broken opening record not repaired: %v, %v", got, err)
		}
		user = t.TempDir()
		failed(user, 4*time.Minute, proj)
		if err := os.WriteFile(filepath.Join(user, "opened"), nil, 0o600); err != nil { // records cannot be read or written below a file
			t.Fatal(err)
		}
		if got := boardNotice(nil, user, proj, now); got != "" {
			t.Errorf("unreadable opening record: got %q, want none", got)
		}
		if got := boardNotice(nil, "", proj, now); got != "" {
			t.Errorf("no user cache dir: got %q, want none", got)
		}
	})
}

func TestAge(t *testing.T) {
	for d, want := range map[time.Duration]string{-time.Second: "0s", 40 * time.Second: "40s", 4*time.Minute + 59*time.Second: "4m",
		2*time.Hour + 59*time.Minute: "2h", 3*24*time.Hour + 23*time.Hour: "3d"} {
		if got := age(d); got != want {
			t.Errorf("age(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestBoardConfig(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spec-kanban")
	proj := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x"}, {"branch", "develop"}, {"tag", "develop"}} {
		if out, err := gitCLI(proj)(args...); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	cfg := config.Default()
	bc := boardConfig(dir, &cfg, openspec.New(nil), proj)
	if got := bc.Branches(); !slices.Equal(got, []string{"develop", "main"}) {
		t.Errorf("branches %q", got)
	}
	if out, err := gitCLI(proj)("switch", "-q", "--detach"); err != nil {
		t.Fatalf("git switch: %v %s", err, out)
	}
	if got := bc.Branches(); !slices.Equal(got, []string{"develop", "main"}) {
		t.Errorf("a detached HEAD is no branch: %q", got)
	}
	path, err := bc.Path(false)
	if b, _ := os.ReadFile(path); err != nil || string(b) != "{}\n" {
		t.Fatalf("Path must create {}: %q, %v", b, err)
	}
	if err := os.WriteFile(path, []byte(`{"instructions": "with TDD", "hide": ["archived"], "wave": {"size": 3}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	hide, wave, warn := bc.Reload()
	if !hide[work.Archived] || wave.Size != 3 || warn != "" || cfg.Instructions != "with TDD" || bc.Text("m1-board-view") != "with TDD" {
		t.Errorf("reload: hide %v, wave %d, warning %q, cfg %+v", hide, wave.Size, warn, cfg)
	}
	if err := os.WriteFile(path, []byte(`{`), 0o644); err != nil {
		t.Fatal(err)
	}
	if hide, _, warn = bc.Reload(); !strings.Contains(warn, path) || hide[work.Archived] || !reflect.DeepEqual(cfg, config.Default()) {
		t.Errorf("a broken config: warning %q, cfg %+v", warn, cfg)
	}
	if _, _, _, err := boardConfig("", &cfg, openspec.New(nil), "").Levels(); err == nil {
		t.Error("no config directory must be an error")
	}
}

// TestBoardConfigSave saves the Project level as the settings form does; the next Start uses its base.
func TestBoardConfigSave(t *testing.T) {
	dir := t.TempDir()
	proj := t.TempDir()
	cfg := config.Default()
	bc := boardConfig(dir, &cfg, openspec.New(nil), proj)
	g, p, warn, err := bc.Levels()
	if err != nil || warn != "" {
		t.Fatalf("levels: %v %q", err, warn)
	}
	p.Set("base", "develop")
	if err := bc.Save(nil, &p); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json")); !os.IsNotExist(err) {
		t.Errorf("the global level was not changed and must not be written: %v", err)
	}
	if g, p, _, _ = bc.Levels(); g.Get("base") != nil || p.Get("base") != "develop" {
		t.Errorf("levels after the save: %+v %+v", g, p)
	}
	bc.Reload()
	if cfg.Base != "develop" {
		t.Errorf("the next Start must use the Project's base, cfg %+v", cfg)
	}
}

func TestShown(t *testing.T) {
	user, proj := userDir(t), t.TempDir()
	busy := fmt.Errorf("v: %w", notice{errors.New("m1-board-view is working: wait until it is idle")})
	if err := shown("run", proj, "m1-board-view", busy); err != busy || len(cache.ReadFailures(user)) != 0 {
		t.Errorf("a notice must not be logged: %v, %+v", err, cache.ReadFailures(user))
	}
	if shown("start", proj, "m1-board-view", nil) != nil || len(cache.ReadFailures(user)) != 0 {
		t.Error("no error: nothing logged")
	}
	boom := errors.New("worktree create: path exists")
	if err := shown("start", proj, "m1-board-view", boom); err != boom {
		t.Errorf("got %v", err)
	}
	recorded(t, user, proj, "m1-board-view", "start", boom)
	if f := cache.ReadFailures(user); len(f) != 1 || !f[0].Shown {
		t.Errorf("the failure must be marked as shown, so the next opening skips it: %+v", f)
	}
	if _, err := cache.ReadOpened(user, proj); err == nil {
		t.Error("the opening must stay as it was: an older unseen failure still shows")
	}
}

// notice is a Board notice, as start's busy agent error is.
type notice struct{ error }

func (notice) Notice() bool { return true }
