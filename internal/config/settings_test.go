package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestSettings(t *testing.T) {
	var keys []string
	for _, s := range Settings {
		keys = append(keys, s.Key)
		if s.Label == "" || s.Help == "" {
			t.Errorf("%s: label %q, help %q", s.Key, s.Label, s.Help)
		}
	}
	want := []string{"agent", "worktree", "base", "commit", "source", "hide", "wave.size", "instructions", "prompt"}
	if !slices.Equal(keys, want) {
		t.Fatalf("keys %q, want %q", keys, want)
	}
	kinds := map[string]Kind{"agent": Choice, "worktree": Bool, "base": Choice, "commit": Bool, "source": Choice,
		"hide": Phases, "wave.size": Number, "instructions": Text, "prompt": Text}
	for _, s := range Settings {
		if s.Kind != kinds[s.Key] {
			t.Errorf("%s: kind %v, want %v", s.Key, s.Kind, kinds[s.Key])
		}
	}
	if got := Lookup("agent").Choices; !slices.Equal(got, append([]string{"automatic"}, Kinds...)) {
		t.Errorf("agent choices %q", got)
	}
	if got := Lookup("source").Choices; !slices.Equal(got, []string{"automatic", "openspec", "speckit"}) {
		t.Errorf("source choices %q", got)
	}
	if got := Lookup("base").Choices; !slices.Equal(got, []string{"current branch"}) {
		t.Errorf("base choices %q, the Board adds the branches", got)
	}
}

func TestGetSet(t *testing.T) {
	values := map[string]any{"agent": "codex", "worktree": false, "base": "develop", "commit": true, "source": "speckit",
		"hide": []string{"Archived"}, "wave.size": 3, "instructions": "with TDD", "prompt": "/x {change}"}
	var r Raw
	for _, s := range Settings {
		if got := r.Get(s.Key); got != nil {
			t.Errorf("%s: unset is nil, got %v", s.Key, got)
		}
		r.Set(s.Key, values[s.Key])
		if got := r.Get(s.Key); !reflect.DeepEqual(got, values[s.Key]) {
			t.Errorf("%s: got %v, want %v", s.Key, got, values[s.Key])
		}
	}
	for _, s := range Settings {
		r.Set(s.Key, nil)
	}
	if !reflect.DeepEqual(r, Raw{}) {
		t.Errorf("unsetting every key must leave an empty level, got %+v", r)
	}
}

func TestValue(t *testing.T) {
	global := Raw{Commit: ptr(true), Base: ptr("main")}
	project := Raw{Base: ptr("develop"), Hide: &[]string{}}
	tests := []struct {
		key    string
		want   any
		origin string
	}{
		{"base", "develop", "project"},
		{"commit", true, "global"},
		{"worktree", true, "default"},
		{"hide", []string{}, "project"},
		{"wave.size", 5, "default"},
		{"agent", "", "default"},
		{"prompt", "", "default"},
	}
	for _, tt := range tests {
		got, origin := Lookup(tt.key).Value(global, project)
		if !reflect.DeepEqual(got, tt.want) || origin != tt.origin {
			t.Errorf("%s: %v from %s, want %v from %s", tt.key, got, origin, tt.want, tt.origin)
		}
	}
	if got, origin := Lookup("base").Value(global, Raw{}); got != "main" || origin != "global" {
		t.Errorf("without a Project value: %v from %s", got, origin)
	}
}

func ptr[T any](v T) *T { return &v }

