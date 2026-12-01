package start

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zeotyn/spec-kanban/internal/herdr"
	"github.com/zeotyn/spec-kanban/internal/source/openspec"
	"github.com/zeotyn/spec-kanban/internal/work"
)

// src is the real OpenSpec Source, for the ref check's path.
var src = openspec.New(nil)

const change = "m1-board-view"

// proj is the Project the tests start in: the cwd of the agent in agent-get.json.
const proj = "/Users/U758014/code/spec-kanban"

// notFound is what herdr.Run returns for an unknown agent: the real stderr folded into the error.
var notFound = func() error {
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "herdr", "agent-get-missing.json"))
	if err != nil {
		panic(err)
	}
	return errors.New("herdr agent get: exit status 1: " + string(b))
}()

// fakeHerdr answers each call whose joined args start with a key: a fixture file name or an error.
type fakeHerdr struct {
	t     *testing.T
	calls []string
	out   map[string]string
	fail  map[string]error
}

func (f *fakeHerdr) run(args ...string) ([]byte, error) {
	call := strings.Join(args, " ")
	f.calls = append(f.calls, call)
	for prefix, err := range f.fail {
		if strings.HasPrefix(call, prefix) {
			return nil, err
		}
	}
	for prefix, file := range f.out {
		if strings.HasPrefix(call, prefix) {
			b, err := os.ReadFile(filepath.Join("testdata", "herdr", file))
			if errors.Is(err, os.ErrNotExist) {
				b, err = os.ReadFile(filepath.Join("..", "..", "testdata", "herdr", file))
			}
			if err != nil {
				f.t.Fatal(err)
			}
			return b, nil
		}
	}
	return []byte(`{}`), nil
}

// fakeSource has the open Items names, or fails with err; Start needs only Open, Prepare and, for a
// new worktree, Rel, which it takes from the real Source.
type fakeSource struct {
	work.Source
	names []string
	err   error
}

func (f fakeSource) Open(string) ([]string, error) { return f.names, f.err }

func (f fakeSource) Rel(name string) string { return src.Rel(name) }

func (f fakeSource) Prepare(dir, name string) error { return src.Prepare(dir, name) }

func fakeList(names ...string) fakeSource { return fakeSource{names: names} }

// off is the config with worktrees off; noGit fails like git outside a repository.
var off = Worktree{}

func noGit(...string) ([]byte, error) { return nil, errors.New("fatal: not a git repository") }

// fakeGit answers each git call found in out exactly, and fails every other call.
type fakeGit struct {
	out   map[string]string
	calls []string
}

func (g *fakeGit) run(args ...string) ([]byte, error) {
	call := strings.Join(args, " ")
	g.calls = append(g.calls, call)
	if out, ok := g.out[call]; ok {
		return []byte(out), nil
	}
	return nil, errors.New("exit status 1")
}

var (
	create = "tab create --cwd " + proj + " --label " + change + " --no-focus"
	tfocus = "tab focus w2:tG"
	launch = "agent start " + change + " --kind claude --pane w2:p1J --timeout 60000"
	prompt = "agent prompt " + change + " /opsx:apply " + change
	focus  = "agent focus " + change
	info   = "pane process-info --pane w2:p1J"
	get    = "agent get " + change
	// The probe of the prompt with the nonce n of the tests, and the read of the pane for a failure.
	probe = `pane run w2:p1J  echo kanban-rea""dy-n`
	waits = "pane wait-output w2:p1J --match kanban-ready-n --timeout 2000"
	read  = "pane read w2:p1J --source recent-unwrapped --lines 20"
	// screen reads the input box to check that the prompt went in.
	screen = "pane read w2:p1J --source visible --format ansi"
	// shown is what tail keeps of pane-read.txt.
	shown = `zsh: command not found: cho | ~/code/spec-kanban main | ❯  echo kanban-rea""dy-n | kanban-ready-n | ❯ claude | nope | ~/code/spec-kanban main | ❯`
)

func TestStart(t *testing.T) {
	tests := []struct {
		name string
		out  map[string]string
		fail map[string]error
		want []string
	}{
		{
			name: "new tab",
			out:  map[string]string{"tab create": "tab-create.json"},
			fail: map[string]error{"agent get": notFound},
			want: []string{get, create, tfocus, probe, waits, launch, prompt, get, screen},
		},
		{
			name: "agent running: focus only",
			out:  map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-running.json"},
			want: []string{get, info, focus},
		},
		{
			name: "agent exited: restart in its tab",
			out:  map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-shell.json"},
			want: []string{get, info, tfocus, probe, waits, launch, prompt, get, screen},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &fakeHerdr{t: t, out: tt.out, fail: tt.fail}
			if err := Start(proj, change, "claude", "/opsx:apply "+change, off, h.run, fakeList("other", change), noGit); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(h.calls, tt.want) {
				t.Errorf("herdr calls\n got %q\nwant %q", h.calls, tt.want)
			}
		})
	}
}

