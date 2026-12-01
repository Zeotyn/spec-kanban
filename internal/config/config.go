// Package config reads the user settings from config.json in herdr's config dir for the plugin.
package config

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zeotyn/spec-kanban/internal/herdr"
	"github.com/zeotyn/spec-kanban/internal/work"
)

// Kinds: update from `herdr agent start --help`.
var Kinds = []string{"pi", "claude", "codex", "gemini", "cursor", "devin", "agy", "cline", "omp", "mastracode", "opencode", "copilot", "kimi", "kiro", "droid", "amp", "grok", "hermes", "kilo", "qodercli", "qwen", "letta", "maki", "muse"}

// Config holds the settings; an empty Agent means detect the kind from the invoking pane, Hide is
// indexed by Phase, an empty Base means detect the base of a new worktree, an empty Source means
// OpenSpec for a Project of both tools.
type Config struct {
	Agent        string
	Prompt       string
	Instructions string // appended to the Source's prompt; "" when unset or Prompt is set
	Hide         [5]bool
	Worktree     bool
	Base         string
	Commit       bool   // commit a Change's plan on the base before Start creates its worktree
	Source       string // "", "openspec" or "speckit"
	WaveSize     int    // wave.size; 0 when unset, see Wave
}

// Wave is the most Changes a wave holds: wave.size, 5 when unset.
func (c Config) Wave() int { return cmp.Or(c.WaveSize, 5) }

// Default is the config without a file; an empty Prompt means the Source's.
func Default() Config { return Config{Worktree: true} }

// PromptFor is the prompt Start sends for change: the configured one, else def (the Source's Prompt)
// followed by the Instructions.
func (c Config) PromptFor(change, def string) string {
	if c.Prompt != "" {
		return strings.ReplaceAll(c.Prompt, "{change}", change)
	}
	p := strings.ReplaceAll(def, "{change}", change)
	if c.Instructions != "" {
		p += " " + c.Instructions
	}
	return p
}

// errIgnored is the one problem Parse reports with the settings kept.
var errIgnored = errors.New("instructions is ignored because prompt is set")

// raw is a decoded config file: nil for a key left out, an empty Hide for "hide": [].
type raw struct {
	Project      *string  `json:"project"` // only in a Project config
	Agent        *string  `json:"agent"`
	Prompt       *string  `json:"prompt"`
	Instructions *string  `json:"instructions"`
	Hide         []string `json:"hide"`
	Worktree     *bool    `json:"worktree"`
	Base         *string  `json:"base"`
	Commit       *bool    `json:"commit"`
	Source       *string  `json:"source"`
	Wave         *struct {
		Size *int `json:"size"`
	} `json:"wave"`
}

// Parse decodes and validates a config file; on any problem it returns Default and the problem,
// except errIgnored, which comes with the parsed settings.
func Parse(b []byte) (Config, error) {
	r, err := decode(b)
	if err == nil && r.Project != nil {
		err = errors.New("project belongs in a Project config only")
	}
	if err != nil {
		return Default(), err
	}
	return build(r)
}

// decode reads a config file's JSON: unknown keys, wrong types and trailing data are errors.
func decode(b []byte) (raw, error) {
	var r raw
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return raw{}, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return raw{}, errors.New("data after the JSON object")
	}
	return r, nil
}

// build applies the rules to r on top of Default: Default and the problem when one breaks, the
// settings and errIgnored when prompt makes instructions ignored.
func build(r raw) (Config, error) {
	cfg := Default()
	if r.Agent != nil {
		if !slices.Contains(Kinds, *r.Agent) {
			return Default(), fmt.Errorf("agent %q is not a herdr agent kind", *r.Agent)
		}
		cfg.Agent = *r.Agent
	}
	if r.Prompt != nil {
		if !strings.Contains(*r.Prompt, "{change}") {
			return Default(), fmt.Errorf("prompt %q lacks {change}", *r.Prompt)
		}
		cfg.Prompt = *r.Prompt
	}
	for _, name := range r.Hide {
		p := work.Draft
		for p <= work.Archived && !strings.EqualFold(p.String(), name) {
			p++
		}
		if p > work.Archived {
			return Default(), fmt.Errorf("hide: unknown phase %q", name)
		}
		cfg.Hide[p] = true
	}
	if !slices.Contains(cfg.Hide[:], false) {
		return Default(), errors.New("hide: all phases hidden")
	}
	if r.Worktree != nil {
		cfg.Worktree = *r.Worktree
	}
	if r.Base != nil {
		if *r.Base == "" {
			return Default(), errors.New("base is empty")
		}
		cfg.Base = *r.Base
	}
	if r.Commit != nil {
		cfg.Commit = *r.Commit
	}
	if r.Source != nil {
		if *r.Source != "openspec" && *r.Source != "speckit" {
			return Default(), fmt.Errorf("source %q is not openspec or speckit", *r.Source)
		}
		cfg.Source = *r.Source
	}
	if r.Wave != nil && r.Wave.Size != nil {
		if *r.Wave.Size < 2 {
			return Default(), errors.New("wave.size must be at least 2")
		}
		cfg.WaveSize = *r.Wave.Size
	}
	if r.Instructions != nil && *r.Instructions != "" {
		if cfg.Prompt != "" {
			return cfg, errIgnored
		}
		cfg.Instructions = *r.Instructions
	}
	return cfg, nil
}

