package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zeotyn/spec-kanban/internal/herdrconf"
)

var setupNow = time.Date(2026, 11, 30, 12, 34, 56, 0, time.UTC)

// fakeHerdr records the herdr commands and fails those named in fail, as "<command>" for every call
// or "<command> <n>" for the nth.
func fakeHerdr(calls *[]string, fail map[string]string) func(args ...string) ([]byte, error) {
	return func(args ...string) ([]byte, error) {
		cmd := strings.Join(args, " ")
		*calls = append(*calls, cmd)
		n := 0
		for _, c := range *calls {
			if c == cmd {
				n++
			}
		}
		msg, ok := fail[cmd]
		if !ok {
			msg, ok = fail[fmt.Sprint(cmd, " ", n)]
		}
		if ok {
			return []byte("config: issues found\n" + msg + "\n"), errors.New("exit status 1")
		}
		return []byte("config: ok\n"), nil
	}
}

func TestSetup(t *testing.T) {
	want, _ := herdrconf.Apply("")
	backup := ".bak-spec-kanban-20261130-123456"

	t.Run("missing file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "herdr", "config.toml")
		var calls []string
		var out strings.Builder
		if err := setup(path, &out, fakeHerdr(&calls, nil), setupNow); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(path); string(b) != want {
			t.Errorf("file:\n%s", b)
		}
		if !reflect.DeepEqual(calls, []string{"config check", "config check", "server reload-config"}) {
			t.Errorf("herdr calls %q", calls)
		}
		if _, err := os.Stat(path + backup); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("backup of a missing file: %v", err)
		}
		if !strings.Contains(out.String(), "added") {
			t.Errorf("report:\n%s", out.String())
		}
	})

	t.Run("existing file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.toml")
		os.WriteFile(path, []byte("# mine\n"), 0o600)
		var calls []string
		var out strings.Builder
		if err := setup(path, &out, fakeHerdr(&calls, nil), setupNow); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(path + backup); string(b) != "# mine\n" {
			t.Errorf("backup %q", b)
		}
		if b, _ := os.ReadFile(path); !strings.HasPrefix(string(b), "# mine\n") {
			t.Errorf("file:\n%s", b)
		}
		if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
			t.Errorf("mode %v, want the file's own", info.Mode().Perm())
		}
		if !strings.Contains(out.String(), path+backup) {
			t.Errorf("report does not name the backup:\n%s", out.String())
		}
	})

	t.Run("second run", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "config.toml")
		os.WriteFile(path, []byte(want), 0o644)
		var calls []string
		var out strings.Builder
		if err := setup(path, &out, fakeHerdr(&calls, nil), setupNow); err != nil {
			t.Fatal(err)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 1 {
			t.Errorf("files %v, want no backup", entries)
		}
		if len(calls) != 0 {
			t.Errorf("herdr calls %q, want none", calls)
		}
		if strings.Contains(out.String(), "added") || !strings.Contains(out.String(), "already there") {
			t.Errorf("report:\n%s", out.String())
		}
	})

	t.Run("check fails", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.toml")
		os.WriteFile(path, []byte("# mine\n"), 0o644)
		var calls []string
		var out strings.Builder
		err := setup(path, &out, fakeHerdr(&calls, map[string]string{"config check 2": "invalid array"}), setupNow)
		if err == nil {
			t.Fatal("want an error")
		}
		if b, _ := os.ReadFile(path); string(b) != "# mine\n" {
			t.Errorf("not restored:\n%s", b)
		}
		if !strings.Contains(out.String(), "invalid array") {
			t.Errorf("report lacks the check's output:\n%s", out.String())
		}
		if !reflect.DeepEqual(calls, []string{"config check", "config check"}) {
			t.Errorf("herdr calls %q", calls)
		}
	})

	t.Run("check fails on a new file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.toml")
		var calls []string
		if err := setup(path, &strings.Builder{}, fakeHerdr(&calls, map[string]string{"config check 2": "invalid array"}), setupNow); err == nil {
			t.Fatal("want an error")
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("new file not removed: %v", err)
		}
	})

	t.Run("same issues as before", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.toml")
		os.WriteFile(path, []byte("[ui]\ntheme = \"x\"\n"), 0o644)
		var calls []string
		var out strings.Builder
		if err := setup(path, &out, fakeHerdr(&calls, map[string]string{"config check": "unknown config key ui.theme"}), setupNow); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(path); !strings.Contains(string(b), "sidebar_width") {
			t.Errorf("edit undone:\n%s", b)
		}
		if !strings.Contains(out.String(), "unknown config key ui.theme") {
			t.Errorf("report lacks the issues:\n%s", out.String())
		}
		if calls[len(calls)-1] != "server reload-config" {
			t.Errorf("herdr calls %q", calls)
		}
	})

	t.Run("reload fails", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.toml")
		var calls []string
		var out strings.Builder
		if err := setup(path, &out, fakeHerdr(&calls, map[string]string{"server reload-config": "no server"}), setupNow); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(path); string(b) != want {
			t.Errorf("edit undone:\n%s", b)
		}
		if !strings.Contains(out.String(), "no server") {
			t.Errorf("report lacks the reload failure:\n%s", out.String())
		}
	})
}

func TestHerdrConfigPath(t *testing.T) {
	t.Setenv("HERDR_CONFIG_PATH", "/x/c.toml")
	if p, _ := herdrConfigPath(); p != "/x/c.toml" {
		t.Errorf("path %q", p)
	}
	t.Setenv("HERDR_CONFIG_PATH", "")
	t.Setenv("HOME", "/home/u")
	if p, _ := herdrConfigPath(); p != "/home/u/.config/herdr/config.toml" {
		t.Errorf("path %q", p)
	}
}