func TestPrepare(t *testing.T) {
	tests := []struct {
		name     string
		out      map[string]string
		fail     map[string]error
		want     []string
		wantPane string
		wantTab  string
	}{
		{"new tab, not focused", map[string]string{"tab create": "tab-create.json"}, map[string]error{"agent get": notFound}, []string{get, create}, "w2:p1J", "w2:tG"},
		{"agent running: focus only", map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-running.json"}, nil, []string{get, info, focus}, "", ""},
		{"agent exited: its tab, not focused", map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-shell.json"}, nil, []string{get, info}, "w2:p1J", "w2:tG"},
		{"node-based agent running: focus only", map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-node.json"}, nil, []string{get, info, focus}, "", ""},
		{"other program in the foreground: focus only", map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-other.json"}, nil, []string{get, info, focus}, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &fakeHerdr{t: t, out: tt.out, fail: tt.fail}
			pane, tab, err := Prepare(proj, change, off, h.run, src, noGit)
			if err != nil {
				t.Fatal(err)
			}
			if pane != tt.wantPane || tab != tt.wantTab {
				t.Errorf("got pane %q tab %q, want %q %q", pane, tab, tt.wantPane, tt.wantTab)
			}
			if !reflect.DeepEqual(h.calls, tt.want) {
				t.Errorf("herdr calls\n got %q\nwant %q", h.calls, tt.want)
			}
		})
	}
}

func TestKind(t *testing.T) {
	codex, err := os.ReadFile(filepath.Join("..", "..", "testdata", "herdr", "agent-get-codex.json"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, configured, pane, out string
		err                         error
		want                        string
		wantCalls                   []string
	}{
		{"configured kind wins without herdr", "gemini", "w1:p1", string(codex), nil, "gemini", nil},
		{"no pane", "", "", string(codex), nil, "claude", nil},
		{"agent in the pane", "", "w1:p1", string(codex), nil, "codex", []string{"agent get w1:p1"}},
		{"no agent in the pane", "", "w1:p1", "", notFound, "claude", []string{"agent get w1:p1"}},
		{"herdr error", "", "w1:p1", "", errors.New("herdr: not found"), "claude", []string{"agent get w1:p1"}},
		{"unparsable output", "", "w1:p1", "not json", nil, "claude", []string{"agent get w1:p1"}},
		{"kind herdr cannot start", "", "w1:p1", `{"result":{"agent":{"agent":"aider"}}}`, nil, "claude", []string{"agent get w1:p1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls []string
			run := func(args ...string) ([]byte, error) {
				calls = append(calls, strings.Join(args, " "))
				return []byte(tt.out), tt.err
			}
			if got := Kind(tt.configured, tt.pane, run); got != tt.want {
				t.Errorf("Kind = %q, want %q", got, tt.want)
			}
			if !reflect.DeepEqual(calls, tt.wantCalls) {
				t.Errorf("herdr calls %q, want %q", calls, tt.wantCalls)
			}
		})
	}
}

func TestLaunchKindAndPrompt(t *testing.T) {
	h := &fakeHerdr{t: t}
	if err := Launch(change, "codex", "/opsx-apply "+change+" with TDD", "w2:p1J", "w2:tG", h.run); err != nil {
		t.Fatal(err)
	}
	want := []string{tfocus, probe, waits, "agent start " + change + " --kind codex --pane w2:p1J --timeout 60000", "agent prompt " + change + " /opsx-apply " + change + " with TDD"}
	if !reflect.DeepEqual(h.calls, want) {
		t.Errorf("herdr calls\n got %q\nwant %q", h.calls, want)
	}
}

func TestLaunchPromptWithLeadingDash(t *testing.T) { // herdr reads the text positionally and rejects --
	var sent []string
	run := func(args ...string) ([]byte, error) {
		if args[1] == "prompt" {
			sent = args
		}
		return nil, nil
	}
	if err := Launch(change, "claude", "-x "+change, "w2:p1J", "w2:tG", run); err != nil {
		t.Fatal(err)
	}
	if want := []string{"agent", "prompt", change, "-x " + change}; !reflect.DeepEqual(sent, want) {
		t.Errorf("got %q, want %q", sent, want)
	}
}

func TestLaunch(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		fail  map[string]error
		want  []string
		wants string // substring of the error, "" for none
	}{
		{"focuses the tab, starts claude and sends the prompt", nil, []string{tfocus, probe, waits, launch, prompt, get, screen}, ""},
		{"tab focus", map[string]error{"tab focus": boom}, []string{tfocus}, "tab focus: boom"},
		{"claude not ready", map[string]error{"agent start": boom}, []string{tfocus, probe, waits, launch, read}, "claude did not become ready in tab \"m1-board-view\", the prompt was not sent: boom; pane shows: " + shown},
		{"claude not ready, pane unreadable", map[string]error{"agent start": boom, "pane read": errors.New("gone")}, []string{tfocus, probe, waits, launch, read}, "the prompt was not sent: boom; pane could not be read: gone"},
		{"prompt", map[string]error{"agent prompt": boom}, []string{tfocus, probe, waits, launch, prompt}, "but the prompt was not sent"},
		{"pane stays busy", map[string]error{"agent start": errBusy}, slices.Concat([]string{tfocus, probe, waits}, slices.Repeat([]string{launch}, 21), []string{read}), "herdr kept refusing the pane as busy in tab \"m1-board-view\", claude was not started and the prompt was not sent: " + errBusy.Error() + "; pane shows: " + shown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeTime(t)
			h := &fakeHerdr{t: t, out: map[string]string{"pane read": "pane-read.txt"}, fail: tt.fail}
			err := Launch(change, "claude", "/opsx:apply "+change, "w2:p1J", "w2:tG", h.run)
			if tt.wants == "" && err != nil || tt.wants != "" && (err == nil || !strings.Contains(err.Error(), tt.wants)) {
				t.Fatalf("want error with %q, got %v", tt.wants, err)
			}
			if !reflect.DeepEqual(h.calls, tt.want) {
				t.Errorf("herdr calls\n got %q\nwant %q", h.calls, tt.want)
			}
		})
	}
}

func TestStartRefusesAnotherProjectsAgent(t *testing.T) {
	h := &fakeHerdr{t: t, out: map[string]string{"agent get": "agent-get.json"}}
	err := Start(proj+"2", change, "claude", "/opsx:apply "+change, off, h.run, fakeList(change), noGit)
	if err == nil || !strings.Contains(err.Error(), change) || !strings.Contains(err.Error(), "already runs in "+proj) {
		t.Fatalf("want already-runs error naming the change and %s, got %v", proj, err)
	}
	if !reflect.DeepEqual(h.calls, []string{get}) {
		t.Errorf("want no focus, restart or tab, got %q", h.calls)
	}
}

func TestStartAgentWithoutCwd(t *testing.T) {
	h := &fakeHerdr{t: t, out: map[string]string{"agent get": "agent-get-no-cwd.json", "pane process-info": "process-info-running.json"}}
	if err := Start(proj, change, "claude", "/opsx:apply "+change, off, h.run, fakeList(change), noGit); err != nil {
		t.Fatalf("an unknown cwd must not refuse the agent: %v", err)
	}
	if !reflect.DeepEqual(h.calls, []string{get, info, focus}) {
		t.Errorf("want focus only, got %q", h.calls)
	}
}

func TestStartRejectsChangesThatAreNotOpen(t *testing.T) {
	h := &fakeHerdr{t: t}
	err := Start(proj, "m1-bord-view", "claude", "/opsx:apply m1-bord-view", off, h.run, fakeList(change), noGit)
	if err == nil || !strings.Contains(err.Error(), `"m1-bord-view" is not an open change`) {
		t.Fatalf("want not-open error, got %v", err)
	}
	if len(h.calls) != 0 {
		t.Errorf("herdr must not be called, got %q", h.calls)
	}
}

func TestStartOpenspecFails(t *testing.T) {
	h := &fakeHerdr{t: t}
	broken := fakeSource{err: errors.New("openspec: not found")}
	if err := Start(proj, change, "claude", "/opsx:apply "+change, off, h.run, broken, noGit); err == nil || len(h.calls) != 0 {
		t.Fatalf("want error and no herdr calls, got %v, %q", err, h.calls)
	}
}

func TestStartReportsFailingStep(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		fail  map[string]error
		wants []string // substrings of the error
		last  string   // last herdr call made
	}{
		{"herdr unreachable", map[string]error{"agent get": boom}, []string{"agent get", "boom"}, get},
		{"tab create", map[string]error{"agent get": notFound, "tab create": boom}, []string{"tab create", "boom"}, create},
		{"claude not ready", map[string]error{"agent get": notFound, "agent start": boom}, []string{"prompt was not sent", change, "boom", "pane shows: "}, read},
		{"prompt", map[string]error{"agent get": notFound, "agent prompt": boom}, []string{"prompt was not sent", change, "boom"}, prompt},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &fakeHerdr{t: t, out: map[string]string{"tab create": "tab-create.json"}, fail: tt.fail}
			err := Start(proj, change, "claude", "/opsx:apply "+change, off, h.run, fakeList(change), noGit)
			if err == nil {
				t.Fatal("want error")
			}
			for _, w := range tt.wants {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q lacks %q", err, w)
				}
			}
			if got := h.calls[len(h.calls)-1]; got != tt.last {
				t.Errorf("last call %q, want %q", got, tt.last)
			}
		})
	}
}

