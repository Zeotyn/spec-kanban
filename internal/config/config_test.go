package config

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/zeotyn/spec-kanban/internal/source/openspec"
	"github.com/zeotyn/spec-kanban/internal/work"
)

func TestParse(t *testing.T) {
	def := Default()
	tests := []struct {
		name  string
		json  string
		want  Config
		wants string // substring of the error, "" for none
	}{
		{"empty object gives defaults", `{}`, Config{Worktree: true}, ""},
		{"worktree off", `{"worktree": false}`, Config{Prompt: def.Prompt}, ""},
		{"base kept", `{"base": "develop"}`, Config{Prompt: def.Prompt, Worktree: true, Base: "develop"}, ""},
		{"worktree as a string", `{"worktree": "no"}`, def, "worktree"},
		{"base empty", `{"base": ""}`, def, "base"},
		{"base as a number", `{"base": 1}`, def, "base"},
		{"commit on", `{"commit": true}`, Config{Worktree: true, Commit: true}, ""},
		{"commit as a string", `{"commit": "yes"}`, def, "commit"},
		{"agent kept", `{"agent": "codex"}`, Config{Agent: "codex", Prompt: def.Prompt, Worktree: true}, ""},
		{"prompt alone", `{"prompt": "/opsx:apply {change} with TDD"}`, Config{Prompt: "/opsx:apply {change} with TDD", Worktree: true}, ""},
		{"hide alone", `{"hide": ["Archived"]}`, Config{Prompt: def.Prompt, Hide: [5]bool{work.Archived: true}, Worktree: true}, ""},
		{"phase names ignore case", `{"hide": ["archived", "IN PROGRESS"]}`, Config{Prompt: def.Prompt, Hide: [5]bool{work.Archived: true, work.InProgress: true}, Worktree: true}, ""},
		{"agent with capital", `{"agent": "Codex"}`, def, `"Codex"`},
		{"agent unknown", `{"agent": "bash"}`, def, `"bash"`},
		{"agent empty", `{"agent": ""}`, def, `agent ""`},
		{"invalid JSON", `{"prompt":`, def, "unexpected EOF"},
		{"trailing data", `{} {"prompt": "x"}`, def, "after"},
		{"trailing brace", `{}}`, def, "after"},
		{"unknown key", `{"promt": "/opsx:apply {change}"}`, def, `"promt"`},
		{"wrong type", `{"hide": "Archived"}`, def, "hide"},
		{"prompt without change", `{"prompt": "go on"}`, def, "{change}"},
		{"empty prompt", `{"prompt": ""}`, def, "{change}"},
		{"unknown phase", `{"hide": ["Done"]}`, def, `"Done"`},
		{"all phases hidden", `{"hide": ["Draft", "Ready", "In Progress", "Review", "archived"]}`, def, "all"},
		{"source openspec", `{"source": "openspec"}`, Config{Worktree: true, Source: "openspec"}, ""},
		{"source speckit", `{"source": "speckit"}`, Config{Worktree: true, Source: "speckit"}, ""},
		{"source spec-kit", `{"source": "spec-kit"}`, def, `source "spec-kit"`},
		{"source empty", `{"source": ""}`, def, `source ""`},
		{"source as a number", `{"source": 1}`, def, "source"},
		{"instructions kept verbatim", `{"instructions": " with {change} "}`, Config{Worktree: true, Instructions: " with {change} "}, ""},
		{"instructions empty", `{"instructions": ""}`, Config{Worktree: true}, ""},
		{"instructions as a list", `{"instructions": ["with ponytail"]}`, def, "instructions"},
		{"instructions as a number", `{"instructions": 1}`, def, "instructions"},
		{"wave size kept", `{"wave": {"size": 3}}`, Config{Worktree: true, WaveSize: 3}, ""},
		{"wave without size", `{"wave": {}}`, Config{Worktree: true}, ""},
		{"wave size too small", `{"wave": {"size": 1}}`, def, "wave.size must be at least 2"},
		{"wave size not an integer", `{"wave": {"size": 2.5}}`, def, "size"},
		{"wave size as a string", `{"wave": {"size": "3"}}`, def, "size"},
		{"wave unknown key", `{"wave": {"sise": 3}}`, def, `"sise"`},
		{"project only in a Project config", `{"project": "/work/shop"}`, def, "project"},
		{"prompt and instructions: prompt kept", `{"prompt": "/opsx:apply {change} quickly", "instructions": "with ponytail", "hide": ["Archived"]}`,
			Config{Prompt: "/opsx:apply {change} quickly", Hide: [5]bool{work.Archived: true}, Worktree: true}, "instructions is ignored because prompt is set"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.json))
			if tt.wants == "" && err != nil || tt.wants != "" && (err == nil || !strings.Contains(err.Error(), tt.wants)) {
				t.Fatalf("want error with %q, got %v", tt.wants, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
			if p := got.PromptFor("m1", openspec.New(nil).Prompt("", "")); tt.wants != "" && got.Prompt == "" && p != "/opsx:apply m1" {
				t.Errorf("an invalid file must send the Source's prompt, got %q", p)
			}
		})
	}
}

