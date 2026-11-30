package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/zeotyn/spec-kanban/internal/herdr"
	"github.com/zeotyn/spec-kanban/internal/herdrconf"
)

// herdrConfigPath is herdr's config file: HERDR_CONFIG_PATH, else ~/.config/herdr/config.toml.
func herdrConfigPath() (string, error) {
	if p := os.Getenv("HERDR_CONFIG_PATH"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".config", "herdr", "config.toml"), err
}

// setup adds spec-kanban's keybinding and sidebar config to herdr's config file at path, checks
// it with herdr and reloads it, and writes what it did to out. An existing file is backed up next
// to itself at now first, and restored when herdr's check fails with other issues than before.
func setup(path string, out io.Writer, run herdr.Runner, now time.Time) error {
	old, err := os.ReadFile(path)
	existed := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	src, items := herdrconf.Apply(string(old))
	fmt.Fprintln(out, "spec-kanban setup:", path)
	for _, it := range items {
		line := fmt.Sprintf("  %-14s %s", it.State, it.What)
		if it.Why != "" {
			line += ": " + it.Why
		}
		fmt.Fprintln(out, line)
	}
	if src == string(old) {
		fmt.Fprintln(out, "Nothing to change.")
		return nil
	}

	before, beforeErr := run("config", "check") // issues the user's config already has do not count
	mode := fs.FileMode(0o644)
	restore := func() error { return os.Remove(path) }
	if existed {
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		mode = info.Mode().Perm()
		backup := path + ".bak-spec-kanban-" + now.Format("20060102-150405")
		if err := os.WriteFile(backup, old, mode); err != nil {
			return err
		}
		fmt.Fprintln(out, "Backup:", backup)
		restore = func() error { return os.WriteFile(path, old, mode) }
	} else if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(src), mode); err != nil {
		return err
	}

	if check, err := run("config", "check"); err != nil {
		fmt.Fprint(out, string(check))
		if beforeErr == nil || string(check) != string(before) || err.Error() != beforeErr.Error() {
			if rerr := restore(); rerr != nil {
				return fmt.Errorf("%w; restoring %s failed: %v", err, path, rerr)
			}
			return fmt.Errorf("herdr rejected the edited config, so it was restored; apply herdr-config.toml by hand: %w", err)
		}
		fmt.Fprintln(out, "herdr config check reports the same issues as before the edit.")
	}
	if msg, err := run("server", "reload-config"); err != nil {
		fmt.Fprintf(out, "Reload failed, herdr reads the config on its next start: %s\n", strings.TrimSpace(string(msg)+" "+err.Error()))
		return nil
	}
	fmt.Fprintln(out, "Config checked and reloaded.")
	return nil
}

// waitKey shows prompt and waits until a key is pressed on stdin.
func waitKey(prompt string) {
	fmt.Print(prompt)
	fd := int(os.Stdin.Fd())
	if state, err := term.MakeRaw(fd); err == nil {
		defer term.Restore(fd, state)
	}
	os.Stdin.Read(make([]byte, 1))
}