func TestStartWithUnexpectedPaneState(t *testing.T) {
	tests := []struct {
		name  string
		out   map[string]string
		fail  map[string]error
		wants string
	}{
		{"process-info fails", map[string]string{"agent get": "agent-get.json"}, map[string]error{"pane process-info": errors.New("pane_not_found")}, "pane_not_found"},
		{"process-info without shell pid", map[string]string{"agent get": "agent-get.json"}, nil, "process-info"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &fakeHerdr{t: t, out: tt.out, fail: tt.fail}
			err := Start(proj, change, "claude", "/opsx:apply "+change, off, h.run, fakeList(change), noGit)
			if err == nil || !strings.Contains(err.Error(), tt.wants) {
				t.Fatalf("want error with %q, got %v", tt.wants, err)
			}
			if got := h.calls[len(h.calls)-1]; got != info {
				t.Errorf("must stop after process-info, last call %q", got)
			}
		})
	}
}

func TestRunning(t *testing.T) {
	list, err := os.ReadFile(filepath.Join("testdata", "herdr", "agent-list.json"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		project string
		out     string
		err     error
		want    map[string]string
		wantErr bool
	}{
		{"named agents in the project and below it, with their status", "/work/proj", string(list), nil,
			map[string]string{"m1-board-view": "working", "m2-card-detail": "blocked", "m3-sidebar-summary": "done"}, false},
		{"other projects and unnamed agents ignored", "/work/other", string(list), nil, map[string]string{"c1-rename": "idle"}, false},
		{"name prefix is not a subdirectory", "/work/pro", string(list), nil, map[string]string{}, false},
		{"trailing slash", "/work/project2/", string(list), nil, map[string]string{"f1-cache": "idle"}, false},
		{"empty list", "/work/proj", `{"id":"cli:agent:list","result":{"agents":[]}}`, nil, map[string]string{}, false},
		{"herdr error", "/work/proj", "", errors.New("herdr: not found"), nil, true},
		{"unparsable output", "/work/proj", "not json", nil, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls []string
			run := func(args ...string) ([]byte, error) {
				calls = append(calls, strings.Join(args, " "))
				return []byte(tt.out), tt.err
			}
			got, err := Running(tt.project, run, noGit)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			if !reflect.DeepEqual(calls, []string{"agent list"}) {
				t.Errorf("herdr calls %q, want one agent list", calls)
			}
		})
	}
}

// wt is the linked worktree of the Change, where herdr's fixtures put it.
const wt = "/Users/U758014/.herdr/worktrees/spec-kanban/" + change

// gitWith answers the calls worktree.List and worktree.Base make with porcelain listing the
// checkouts as path, branch pairs, origin/HEAD at origin/main and a local main, plus extra.
func gitWith(extra map[string]string, checkouts ...string) *fakeGit {
	list := ""
	for i := 0; i < len(checkouts); i += 2 {
		list += "worktree " + checkouts[i] + "\nHEAD 1234\nbranch refs/heads/" + checkouts[i+1] + "\n\n"
	}
	out := map[string]string{
		"rev-parse --show-prefix":                       "\n",
		"worktree list --porcelain":                     list,
		"symbolic-ref --short refs/remotes/origin/HEAD": "origin/main\n",
		"rev-parse --verify --quiet refs/heads/main":    "1234\n",
		"cat-file -e main:openspec/changes/" + change:   "",
	}
	for k, v := range extra {
		out[k] = v
	}
	return &fakeGit{out: out}
}

func TestPrepareWorktree(t *testing.T) {
	on := Worktree{On: true}
	var (
		wtCreate = "worktree create --cwd " + proj + " --branch " + change + " --base main --label " + change + " --no-focus"
		wtOpen   = "worktree open --cwd " + proj + " --path " + wt + " --label " + change + " --no-focus"
	)
	tests := []struct {
		name            string
		wt              Worktree
		git             *fakeGit
		out             map[string]string
		want            []string
		wantPane, wantT string
		wantGit         string // a git call that must have been made
	}{
		{"new worktree from the detected base", on, gitWith(nil, proj, "main"),
			map[string]string{"worktree create": "worktree-create.json"}, []string{get, wtCreate}, "w3:p1", "w3:t1",
			"cat-file -e main:openspec/changes/" + change},
		{"configured base", Worktree{On: true, Base: "release/2.x"},
			gitWith(map[string]string{"cat-file -e release/2.x:openspec/changes/" + change: ""}, proj, "main"),
			map[string]string{"worktree create": "worktree-create.json"},
			[]string{get, "worktree create --cwd " + proj + " --branch " + change + " --base release/2.x --label " + change + " --no-focus"}, "w3:p1", "w3:t1",
			"cat-file -e release/2.x:openspec/changes/" + change},
		{"existing branch without a checkout", on,
			gitWith(map[string]string{"rev-parse --verify --quiet refs/heads/" + change: "1234\n", "cat-file -e " + change + ":openspec/changes/" + change: ""}, proj, "main"),
			map[string]string{"worktree create": "worktree-create.json"},
			[]string{get, "worktree create --cwd " + proj + " --branch " + change + " --label " + change + " --no-focus"}, "w3:p1", "w3:t1",
			"cat-file -e " + change + ":openspec/changes/" + change},
		{"closed linked checkout: opened", on, gitWith(nil, proj, "main", wt, change),
			map[string]string{"worktree open": "worktree-open.json"}, []string{get, wtOpen}, "w3:p1", "w3:t1", ""},
		{"open linked checkout: new tab in it", on, gitWith(nil, proj, "main", wt, change),
			map[string]string{"worktree open": "worktree-open-already.json", "tab create": "tab-create.json"},
			[]string{get, wtOpen, "tab create --workspace w3 --cwd " + wt + " --label " + change + " --no-focus"}, "w2:p1J", "w2:tG", ""},
		{"Project's own checkout on the branch", on, gitWith(nil, proj, change),
			map[string]string{"tab create": "tab-create.json"}, []string{get, create}, "w2:p1J", "w2:tG", ""},
		{"no checkouts", on, &fakeGit{},
			map[string]string{"tab create": "tab-create.json"}, []string{get, create}, "w2:p1J", "w2:tG", ""},
		{"worktree off", off, gitWith(nil, proj, "main"),
			map[string]string{"tab create": "tab-create.json"}, []string{get, create}, "w2:p1J", "w2:tG", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &fakeHerdr{t: t, out: tt.out, fail: map[string]error{"agent get": notFound}}
			pane, tab, err := Prepare(proj, change, tt.wt, h.run, src, tt.git.run)
			if err != nil {
				t.Fatal(err)
			}
			if pane != tt.wantPane || tab != tt.wantT {
				t.Errorf("got pane %q tab %q, want %q %q", pane, tab, tt.wantPane, tt.wantT)
			}
			if !reflect.DeepEqual(h.calls, tt.want) {
				t.Errorf("herdr calls\n got %q\nwant %q", h.calls, tt.want)
			}
			if tt.wantGit != "" && !slices.Contains(tt.git.calls, tt.wantGit) {
				t.Errorf("git calls %q lack %q", tt.git.calls, tt.wantGit)
			}
			if !tt.wt.On && len(tt.git.calls) != 0 {
				t.Errorf("worktree off must not call git, got %q", tt.git.calls)
			}
			for _, c := range h.calls {
				if strings.Contains(c, "--trust-repository") || strings.HasPrefix(c, "worktree create") && strings.Contains(c, "--path") {
					t.Errorf("call %q must not trust the repository or set the worktree path", c)
				}
			}
		})
	}
}