func TestWave(t *testing.T) {
	if got := Default().Wave(); got != 5 {
		t.Errorf("default wave size %d, want 5", got)
	}
	if got := (Config{WaveSize: 3}).Wave(); got != 3 {
		t.Errorf("wave size %d, want 3", got)
	}
}

func TestLoad(t *testing.T) {
	write := func(t *testing.T, content string) string {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	t.Run("valid file", func(t *testing.T) {
		cfg, warn := Load(write(t, `{"prompt": "go {change}"}`))
		if warn != nil || cfg.Prompt != "go {change}" {
			t.Errorf("got %+v, %v", cfg, warn)
		}
	})
	t.Run("missing file: defaults, no warning", func(t *testing.T) {
		if cfg, warn := Load(t.TempDir()); warn != nil || !reflect.DeepEqual(cfg, Default()) {
			t.Errorf("got %+v, %v", cfg, warn)
		}
	})
	t.Run("no dir: defaults, no warning", func(t *testing.T) {
		if cfg, warn := Load(""); warn != nil || !reflect.DeepEqual(cfg, Default()) {
			t.Errorf("got %+v, %v", cfg, warn)
		}
	})
	t.Run("invalid content: defaults, warning naming the file", func(t *testing.T) {
		dir := write(t, `{"promt": "x"}`)
		cfg, warn := Load(dir)
		if !reflect.DeepEqual(cfg, Default()) || warn == nil || !strings.Contains(warn.Error(), filepath.Join(dir, "config.json")) || !strings.Contains(warn.Error(), "promt") {
			t.Errorf("got %+v, %v", cfg, warn)
		}
	})
	t.Run("prompt and instructions: settings kept, warning naming the file", func(t *testing.T) {
		dir := write(t, `{"prompt": "/opsx:apply {change} quickly", "instructions": "with ponytail", "hide": ["archived"]}`)
		cfg, warn := Load(dir)
		want := Config{Prompt: "/opsx:apply {change} quickly", Hide: [5]bool{work.Archived: true}, Worktree: true}
		if !reflect.DeepEqual(cfg, want) || warn == nil || !strings.Contains(warn.Error(), filepath.Join(dir, "config.json")) ||
			!strings.Contains(warn.Error(), "instructions is ignored because prompt is set") || strings.Contains(warn.Error(), "defaults") {
			t.Errorf("got %+v, %v", cfg, warn)
		}
		if got := cfg.PromptFor("m1", "/opsx:apply {change}"); got != "/opsx:apply m1 quickly" {
			t.Errorf("PromptFor = %q", got)
		}
	})
	t.Run("unreadable file: defaults, warning naming the file", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "config.json"), 0o755); err != nil { // a directory cannot be read as a file
			t.Fatal(err)
		}
		cfg, warn := Load(dir)
		if !reflect.DeepEqual(cfg, Default()) || warn == nil || !strings.Contains(warn.Error(), filepath.Join(dir, "config.json")) {
			t.Errorf("got %+v, %v", cfg, warn)
		}
	})
}