// over is r with every key p sets replaced by p's; wave.size counts as its own key.
func (r raw) over(p raw) raw {
	r.Agent = cmp.Or(p.Agent, r.Agent)
	r.Prompt = cmp.Or(p.Prompt, r.Prompt)
	r.Instructions = cmp.Or(p.Instructions, r.Instructions)
	if p.Hide != nil {
		r.Hide = p.Hide
	}
	r.Worktree = cmp.Or(p.Worktree, r.Worktree)
	r.Base = cmp.Or(p.Base, r.Base)
	r.Commit = cmp.Or(p.Commit, r.Commit)
	r.Source = cmp.Or(p.Source, r.Source)
	if p.Wave != nil && p.Wave.Size != nil {
		r.Wave = p.Wave
	}
	return r
}

// Load reads config.json in dir. A missing file or an empty dir gives Default and no warning,
// errIgnored the parsed settings and a warning naming the file, any other problem Default and a
// warning naming the file.
func Load(dir string) (Config, error) { return LoadFor(dir, "") }

// LoadFor is Load layered with the Project config of project in dir (none when project is ""): each
// key it sets wins over config.json. A Project config for another path counts as missing; a broken
// one is ignored with a warning naming it, joined to config.json's on one line.
func LoadFor(dir, project string) (Config, error) {
	if dir == "" {
		return Default(), nil
	}
	path := filepath.Join(dir, "config.json")
	global, _, err := read(path)
	if err == nil && global.Project != nil {
		err = errors.New("project belongs in a Project config only")
	}
	var warns []string
	if err == nil {
		_, err = build(global)
	}
	if err != nil && !errors.Is(err, errIgnored) {
		global = raw{}
		warns = append(warns, fmt.Sprintf("%s: %v, using defaults", path, err))
	}
	r, ignoredIn := global, path // the file whose prompt or instructions the layered settings take
	if project != "" {
		project = filepath.Clean(project)
		path := filepath.Join(dir, "projects", hash(project)+".json")
		p, found, err := read(path)
		switch {
		case err != nil:
		case !found, p.Project != nil && filepath.Clean(*p.Project) != project: // another Project's file
			found = false
		case p.Project == nil:
			err = errors.New("project is missing")
		default:
			_, err = build(p)
		}
		switch {
		case err != nil && !errors.Is(err, errIgnored):
			warns = append(warns, fmt.Sprintf("%s: %v, using the global settings", path, err))
		case found:
			r = global.over(p)
			if p.Prompt != nil || p.Instructions != nil {
				ignoredIn = path
			}
		}
	}
	cfg, err := build(r)
	if errors.Is(err, errIgnored) {
		warns = append(warns, fmt.Sprintf("%s: %v", ignoredIn, err))
	}
	if len(warns) > 0 {
		return cfg, errors.New(strings.Join(warns, "; "))
	}
	return cfg, nil
}

// read decodes the file at path; a missing file is an empty raw, not found.
func read(path string) (r raw, found bool, err error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return raw{}, false, nil
	}
	if err == nil {
		r, err = decode(b)
	}
	return r, true, err
}

// hash names the Project config of project, as internal/cache names its files.
func hash(project string) string {
	sum := sha256.Sum256([]byte(project))
	return hex.EncodeToString(sum[:])[:16]
}

// File is config.json in dir, created holding {} together with dir when missing; an error when dir is "".
func File(dir string) (string, error) {
	if dir == "" {
		return "", errors.New("no config directory: is herdr running?")
	}
	path := filepath.Join(dir, "config.json")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return path, nil
	}
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString("{}\n"); err != nil {
		f.Close()
		return "", err
	}
	return path, f.Close()
}

// Dir is HERDR_PLUGIN_CONFIG_DIR, or what herdr prints for the plugin outside plugin commands; "" when
// herdr fails.
func Dir(run herdr.Runner) string {
	if dir := os.Getenv("HERDR_PLUGIN_CONFIG_DIR"); dir != "" {
		return dir
	}
	out, err := run("plugin", "config-dir", "spec-kanban")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