func TestPrepareRecordsBase(t *testing.T) {
	boom := errors.New("boom")
	branch := map[string]string{"rev-parse --verify --quiet refs/heads/" + change: "1234\n", "cat-file -e " + change + ":openspec/changes/" + change: ""}
	tests := []struct {
		name string
		base string
		git  *fakeGit
		fail map[string]error
		want []string
	}{
		{"new branch from the detected base", "", gitWith(nil, proj, "main"), nil, []string{change + " main"}},
		{"new branch from the current branch", "",
			gitWith(map[string]string{"branch --show-current": "develop\n", "cat-file -e develop:openspec/changes/" + change: ""}, proj, "develop"),
			nil, []string{change + " develop"}},
		{"wave member", "wave-3", gitWith(map[string]string{"cat-file -e wave-3:openspec/changes/" + change: ""}, proj, "main"),
			nil, []string{change + " wave-3"}},
		{"existing branch", "", gitWith(branch, proj, "main"), nil, nil},
		{"linked checkout", "", gitWith(nil, proj, "main", wt, change), nil, nil},
		{"worktree create fails", "", gitWith(nil, proj, "main"), map[string]error{"worktree create": boom}, nil},
		{"detached without a default branch", "", &fakeGit{out: map[string]string{"rev-parse --show-prefix": "\n", // no current branch, origin/HEAD, main, master or develop
			"worktree list --porcelain": "worktree " + proj + "\nHEAD 1234\nbranch refs/heads/other\n\n", "cat-file -e HEAD:openspec/changes/" + change: ""}}, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			w := Worktree{On: true, Base: tt.base, Record: func(c, base string) { got = append(got, c+" "+base) }}
			fail := map[string]error{"agent get": notFound}
			maps.Copy(fail, tt.fail)
			h := &fakeHerdr{t: t, fail: fail, out: map[string]string{"worktree create": "worktree-create.json", "worktree open": "worktree-open.json"}}
			_, _, _ = Prepare(proj, change, w, h.run, src, tt.git.run)
			if !slices.Equal(got, tt.want) {
				t.Errorf("recorded %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPrepareRecordsBaseOnBrokenOutput(t *testing.T) { // herdr made the branch but its output has no worktree path
	git := gitWith(nil, proj, "main")
	h := &fakeHerdr{t: t, fail: map[string]error{"agent get": notFound}}
	run := func(args ...string) ([]byte, error) {
		if args[0] == "worktree" && args[1] == "create" {
			git.out["rev-parse --verify --quiet refs/heads/"+change] = "1234\n"
			return []byte("not json"), nil
		}
		return h.run(args...)
	}
	var got []string
	w := Worktree{On: true, Record: func(c, base string) { got = append(got, c+" "+base) }}
	if _, _, err := Prepare(proj, change, w, run, src, git.run); err == nil {
		t.Fatal("want the broken output to fail Start")
	}
	if want := []string{change + " main"}; !slices.Equal(got, want) {
		t.Errorf("recorded %q, want %q", got, want)
	}
}

func TestPrepareChangeNotOnBase(t *testing.T) {
	git := gitWith(nil, proj, "main")
	delete(git.out, "cat-file -e main:openspec/changes/"+change)
	h := &fakeHerdr{t: t, fail: map[string]error{"agent get": notFound}}
	_, _, err := Prepare(proj, change, Worktree{On: true}, h.run, src, git.run)
	if want := change + ` is not on main: commit it there, set base, or set "commit": true`; err == nil || err.Error() != want {
		t.Fatalf("got %v, want %s", err, want)
	}
	if !reflect.DeepEqual(h.calls, []string{get}) {
		t.Errorf("nothing may be created, herdr calls %q", h.calls)
	}
}

func TestPrepareCommitsPlan(t *testing.T) {
	const rel = "openspec/changes/" + change
	plan := map[string]string{
		"branch --show-current":                         "main\n",
		"status --porcelain -- " + rel:                  "?? " + rel + "/\n",
		"add -- " + rel:                                 "",
		"commit -m docs: plan " + change + " -- " + rel: "",
	}
	commit, check := "commit -m docs: plan "+change+" -- "+rel, "cat-file -e main:"+rel
	t.Run("committed before the check", func(t *testing.T) {
		git := gitWith(plan, proj, "main")
		h := &fakeHerdr{t: t, out: map[string]string{"worktree create": "worktree-create.json"}, fail: map[string]error{"agent get": notFound}}
		if _, _, err := Prepare(proj, change, Worktree{On: true, Commit: true}, h.run, src, git.run); err != nil {
			t.Fatal(err)
		}
		if i, j := slices.Index(git.calls, commit), slices.Index(git.calls, check); i < 0 || j < i {
			t.Errorf("git calls %q: want %q before %q", git.calls, commit, check)
		}
	})
	t.Run("commit off", func(t *testing.T) {
		git := gitWith(plan, proj, "main")
		h := &fakeHerdr{t: t, out: map[string]string{"worktree create": "worktree-create.json"}, fail: map[string]error{"agent get": notFound}}
		if _, _, err := Prepare(proj, change, Worktree{On: true}, h.run, src, git.run); err != nil {
			t.Fatal(err)
		}
		if slices.Contains(git.calls, commit) {
			t.Errorf("committed with commit off: %q", git.calls)
		}
	})
	t.Run("Change branch exists: nothing committed", func(t *testing.T) {
		extra := map[string]string{"rev-parse --verify --quiet refs/heads/" + change: "1234\n", "cat-file -e " + change + ":" + rel: ""}
		for k, v := range plan {
			extra[k] = v
		}
		git := gitWith(extra, proj, "main")
		h := &fakeHerdr{t: t, out: map[string]string{"worktree create": "worktree-create.json"}, fail: map[string]error{"agent get": notFound}}
		if _, _, err := Prepare(proj, change, Worktree{On: true, Commit: true}, h.run, src, git.run); err != nil {
			t.Fatal(err)
		}
		if slices.Contains(git.calls, commit) {
			t.Errorf("committed on the Change's branch: %q", git.calls)
		}
	})
	t.Run("commit fails: nothing created", func(t *testing.T) {
		git := gitWith(plan, proj, "main")
		delete(git.out, commit)
		h := &fakeHerdr{t: t, fail: map[string]error{"agent get": notFound}}
		if _, _, err := Prepare(proj, change, Worktree{On: true, Commit: true}, h.run, src, git.run); err == nil || err.Error() != "exit status 1" {
			t.Fatalf("got %v, want git's error", err)
		}
		if !reflect.DeepEqual(h.calls, []string{get}) {
			t.Errorf("nothing may be created, herdr calls %q", h.calls)
		}
	})
}

func TestPrepareAgentInCheckout(t *testing.T) {
	const project = "/work/spec-kanban" // agent-get.json's cwd is proj, a linked checkout here
	tests := []struct {
		name     string
		info     string
		want     []string
		wantPane string
	}{
		{"running: focused", "process-info-running.json", []string{get, info, focus}, ""},
		{"idle: its tab reused", "process-info-shell.json", []string{get, info}, "w2:p1J"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &fakeHerdr{t: t, out: map[string]string{"agent get": "agent-get.json", "pane process-info": tt.info}}
			pane, _, err := Prepare(project, change, Worktree{On: true}, h.run, src, gitWith(nil, project, "main", proj, change).run)
			if err != nil || pane != tt.wantPane || !reflect.DeepEqual(h.calls, tt.want) {
				t.Errorf("got pane %q, %v, calls %q; want pane %q, calls %q", pane, err, h.calls, tt.wantPane, tt.want)
			}
		})
	}
	t.Run("worktree off: still focused", func(t *testing.T) {
		h := &fakeHerdr{t: t, out: map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-running.json"}}
		if _, _, err := Prepare(project, change, off, h.run, src, gitWith(nil, project, "main", proj, change).run); err != nil || !reflect.DeepEqual(h.calls, []string{get, info, focus}) {
			t.Errorf("got %v, calls %q", err, h.calls)
		}
	})
	t.Run("outside the Project and its checkouts: refused", func(t *testing.T) {
		h := &fakeHerdr{t: t, out: map[string]string{"agent get": "agent-get.json"}}
		_, _, err := Prepare(project, change, Worktree{On: true}, h.run, src, gitWith(nil, project, "main", wt, change).run)
		if err == nil || !strings.Contains(err.Error(), "already runs in "+proj) || !reflect.DeepEqual(h.calls, []string{get}) {
			t.Errorf("want already-runs error and only agent get, got %v, %q", err, h.calls)
		}
	})
}

func TestRunningInCheckouts(t *testing.T) {
	list, err := os.ReadFile(filepath.Join("testdata", "herdr", "agent-list.json"))
	if err != nil {
		t.Fatal(err)
	}
	run := func(...string) ([]byte, error) { return list, nil }
	got, err := Running("/work/pro", run, gitWith(nil, "/work/pro", "main", "/work/proj", "m1-board-view").run) // /work/proj stands in for a linked checkout
	if want := map[string]string{"m1-board-view": "working", "m2-card-detail": "blocked", "m3-sidebar-summary": "done"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}

func TestWaiting(t *testing.T) {
	open := []work.Item{{Name: change, Phase: work.Review}}
	tests := []struct {
		name   string
		why    string
		agents map[string]string
		items  []work.Item
		want   bool
	}{
		{"Worker escalates", "escalation", map[string]string{change: "idle"}, open, true},
		{"stalled and done", "stall", map[string]string{change: "done"}, open, true},
		{"escalated and blocked", "escalation", map[string]string{change: "blocked"}, open, true},
		{"Watcher gone", "escalation", map[string]string{change: "working"}, open, false},
		{"Agent tab closed", "stall", map[string]string{"other": "idle"}, open, false},
		{"herdr unavailable hides an Escalation", "escalation", nil, open, false},
		{"herdr unavailable hides a Stall", "stall", nil, open, false},
		{"Handoff without a Main agent", "handoff", map[string]string{}, open, true},
		{"Handoff while herdr is unavailable", "handoff", nil, open, true},
		{"Handoff of an archived Change", "handoff", nil, []work.Item{{Name: change, Phase: work.Archived}}, false},
		{"Handoff of a Change that is gone", "handoff", nil, []work.Item{{Name: "other"}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Waiting(map[string]string{change: tt.why}, tt.agents, tt.items)
			if got[change] != tt.want || len(got) > 1 {
				t.Errorf("Waiting = %v, want %s: %v", got, change, tt.want)
			}
		})
	}
	if got := Waiting(nil, nil, open); len(got) != 0 {
		t.Errorf("no markers: got %v", got)
	}
}

func TestPrepareWorktreeFails(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name, fail string
		git        *fakeGit
	}{
		{"worktree create", "worktree create", gitWith(nil, proj, "main")},
		{"worktree open", "worktree open", gitWith(nil, proj, "main", wt, change)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &fakeHerdr{t: t, fail: map[string]error{"agent get": notFound, tt.fail: boom}}
			if _, _, err := Prepare(proj, change, Worktree{On: true}, h.run, src, tt.git.run); err == nil || !strings.Contains(err.Error(), tt.fail+": boom") {
				t.Errorf("want %s error, got %v", tt.fail, err)
			}
		})
	}
}

// recorder is the OpenSpec Source recording the dirs Prepare was called with; Prepare fails with err.
type recorder struct {
	work.Source
	dirs []string
	err  error
}

func (r *recorder) Prepare(dir, name string) error {
	if name != change {
		panic("Prepare for " + name)
	}
	r.dirs = append(r.dirs, dir)
	return r.err
}

func TestPrepareCallsSource(t *testing.T) {
	const project = "/work/spec-kanban" // agent-get.json's cwd is proj, a linked checkout here
	on := Worktree{On: true}
	tests := []struct {
		name    string
		project string
		wt      Worktree
		git     *fakeGit
		out     map[string]string
		fail    map[string]error
		want    []string // dirs Prepare got
	}{
		{"no checkouts", proj, on, &fakeGit{}, map[string]string{"tab create": "tab-create.json"}, map[string]error{"agent get": notFound}, []string{proj}},
		{"Project on the branch", proj, on, gitWith(nil, proj, change), map[string]string{"tab create": "tab-create.json"}, map[string]error{"agent get": notFound}, []string{proj}},
		{"worktree open", proj, on, gitWith(nil, proj, "main", wt, change), map[string]string{"worktree open": "worktree-open.json"}, map[string]error{"agent get": notFound}, []string{wt}},
		{"worktree already open", proj, on, gitWith(nil, proj, "main", wt, change),
			map[string]string{"worktree open": "worktree-open-already.json", "tab create": "tab-create.json"}, map[string]error{"agent get": notFound}, []string{wt}},
		{"worktree create", proj, on, gitWith(nil, proj, "main"), map[string]string{"worktree create": "worktree-create.json"}, map[string]error{"agent get": notFound}, []string{wt}},
		{"worktree create without its path: the root pane's cwd", proj, on, gitWith(nil, proj, "main"),
			map[string]string{"worktree create": "worktree-create-no-path.json"}, map[string]error{"agent get": notFound}, []string{wt}},
		{"idle agent in the Project", proj, off, nil, map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-shell.json"}, nil, []string{proj}},
		{"idle agent in a checkout", project, on, gitWith(nil, project, "main", proj, change),
			map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-shell.json"}, nil, []string{proj}},
		{"idle agent in a checkout below the Project", "/Users/U758014/code", on, gitWith(nil, "/Users/U758014/code", "main", proj, "other"), // longest match wins
			map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-shell.json"}, nil, []string{proj}},
		{"idle agent without cwd", proj, off, nil, map[string]string{"agent get": "agent-get-no-cwd.json", "pane process-info": "process-info-shell.json"}, nil, []string{proj}},
		{"busy agent: only focused", proj, off, nil, map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-running.json"}, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			git := noGit
			if tt.git != nil {
				git = tt.git.run
			}
			h := &fakeHerdr{t: t, out: tt.out, fail: tt.fail}
			r := &recorder{Source: src}
			if _, _, err := Prepare(tt.project, change, tt.wt, h.run, r, git); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(r.dirs, tt.want) {
				t.Errorf("Prepare dirs %q, want %q", r.dirs, tt.want)
			}
		})
	}
}

func TestPrepareSourceFails(t *testing.T) {
	h := &fakeHerdr{t: t, out: map[string]string{"worktree create": "worktree-create.json"}, fail: map[string]error{"agent get": notFound}}
	r := &recorder{Source: src, err: errors.New("disk full")}
	pane, tab, err := Prepare(proj, change, Worktree{On: true}, h.run, r, gitWith(nil, proj, "main").run)
	if pane != "" || tab != "" || err == nil || err.Error() != "prepare "+change+" in "+wt+": disk full" {
		t.Errorf("got pane %q tab %q, %v", pane, tab, err)
	}
}

func TestStartFeatureName(t *testing.T) {
	const feature = "001-user-login-email"
	h := &fakeHerdr{t: t, out: map[string]string{"tab create": "tab-create.json"}, fail: map[string]error{"agent get": notFound}}
	if err := Start(proj, feature, "claude", "/speckit-implement", off, h.run, fakeList(feature), noGit); err != nil {
		t.Fatal(err)
	}
	want := []string{"agent get f-" + feature, "tab create --cwd " + proj + " --label " + feature + " --no-focus", tfocus, probe, waits,
		"agent start f-" + feature + " --kind claude --pane w2:p1J --timeout 60000", "agent prompt f-" + feature + " /speckit-implement", "agent get f-" + feature, screen}
	if !reflect.DeepEqual(h.calls, want) {
		t.Errorf("herdr calls\n got %q\nwant %q", h.calls, want)
	}
	h = &fakeHerdr{t: t, out: map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-running.json"}}
	if err := Start(proj, feature, "claude", "/speckit-implement", off, h.run, fakeList(feature), noGit); err != nil {
		t.Fatal(err)
	}
	if want := []string{"agent get f-" + feature, info, "agent focus f-" + feature}; !reflect.DeepEqual(h.calls, want) {
		t.Errorf("busy agent: herdr calls\n got %q\nwant %q", h.calls, want)
	}
}

func TestStartLongName(t *testing.T) {
	const long, agent = "update-a-change-from-its-base-branch", "update-a-change-from-its-302ef9"
	h := &fakeHerdr{t: t, out: map[string]string{"tab create": "tab-create.json"}, fail: map[string]error{"agent get": notFound}}
	if err := Start(proj, long, "claude", "/opsx:apply "+long, off, h.run, fakeList(long), noGit); err != nil {
		t.Fatal(err)
	}
	want := []string{"agent get " + agent, "tab create --cwd " + proj + " --label " + long + " --no-focus", tfocus, probe, waits,
		"agent start " + agent + " --kind claude --pane w2:p1J --timeout 60000", "agent prompt " + agent + " /opsx:apply " + long, "agent get " + agent, screen}
	if !reflect.DeepEqual(h.calls, want) {
		t.Errorf("herdr calls\n got %q\nwant %q", h.calls, want)
	}
	h = &fakeHerdr{t: t, out: map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-running.json"}}
	if err := Start(proj, long, "claude", "/opsx:apply "+long, off, h.run, fakeList(long), noGit); err != nil {
		t.Fatal(err)
	}
	if want := []string{"agent get " + agent, info, "agent focus " + agent}; !reflect.DeepEqual(h.calls, want) {
		t.Errorf("running agent: herdr calls\n got %q\nwant %q", h.calls, want)
	}
}

func TestRunLongName(t *testing.T) {
	const long, agent = "update-a-change-from-its-base-branch", "update-a-change-from-its-302ef9"
	h := &fakeHerdr{t: t, out: map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-running.json"}}
	if _, _, err := Run(proj, long, "/opsx:verify "+long, off, h.run, src, noGit); err != nil {
		t.Fatal(err)
	}
	if want := []string{"agent get " + agent, info, "agent prompt " + agent + " /opsx:verify " + long, tfocus}; !reflect.DeepEqual(h.calls, want) {
		t.Errorf("herdr calls\n got %q\nwant %q", h.calls, want)
	}
}

func TestRunningFeatureName(t *testing.T) {
	run := func(...string) ([]byte, error) {
		return []byte(`{"result":{"agents":[{"name":"f-001-a","cwd":"` + proj + `","agent_status":"idle"},{"name":"f-x","cwd":"` + proj + `","agent_status":"working"}]}}`), nil
	}
	got, err := Running(proj, run, noGit)
	if want := map[string]string{"f-001-a": "idle", "f-x": "working"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}

func TestRun(t *testing.T) {
	verify := "/opsx:verify " + change
	sent := "agent prompt " + change + " " + verify
	tests := []struct {
		name     string
		out      map[string]string
		fail     map[string]error
		want     []string
		wantPane string
		wantTab  string
		wantErr  string
	}{
		{"idle agent: prompt and focus its tab", map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-running.json"}, nil, []string{get, info, sent, tfocus}, "", "", ""},
		{"done agent: prompt and focus its tab", map[string]string{"agent get": "agent-get-done.json", "pane process-info": "process-info-running.json"}, nil, []string{get, info, sent, tfocus}, "", "", ""},
		{"working agent: nothing sent", map[string]string{"agent get": "agent-get-working.json", "pane process-info": "process-info-running.json"}, nil, []string{get, info}, "", "", change + " is working: wait until it is idle"},
		{"blocked agent: nothing sent", map[string]string{"agent get": "agent-get-blocked.json", "pane process-info": "process-info-running.json"}, nil, []string{get, info}, "", "", change + " is blocked: wait until it is idle"},
		{"agent exited: its tab", map[string]string{"agent get": "agent-get.json", "pane process-info": "process-info-shell.json"}, nil, []string{get, info}, "w2:p1J", "w2:tG", ""},
		{"no agent: new tab", map[string]string{"tab create": "tab-create.json"}, map[string]error{"agent get": notFound}, []string{get, create}, "w2:p1J", "w2:tG", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &fakeHerdr{t: t, out: tt.out, fail: tt.fail}
			pane, tab, err := Run(proj, change, verify, off, h.run, src, noGit)
			if tt.wantErr == "" && err != nil || tt.wantErr != "" && (err == nil || err.Error() != tt.wantErr) {
				t.Fatalf("err = %v, want %q", err, tt.wantErr)
			}
			if pane != tt.wantPane || tab != tt.wantTab {
				t.Errorf("got pane %q tab %q, want %q %q", pane, tab, tt.wantPane, tt.wantTab)
			}
			if !reflect.DeepEqual(h.calls, tt.want) {
				t.Errorf("herdr calls\n got %q\nwant %q", h.calls, tt.want)
			}
			var n interface{ Notice() bool }
			if busy := strings.HasSuffix(tt.wantErr, "wait until it is idle"); busy != (errors.As(err, &n) && n.Notice()) {
				t.Errorf("a busy agent is a notice for the Board, other errors are not: %v", err)
			}
		})
	}
}

func TestRunRefusesAnotherProjectsAgent(t *testing.T) {
	h := &fakeHerdr{t: t, out: map[string]string{"agent get": "agent-get.json"}}
	_, _, err := Run(proj+"2", change, "/opsx:verify "+change, off, h.run, src, noGit)
	if err == nil || !strings.Contains(err.Error(), "already runs in "+proj) || !reflect.DeepEqual(h.calls, []string{get}) {
		t.Errorf("want the already-runs error and no other call, got %v, %q", err, h.calls)
	}
}

func init() { nonce = func() string { return "n" } }

// counted makes the probes of t carry the nonces 1, 2, ...
func counted(t *testing.T) {
	old, i := nonce, 0
	nonce = func() string { i++; return strconv.Itoa(i) }
	t.Cleanup(func() { nonce = old })
}

func TestLaunchUnfocused(t *testing.T) {
	counted(t)
	h := &fakeHerdr{t: t}
	if err := LaunchUnfocused(change, "claude", "/opsx:apply "+change, "w2:p1J", h.run); err != nil {
		t.Fatal(err)
	}
	run1, wait1 := `pane run w2:p1J  echo kanban-rea""dy-1`, "pane wait-output w2:p1J --match kanban-ready-1 --timeout 2000"
	if want := []string{run1, wait1, launch, prompt, get, screen}; !reflect.DeepEqual(h.calls, want) {
		t.Errorf("herdr calls\n got %q\nwant %q", h.calls, want)
	}
}

func TestLaunchWaitsForPrompt(t *testing.T) {
	boom := errors.New("boom")
	run1, wait1 := `pane run w2:p1J  echo kanban-rea""dy-1`, "pane wait-output w2:p1J --match kanban-ready-1 --timeout 2000"
	run2, wait2 := `pane run w2:p1J  echo kanban-rea""dy-2`, "pane wait-output w2:p1J --match kanban-ready-2 --timeout 2000"
	t.Run("shell already at its prompt", func(t *testing.T) {
		counted(t)
		h := &fakeHerdr{t: t}
		if err := Launch(change, "claude", "/opsx:apply "+change, "w2:p1J", "w2:tG", h.run); err != nil {
			t.Fatal(err)
		}
		if want := []string{tfocus, run1, wait1, launch, prompt, get, screen}; !reflect.DeepEqual(h.calls, want) {
			t.Errorf("herdr calls\n got %q\nwant %q", h.calls, want)
		}
	})
	t.Run("unanswered probe is followed by one with a fresh nonce", func(t *testing.T) {
		counted(t)
		h := &fakeHerdr{t: t, fail: map[string]error{wait1: boom}}
		if err := Launch(change, "claude", "/opsx:apply "+change, "w2:p1J", "w2:tG", h.run); err != nil {
			t.Fatal(err)
		}
		if want := []string{tfocus, run1, wait1, run2, wait2, launch, prompt, get, screen}; !reflect.DeepEqual(h.calls, want) {
			t.Errorf("herdr calls\n got %q\nwant %q", h.calls, want)
		}
	})
	t.Run("shell never reaches its prompt", func(t *testing.T) {
		counted(t)
		h := &fakeHerdr{t: t, out: map[string]string{"pane read": "pane-read.txt"}, fail: map[string]error{"pane wait-output": boom}}
		err := Launch(change, "claude", "/opsx:apply "+change, "w2:p1J", "w2:tG", h.run)
		if want := `shell did not reach its prompt in tab "m1-board-view": boom; pane shows: ` + shown; err == nil || err.Error() != want {
			t.Errorf("error\n got %v\nwant %s", err, want)
		}
		// tab focus, 30 probes of two calls, pane read
		if len(h.calls) != 62 || h.calls[59] != `pane run w2:p1J  echo kanban-rea""dy-30` || h.calls[61] != read {
			t.Errorf("want 30 probes, then the pane read and no agent start; got %d calls ending in %q", len(h.calls), h.calls[max(0, len(h.calls)-3):])
		}
	})
	t.Run("pane gone", func(t *testing.T) {
		counted(t)
		h := &fakeHerdr{t: t, fail: map[string]error{"pane run": boom}}
		err := Launch(change, "claude", "/opsx:apply "+change, "w2:p1J", "w2:tG", h.run)
		if err == nil || err.Error() != "pane run: boom" {
			t.Errorf("want herdr's error, got %v", err)
		}
		if want := []string{tfocus, run1}; !reflect.DeepEqual(h.calls, want) {
			t.Errorf("herdr calls\n got %q\nwant %q", h.calls, want)
		}
	})
}

func TestTail(t *testing.T) {
	h := &fakeHerdr{t: t, out: map[string]string{"pane read": "pane-read.txt"}}
	if got, want := tail("w2:p1J", h.run), "; pane shows: "+shown; got != want || !reflect.DeepEqual(h.calls, []string{read}) {
		t.Errorf("tail\n got %q\nwant %q\ncalls %q", got, want, h.calls)
	}
	h = &fakeHerdr{t: t, fail: map[string]error{"pane read": errors.New("gone")}}
	if got, want := tail("w2:p1J", h.run), "; pane could not be read: gone"; got != want {
		t.Errorf("tail = %q, want %q", got, want)
	}
}

func TestSubmitted(t *testing.T) {
	const text = "/opsx:propose wenn noch eine zweite Zeile" // its first 20 characters start pane-read-claude-lines.txt's box
	screen, enter := "pane read w2:p1J --source visible --format ansi", "pane send-keys w2:p1J enter"
	check := []string{get, screen}
	polls := func(n int) []string { return slices.Repeat(check, n) }
	then := func(n int, a, b any) []any { return append(slices.Repeat([]any{a}, n), b) } // a n times, then b
	stuck := slices.Concat(polls(5), []string{enter}, polls(2), []string{enter}, polls(2), []string{enter}, polls(2))
	tests := []struct {
		name    string
		answers map[string][]any
		want    []string
		wantErr string
	}{
		{"taken at once", map[string][]any{get: {"agent-get-working.json"}}, []string{get}, ""},
		{"empty box", map[string][]any{screen: {"pane-read-claude-empty.txt"}}, check, ""},
		{"Enter needed once", map[string][]any{screen: then(5, "pane-read-claude-lines.txt", "pane-read-claude-placeholder.txt")},
			slices.Concat(polls(5), []string{enter}, check), ""},
		{"working after Enter", map[string][]any{get: then(5, "agent-get-watched.json", "agent-get-working.json"), screen: {"pane-read-claude-lines.txt"}},
			slices.Concat(polls(5), []string{enter, get}), ""},
		{"still stuck", map[string][]any{screen: {"pane-read-claude-lines.txt"}, read: {"pane-read.txt"}},
			append(stuck, read), "the prompt was typed but not submitted in tab " + change + "; pane shows: " + shown},
		{"other text", map[string][]any{screen: {"pane-read-claude-one-line.txt"}}, check, ""},
		{"no box", map[string][]any{screen: {"pane-read-claude-dialog.txt"}}, check, ""},
		{"read error", map[string][]any{screen: {notFound}}, check, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeTime(t)
			h := &script{t: t, answers: tt.answers}
			err := submitted(h.run, change, "w2:p1J", text)
			if tt.wantErr == "" && err != nil || tt.wantErr != "" && (err == nil || err.Error() != tt.wantErr) {
				t.Fatalf("err = %v, want %q", err, tt.wantErr)
			}
			if !reflect.DeepEqual(h.calls, tt.want) {
				t.Errorf("herdr calls\n got %q\nwant %q", h.calls, tt.want)
			}
		})
	}
}

// errBusy is herdr's refusal of agent start in a pane whose shell is not back at its prompt.
var errBusy = errors.New(`herdr agent start: exit status 1: {"error":{"code":"agent_pane_busy","message":"agent target pane w2:p1J is not an available shell"}}`)

func TestStartAgent(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name     string
		errs     []error // the result of each agent start in turn; nil once they run out
		calls    int
		waited   time.Duration
		wantBusy bool
		wantErr  error
	}{
		{"accepted at once", nil, 1, 0, false, nil},
		{"busy once, then accepted", []error{errBusy}, 2, 250 * time.Millisecond, false, nil},
		{"busy for 5 s", slices.Repeat([]error{errBusy}, 100), 21, 5 * time.Second, true, errBusy},
		{"other error not retried", []error{boom}, 1, 0, false, boom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeTime(t)
			var calls []string
			run := func(args ...string) ([]byte, error) {
				calls = append(calls, strings.Join(args, " "))
				if len(calls) <= len(tt.errs) {
					return nil, tt.errs[len(calls)-1]
				}
				return nil, nil
			}
			start := now()
			gotBusy, err := startAgent(run, change, "copilot", "w2:p1J", "--", "--resume=abc")
			if err != tt.wantErr || gotBusy != tt.wantBusy {
				t.Errorf("got busy %v, error %v; want %v, %v", gotBusy, err, tt.wantBusy, tt.wantErr)
			}
			want := slices.Repeat([]string{"agent start " + change + " --kind copilot --pane w2:p1J --timeout 60000 -- --resume=abc"}, tt.calls)
			if !reflect.DeepEqual(calls, want) {
				t.Errorf("herdr calls\n got %q\nwant %q", calls, want)
			}
			if waited := now().Sub(start); waited != tt.waited {
				t.Errorf("waited %v, want %v", waited, tt.waited)
			}
		})
	}
}

func TestStages(t *testing.T) {
	open := []work.Item{{Name: change, Phase: work.Review}}
	review := work.Stage{Name: "review", Round: 2}
	handoff := work.Stage{Name: "handoff", Round: 2}
	tests := []struct {
		name   string
		rec    work.Stage
		agents map[string]string
		items  []work.Item
		want   *work.Stage // nil: not shown
	}{
		{"Agent at work", review, map[string]string{change: "working"}, open, &review},
		{"Agent idle", review, map[string]string{change: "idle"}, open, &review},
		{"Agent tab closed", review, map[string]string{"other": "idle"}, open, &work.Stage{Name: "review", Round: 2, Stopped: true}},
		{"herdr unavailable", review, nil, open, &review},
		{"Handed off without an agent", handoff, map[string]string{}, open, &handoff},
		{"Archived", handoff, nil, []work.Item{{Name: change, Phase: work.Archived}}, nil},
		{"Change gone", review, map[string]string{change: "working"}, []work.Item{{Name: "other"}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Stages(map[string]work.Stage{change: tt.rec}, tt.agents, tt.items)
			s, ok := got[change]
			if ok != (tt.want != nil) || ok && s != *tt.want || len(got) > 1 {
				t.Errorf("Stages = %v, want %v", got, tt.want)
			}
		})
	}
	long := "update-a-change-from-its-base-branch" // its agent has a shortened name
	recs := map[string]work.Stage{long: {Name: "fix", Round: 1}}
	items := []work.Item{{Name: long, Phase: work.Archived}, {Name: long, Phase: work.InProgress}} // archived under the same name
	if got := Stages(recs, map[string]string{herdr.AgentName(long): "working"}, items); got[long] != (work.Stage{Name: "fix", Round: 1}) {
		t.Errorf("agent under its shortened name: want current, got %v", got)
	}
	if got := Stages(nil, nil, open); len(got) != 0 {
		t.Errorf("no records: got %v", got)
	}
}
