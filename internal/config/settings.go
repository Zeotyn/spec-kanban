package config

import (
	"slices"
)

// Kind is how the settings form edits a Setting's value.
type Kind int

const (
	Bool   Kind = iota // on/off
	Choice             // one of Choices; the first means unset
	Phases             // the Phases to hide, at least one shown
	Number             // at least 2
	Text               // free text, edited in $EDITOR
)

// Setting describes one key of a config file for the settings form. Its values are bool, string,
// []string or int by Kind, nil when unset.
type Setting struct {
	Key, Label, Help string
	Kind             Kind
	Choices          []string // Choice only: the unset entry first; base's branches come from the Board
	Default          any
}

// Settings lists every key in form order.
var Settings = []Setting{
	{"agent", "Agent", "The herdr agent kind Start opens. automatic uses the kind of the pane the Board was opened from.",
		Choice, append([]string{"automatic"}, Kinds...), ""},
	{"worktree", "Worktree", "on: Start opens each change in its own git worktree and branch. off: in the Project's checkout.",
		Bool, nil, true},
	{"base", "Base", "The branch a new worktree starts from and a finished change merges into. current branch is the branch checked out when Start runs.",
		Choice, []string{"current branch"}, ""},
	{"commit", "Commit plan", "on: Start commits a change's plan on the base before it creates the worktree, so the worktree has it.",
		Bool, nil, false},
	{"source", "Source", "Which tool's changes the Board shows when a Project has both. automatic means OpenSpec. Takes effect when the Board opens next.",
		Choice, []string{"automatic", "openspec", "speckit"}, ""},
	{"hide", "Hide", "Phases whose columns the Board does not show. ←/→ choose a Phase, space hides or shows it; one must stay shown.",
		Phases, nil, []string{}},
	{"wave.size", "Wave size", "The most changes a wave starts at once. ←/→ lower or raise it, at least 2.",
		Number, nil, 5},
	{"instructions", "Instructions", "Text Start appends to the Source's prompt, like with TDD. ⏎ edits it in $EDITOR.",
		Text, nil, ""},
	{"prompt", "Prompt", "Replaces the whole prompt Start sends; {change} stands for the change's name and is required. Unset uses the Source's prompt. ⏎ edits it in $EDITOR.",
		Text, nil, ""},
}

// Lookup is the Setting of key.
func Lookup(key string) Setting {
	return Settings[slices.IndexFunc(Settings, func(s Setting) bool { return s.Key == key })]
}

// Value is s's value as the project level sees it over global, and where it comes from: "project",
// "global" or "default".
func (s Setting) Value(global, project Raw) (any, string) {
	if v := project.Get(s.Key); v != nil {
		return v, "project"
	}
	if v := global.Get(s.Key); v != nil {
		return v, "global"
	}
	return s.Default, "default"
}

// Get is the value of key in r, nil when unset.
func (r Raw) Get(key string) any {
	switch key {
	case "agent":
		return val(r.Agent)
	case "worktree":
		return val(r.Worktree)
	case "base":
		return val(r.Base)
	case "commit":
		return val(r.Commit)
	case "source":
		return val(r.Source)
	case "hide":
		return val(r.Hide)
	case "wave.size":
		if r.Wave != nil {
			return val(r.Wave.Size)
		}
	case "instructions":
		return val(r.Instructions)
	case "prompt":
		return val(r.Prompt)
	}
	return nil
}

// Set sets key in r to v, unsets it when v is nil.
func (r *Raw) Set(key string, v any) {
	switch key {
	case "agent":
		r.Agent = to[string](v)
	case "worktree":
		r.Worktree = to[bool](v)
	case "base":
		r.Base = to[string](v)
	case "commit":
		r.Commit = to[bool](v)
	case "source":
		r.Source = to[string](v)
	case "hide":
		r.Hide = to[[]string](v)
	case "wave.size":
		r.Wave = nil
		if n := to[int](v); n != nil {
			r.Wave = &RawWave{Size: n}
		}
	case "instructions":
		r.Instructions = to[string](v)
	case "prompt":
		r.Prompt = to[string](v)
	}
}

// val is *p, nil when p is.
func val[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

// to points to a copy of v, nil when v is no T.
func to[T any](v any) *T {
	t, ok := v.(T)
	if !ok {
		return nil
	}
	return &t
}

// deref is *p, the zero value when p is nil.
func deref[T any](p *T) (v T) {
	if p != nil {
		v = *p
	}
	return v
}
