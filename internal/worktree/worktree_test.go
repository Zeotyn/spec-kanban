package worktree

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

// fakeGit answers each call whose joined args start with a key; unknown calls fail.
type fakeGit struct {
	calls []string
	out   map[string]string
}

func (f *fakeGit) run(args ...string) ([]byte, error) {
	call := strings.Join(args, " ")
	f.calls = append(f.calls, call)
	if out, ok := f.out[call]; ok {
		return []byte(out), nil
	}
	return nil, errors.New("git " + call + ": exit status 1")
}

func fixture(t *testing.T) string {
	b, err := os.ReadFile("testdata/worktree-list.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestList(t *testing.T) {
	const prefix, list = "rev-parse --show-prefix", "worktree list --porcelain"
	tests := []struct {
		name  string
		out   map[string]string
		want  []Checkout
		calls []string
	}{
		{"top level", map[string]string{prefix: "\n", list: fixture(t)},
			[]Checkout{{"/work/proj", "main"}, {"/work/wt/proj/m1-board-view", "m1-board-view"}},
			[]string{prefix, list}},
		{"subdirectory", map[string]string{prefix: "internal/\n", list: fixture(t)}, nil, []string{prefix}},
		{"outside git", nil, nil, []string{prefix}},
		{"list fails", map[string]string{prefix: "\n"}, nil, []string{prefix, list}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &fakeGit{out: tt.out}
			got := List(g.run)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			if !reflect.DeepEqual(g.calls, tt.calls) {
				t.Errorf("calls %v, want %v", g.calls, tt.calls)
			}
		})
	}
}

func TestBase(t *testing.T) {
	const head = "symbolic-ref --short refs/remotes/origin/HEAD"
	ref := func(n string) string { return "rev-parse --verify --quiet refs/heads/" + n }
	cur := "branch --show-current"
	tests := []struct {
		name       string
		configured string
		out        map[string]string
		want       string
		calls      []string
	}{
		{"configured", "release", map[string]string{cur: "develop\n"}, "release", nil},
		{"current branch", "", map[string]string{cur: "feature\n", head: "origin/main\n", ref("main"): "x\n"},
			"feature", []string{cur}},
		{"origin head with local", "", map[string]string{cur: "\n", head: "origin/develop\n", ref("develop"): "x\n"},
			"develop", []string{cur, head, ref("develop")}},
		{"origin head without local", "", map[string]string{cur: "\n", head: "origin/develop\n"},
			"origin/develop", []string{cur, head, ref("develop")}},
		{"no origin head", "", map[string]string{cur: "\n", ref("master"): "x\n", ref("develop"): "x\n"},
			"master", []string{cur, head, ref("main"), ref("master")}},
		{"detached", "", map[string]string{cur: "\n"},
			"HEAD", []string{cur, head, ref("main"), ref("master"), ref("develop")}},
		{"git failing", "", nil,
			"HEAD", []string{cur, head, ref("main"), ref("master"), ref("develop")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &fakeGit{out: tt.out}
			if got := Base(tt.configured, g.run); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if !reflect.DeepEqual(g.calls, tt.calls) {
				t.Errorf("calls %v, want %v", g.calls, tt.calls)
			}
		})
	}
}