func TestLoadFor(t *testing.T) {
	const proj = "/work/shop"
	sum := sha256.Sum256([]byte(proj))
	projectFile := filepath.Join("projects", hex.EncodeToString(sum[:])[:16]+".json")
	tests := []struct {
		name, global, project string // "" for no file
		want                  Config
		warns                 []string // substrings of the warning; none for no warning
	}{
		{"no Project config", `{"commit": true}`, "", Config{Worktree: true, Commit: true}, nil},
		{"base for one Project", `{"commit": true}`, `{"project": "/work/shop", "base": "develop"}`, Config{Worktree: true, Commit: true, Base: "develop"}, nil},
		{"trailing slash in project", `{}`, `{"project": "/work/shop/", "base": "develop"}`, Config{Worktree: true, Base: "develop"}, nil},
		{"Project overrides one key", `{"instructions": "with TDD", "hide": ["archived"]}`, `{"project": "/work/shop", "hide": []}`,
			Config{Worktree: true, Instructions: "with TDD"}, nil},
		{"worktree back on", `{"worktree": false}`, `{"project": "/work/shop", "worktree": true}`, Config{Worktree: true}, nil},
		{"wave size alone", `{"wave": {"size": 4}, "base": "main"}`, `{"project": "/work/shop", "wave": {"size": 2}}`, Config{Worktree: true, Base: "main", WaveSize: 2}, nil},
		{"empty wave keeps the global size", `{"wave": {"size": 4}}`, `{"project": "/work/shop", "wave": {}}`, Config{Worktree: true, WaveSize: 4}, nil},
		{"prompt from the Project, instructions from global", `{"instructions": "with TDD"}`, `{"project": "/work/shop", "prompt": "/opsx:apply {change} fast"}`,
			Config{Worktree: true, Prompt: "/opsx:apply {change} fast"}, []string{projectFile, "instructions is ignored because prompt is set"}},
		{"prompt and instructions both global", `{"prompt": "go {change}", "instructions": "x"}`, `{"project": "/work/shop", "base": "dev"}`,
			Config{Worktree: true, Prompt: "go {change}", Base: "dev"}, []string{"config.json: instructions is ignored"}},
		{"Project clears global instructions: nothing ignored", `{"prompt": "go {change}", "instructions": "x"}`, `{"project": "/work/shop", "instructions": ""}`,
			Config{Worktree: true, Prompt: "go {change}"}, nil},
		{"broken global, Project prompt and instructions: both warned", `{"promt": "x"}`, `{"project": "/work/shop", "prompt": "go {change}", "instructions": "y"}`,
			Config{Worktree: true, Prompt: "go {change}"}, []string{"promt", projectFile + ": instructions is ignored"}},
		{"other Project with a broken rule: missing, no warning", `{"commit": true}`, `{"project": "/work/shop2", "prompt": "go"}`, Config{Worktree: true, Commit: true}, nil},
		{"other Project: missing", `{"commit": true}`, `{"project": "/work/shop2", "base": "develop"}`, Config{Worktree: true, Commit: true}, nil},
		{"missing project key", `{"commit": true}`, `{"base": "develop"}`, Config{Worktree: true, Commit: true}, []string{projectFile, "project"}},
		{"project not a string", `{"commit": true}`, `{"project": 1, "base": "develop"}`, Config{Worktree: true, Commit: true}, []string{projectFile, "project"}},
		{"typo in a Project config", `{"commit": true}`, `{"project": "/work/shop", "bse": "develop"}`, Config{Worktree: true, Commit: true}, []string{projectFile, `"bse"`}},
		{"rule broken in a Project config", `{"commit": true}`, `{"project": "/work/shop", "base": "develop", "prompt": "go"}`, Config{Worktree: true, Commit: true}, []string{projectFile, "{change}"}},
		{"invalid JSON in a Project config", `{"commit": true}`, `{"project":`, Config{Worktree: true, Commit: true}, []string{projectFile}},
		{"broken global, good Project config", `{"promt": "x"}`, `{"project": "/work/shop", "base": "develop"}`, Config{Worktree: true, Base: "develop"}, []string{"config.json", "promt"}},
		{"both broken", `{`, `{"project":`, Default(), []string{"config.json", projectFile}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for path, content := range map[string]string{"config.json": tt.global, projectFile: tt.project} {
				if content == "" {
					continue
				}
				if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, path)), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, path), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, warn := LoadFor(dir, proj)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
			if (warn != nil) != (len(tt.warns) > 0) {
				t.Fatalf("warning %v, want one with %q", warn, tt.warns)
			}
			for _, w := range tt.warns {
				if !strings.Contains(warn.Error(), w) {
					t.Errorf("warning %q lacks %q", warn, w)
				}
			}
			if warn != nil && strings.Contains(warn.Error(), "\n") {
				t.Errorf("warning %q spans lines; the Board shows one", warn)
			}
		})
	}
	t.Run("no dir: defaults, no warning", func(t *testing.T) {
		if cfg, warn := LoadFor("", proj); warn != nil || !reflect.DeepEqual(cfg, Default()) {
			t.Errorf("got %+v, %v", cfg, warn)
		}
	})
}