func TestSave(t *testing.T) {
	proj := "/work/shop"
	dir := filepath.Join(t.TempDir(), "spec-kanban")
	global := filepath.Join(dir, "config.json")
	projFile := filepath.Join(dir, "projects", hash(proj)+".json")
	read := func(path string) map[string]any {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		return m
	}

	if err := Save(dir, "", Raw{Commit: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	if got := read(global); !reflect.DeepEqual(got, map[string]any{"commit": true}) {
		t.Errorf("only set keys: %v", got)
	}
	if fi, err := os.Stat(global); err != nil || fi.Mode().Perm() != 0o644 {
		t.Errorf("a new file is 0644: %v", err)
	}
	if err := os.Chmod(global, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Save(dir, "", Raw{Commit: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(global); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("a saved file keeps its mode: %v", err)
	}
	if err := Save(dir, "", Raw{}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(global); strings.TrimSpace(string(b)) != "{}" {
		t.Errorf("an empty global level is {}, got %q", b)
	}

	if err := Save(dir, proj, Raw{Base: ptr("develop"), Hide: &[]string{}, Wave: &RawWave{}}); err != nil {
		t.Fatal(err)
	}
	if got := read(projFile); !reflect.DeepEqual(got, map[string]any{"project": proj, "base": "develop", "hide": []any{}}) {
		t.Errorf("the Project file keeps its project key and an empty hide: %v", got)
	}
	if cfg, err := LoadFor(dir, proj); err != nil || cfg.Base != "develop" {
		t.Errorf("a saved Project file must load: %+v, %v", cfg, err)
	}
	target := filepath.Join(t.TempDir(), "shop.json") // a Project file kept elsewhere, linked in
	if err := os.Rename(projFile, target); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, projFile); err != nil {
		t.Fatal(err)
	}
	if err := Save(dir, proj, Raw{Base: ptr("main")}); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(projFile); err != nil || fi.Mode()&os.ModeSymlink == 0 || read(target)["base"] != "main" {
		t.Errorf("a symlinked file stays a link and its target is written: %v", err)
	}
	if err := Save(dir, proj, Raw{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Errorf("emptying the Project level removes the link, not its target: %v", err)
	}
	if _, err := os.Lstat(projFile); !os.IsNotExist(err) {
		t.Errorf("an empty Project level removes its file: %v", err)
	}
	if err := Save(dir, proj, Raw{}); err != nil {
		t.Errorf("removing a missing Project file is no error: %v", err)
	}

	if err := os.WriteFile(global, []byte(`{"commit":`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Save(dir, "", Raw{Worktree: ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(global + ".bak"); string(b) != `{"commit":` {
		t.Errorf("a broken file is kept as .bak, got %q", b)
	}
	if got := read(global); !reflect.DeepEqual(got, map[string]any{"worktree": false}) {
		t.Errorf("saved over the broken file: %v", got)
	}
	if err := Save(dir, "", Raw{Commit: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(global + ".bak"); string(b) != `{"commit":` {
		t.Errorf("a sound file is not backed up, .bak %q", b)
	}

	if err := Save(dir, "", Raw{Prompt: ptr("go on")}); err == nil || !strings.Contains(err.Error(), "{change}") {
		t.Errorf("an invalid level must be refused: %v", err)
	}
	if got := read(global); !reflect.DeepEqual(got, map[string]any{"commit": true}) {
		t.Errorf("a refused level writes nothing: %v", got)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 3 { // config.json, config.json.bak, projects
		t.Errorf("no temp file may stay behind: %v", entries)
	}
	if err := Save("", "", Raw{}); err == nil {
		t.Error("no config directory must be an error")
	}
}

func TestLevels(t *testing.T) {
	proj := "/work/shop"
	dir := t.TempDir()
	if g, p, warn, err := Levels(dir, proj); err != nil || warn != "" || !reflect.DeepEqual(g, Raw{}) || !reflect.DeepEqual(p, Raw{}) {
		t.Errorf("no files: %+v %+v %q %v", g, p, warn, err)
	}
	if err := Save(dir, proj, Raw{Base: ptr("develop")}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"agent": "bash"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	g, p, warn, err := Levels(dir, proj)
	if err != nil || !reflect.DeepEqual(g, Raw{}) || !reflect.DeepEqual(p, Raw{Base: ptr("develop")}) {
		t.Errorf("levels %+v %+v, %v", g, p, err)
	}
	if !strings.Contains(warn, filepath.Join(dir, "config.json")) || !strings.Contains(warn, `"bash"`) {
		t.Errorf("a broken level warns with its file and problem: %q", warn)
	}
	if _, _, _, err := Levels("", proj); err == nil {
		t.Error("no config directory must be an error")
	}
}

func TestFileForProject(t *testing.T) {
	proj := "/work/shop"
	dir := t.TempDir()
	path, err := File(dir, proj)
	if err != nil || path != filepath.Join(dir, "projects", hash(proj)+".json") {
		t.Fatalf("File = %q, %v", path, err)
	}
	if cfg, err := LoadFor(dir, proj); err != nil || !reflect.DeepEqual(cfg, Default()) {
		t.Errorf("a created Project file must load as empty: %+v, %v", cfg, err)
	}
}
