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

// Raw is one level's config file: nil for a key left out, an empty Hide for "hide": []. Encoding it
// writes only the keys set.
type Raw struct {
	Project      *string   `json:"project,omitzero"` // only in a Project config
	Agent        *string   `json:"agent,omitzero"`
	Prompt       *string   `json:"prompt,omitzero"`
	Instructions *string   `json:"instructions,omitzero"`
	Hide         *[]string `json:"hide,omitzero"`
	Worktree     *bool     `json:"worktree,omitzero"`
	Base         *string   `json:"base,omitzero"`
	Commit       *bool     `json:"commit,omitzero"`
	Source       *string   `json:"source,omitzero"`
	Wave         *RawWave  `json:"wave,omitzero"`
}

// RawWave is the wave object of a config file.
type RawWave struct {
	Size *int `json:"size,omitzero"`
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
func decode(b []byte) (Raw, error) {
	var r Raw
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return Raw{}, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return Raw{}, errors.New("data after the JSON object")
	}
	return r, nil
}

// build applies the rules to r on top of Default: Default and the problem when one breaks, the
// settings and errIgnored when prompt makes instructions ignored.
func build(r Raw) (Config, error) {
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
	for _, name := range deref(r.Hide) {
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
func (r Raw) over(p Raw) Raw {
	r.Agent = cmp.Or(p.Agent, r.Agent)
	r.Prompt = cmp.Or(p.Prompt, r.Prompt)
	r.Instructions = cmp.Or(p.Instructions, r.Instructions)
	r.Hide = cmp.Or(p.Hide, r.Hide)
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
		global = Raw{}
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

// read decodes the file at path; a missing file is an empty Raw, not found.
func read(path string) (r Raw, found bool, err error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Raw{}, false, nil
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

// errNoDir is the problem without a config directory.
var errNoDir = errors.New("no config directory: is herdr running?")

// path is the file of a level in dir: config.json, or the Project config of project when it is not "".
func path(dir, project string) string {
	if project == "" {
		return filepath.Join(dir, "config.json")
	}
	return filepath.Join(dir, "projects", hash(filepath.Clean(project))+".json")
}

// File is the file of a level in dir (see path), created together with its directory when missing:
// config.json as {}, a Project config holding only its project key. An error when dir is "".
func File(dir, project string) (string, error) {
	if dir == "" {
		return "", errNoDir
	}
	path := path(dir, project)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return path, nil
	}
	if err != nil {
		return "", err
	}
	if _, err := f.Write(encode(withProject(Raw{}, project))); err != nil {
		f.Close()
		return "", err
	}
	return path, f.Close()
}

// Levels reads the global config and the Project config of project in dir for the settings form, without
// their project key. A missing file is an empty level; a broken one too, with a warning naming it and the
// problem. An error when dir is "".
func Levels(dir, project string) (global, proj Raw, warn string, err error) {
	if dir == "" {
		return Raw{}, Raw{}, "", errNoDir
	}
	var warns []string
	global, err = level(dir, "")
	if err != nil {
		warns = append(warns, fmt.Sprintf("%s: %v", path(dir, ""), err))
	}
	if project != "" {
		if proj, err = level(dir, project); err != nil {
			warns = append(warns, fmt.Sprintf("%s: %v", path(dir, project), err))
		}
	}
	return global, proj, strings.Join(warns, "; "), nil
}

// level reads the file of a level (see path) without its project key; empty and the problem when broken.
func level(dir, project string) (Raw, error) {
	r, found, err := read(path(dir, project))
	switch {
	case err != nil:
	case !found:
	case project == "" && r.Project != nil:
		err = errors.New("project belongs in a Project config only")
	case project != "" && r.Project == nil:
		err = errors.New("project is missing")
	case project != "" && filepath.Clean(*r.Project) != filepath.Clean(project):
		err = fmt.Errorf("project is %q", *r.Project)
	default:
		if _, err = build(r); errors.Is(err, errIgnored) {
			err = nil
		}
	}
	if err != nil {
		return Raw{}, err
	}
	r.Project = nil
	return r, nil
}

// Save writes r as the file of a level in dir (see path) with only its set keys, atomically, creating
// the directory. A broken file is first copied to <file>.bak. An empty Project level removes its file.
// An invalid r is refused.
func Save(dir, project string, r Raw) error {
	if dir == "" {
		return errNoDir
	}
	if r.Wave != nil && r.Wave.Size == nil {
		r.Wave = nil
	}
	r.Project = nil
	if _, err := build(r); err != nil && !errors.Is(err, errIgnored) {
		return err
	}
	link := path(dir, project)
	path := link
	if p, err := filepath.EvalSymlinks(link); err == nil {
		path = p // write a symlinked file's target, so the link stays
	}
	mode := fs.FileMode(0o644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	if _, err := level(dir, project); err != nil {
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(path+".bak", b, 0o644); err != nil {
			return err
		}
	}
	if project != "" && r == (Raw{}) {
		if err := os.Remove(link); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())             // no-op after a successful rename
	if err := tmp.Chmod(mode); err != nil { // CreateTemp makes it 0600
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(encode(withProject(r, project))); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// withProject is r with its project key for project, none when project is "".
func withProject(r Raw, project string) Raw {
	if project != "" {
		project = filepath.Clean(project)
		r.Project = &project
	}
	return r
}

// encode is r as indented JSON with a trailing newline.
func encode(r Raw) []byte {
	b, _ := json.MarshalIndent(r, "", "  ") // a Raw always encodes
	return append(b, '\n')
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