func TestPromptFor(t *testing.T) {
	src := openspec.New(nil)
	if got := Default().PromptFor("m1-board-view", src.Prompt("", "")); got != "/opsx:apply m1-board-view" {
		t.Errorf("default prompt %q", got)
	}
	cfg := Config{Prompt: "{change}: /opsx:apply {change}"}
	if got := cfg.PromptFor("m1", src.Prompt("", "")); got != "m1: /opsx:apply m1" {
		t.Errorf("custom prompt %q", got)
	}
	tests := []struct{ instructions, def, want string }{
		{"with ponytail", "/opsx:apply {change}", "/opsx:apply m1 with ponytail"},
		{"with ponytail", "/speckit.implement", "/speckit.implement with ponytail"},
		{"", "/opsx:apply {change}", "/opsx:apply m1"},
		{" for {change} ", "/speckit-implement", "/speckit-implement  for {change} "},
	}
	for _, tt := range tests {
		if got := (Config{Instructions: tt.instructions}).PromptFor("m1", tt.def); got != tt.want {
			t.Errorf("instructions %q, def %q: got %q, want %q", tt.instructions, tt.def, got, tt.want)
		}
	}
}

func TestDir(t *testing.T) {
	var calls []string
	tests := []struct {
		name, env, out string
		err            error
		want           string
		wantCalls      []string
	}{
		{"env wins", "/cfg", "/other\n", nil, "/cfg", nil},
		{"herdr fallback, trimmed", "", "/home/u/.config/herdr/plugins/config/spec-kanban\n", nil, "/home/u/.config/herdr/plugins/config/spec-kanban", []string{"plugin config-dir spec-kanban"}},
		{"herdr fails", "", "", errors.New("herdr: not found"), "", []string{"plugin config-dir spec-kanban"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HERDR_PLUGIN_CONFIG_DIR", tt.env)
			calls = nil
			run := func(args ...string) ([]byte, error) {
				calls = append(calls, strings.Join(args, " "))
				return []byte(tt.out), tt.err
			}
			if got := Dir(run); got != tt.want {
				t.Errorf("Dir = %q, want %q", got, tt.want)
			}
			if !reflect.DeepEqual(calls, tt.wantCalls) {
				t.Errorf("herdr calls %q, want %q", calls, tt.wantCalls)
			}
		})
	}
}

func TestFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "plugins", "spec-kanban")
	path, err := File(dir, "")
	if err != nil || path != filepath.Join(dir, "config.json") {
		t.Fatalf("File = %q, %v", path, err)
	}
	if b, _ := os.ReadFile(path); string(b) != "{}\n" {
		t.Errorf("a missing config must be created as {}, got %q", b)
	}
	if err := os.WriteFile(path, []byte(`{"commit": true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := File(dir, ""); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != `{"commit": true}` {
		t.Errorf("an existing config must stay, got %q", b)
	}
	if _, err := File("", ""); err == nil || !strings.Contains(err.Error(), "no config directory") {
		t.Errorf("without a dir: %v", err)
	}
}
