package cache

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zeotyn/spec-kanban/internal/herdr"
	"github.com/zeotyn/spec-kanban/internal/work"
)

const project = "/abs/project"

func TestDirUsesStateDir(t *testing.T) {
	t.Setenv("HERDR_PLUGIN_STATE_DIR", "/state")
	if got := Dir(); got != "/state" {
		t.Errorf("Dir() = %q, want /state", got)
	}
}

func TestDirFallsBackToUserCacheDir(t *testing.T) {
	t.Setenv("HERDR_PLUGIN_STATE_DIR", "")
	base, err := os.UserCacheDir()
	if err != nil {
		t.Skip("no user cache dir:", err)
	}
	if got, want := Dir(), filepath.Join(base, "spec-kanban"); got != want {
		t.Errorf("Dir() = %q, want %q", got, want)
	}
}

func writeFile(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name(project)), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadInvalid(t *testing.T) {
	for _, tc := range []struct{ name, content string }{
		{"invalid JSON", `{"version":3,`},
		{"version 1", `{"version":1,"project":"/abs/project","changes":[]}`},
		{"version 2", `{"version":2,"project":"/abs/project","changes":[]}`},
		{"other version", `{"version":4,"project":"/abs/project","changes":[]}`},
		{"other project", `{"version":3,"project":"/other","changes":[]}`},
		{"empty name", `{"version":3,"project":"/abs/project","changes":[{"name":"a"},{"name":""}]}`},
		{"phase after Archived", `{"version":3,"project":"/abs/project","changes":[{"name":"a","phase":5}]}`},
		{"negative phase", `{"version":3,"project":"/abs/project","changes":[{"name":"a","phase":-1}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, tc.content)
			if got := Read(dir, project); got != nil {
				t.Errorf("Read = %v, want nil", got)
			}
		})
	}
}

func TestReadMissing(t *testing.T) {
	if got := Read(t.TempDir(), project); got != nil {
		t.Errorf("Read = %v, want nil", got)
	}
}

func TestReadEmptyDir(t *testing.T) {
	if got := Read("", project); got != nil {
		t.Errorf("Read = %v, want nil", got)
	}
}

func TestReadValidEmpty(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, `{"version":3,"project":"/abs/project","changes":[]}`)
	got := Read(dir, project)
	if got == nil || len(got) != 0 {
		t.Errorf("Read = %#v, want non-nil empty", got)
	}
}

func TestWriteNilReadsEmpty(t *testing.T) {
	dir := t.TempDir()
	if err := Write(dir, project, nil); err != nil {
		t.Fatal(err)
	}
	if got := Read(dir, project); got == nil || len(got) != 0 {
		t.Errorf("Read = %#v, want non-nil empty", got)
	}
}

func TestRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sub")
	want := []work.Item{
		{Name: "a", Total: 3, Modified: time.Date(2026, 10, 29, 12, 0, 0, 123e6, time.UTC),
			Phase: work.Ready, Artifacts: map[string]string{"proposal": "done"}, Stamp: "0123abcd", Dir: "/abs/wt"},
		{Name: "b", Done: 1, Total: 2, Modified: time.Date(2026, 10, 28, 8, 30, 0, 0, time.UTC), Phase: work.InProgress, Created: "2026-10-27"},
		{Name: "c", Phase: work.Archived, ArchivedOn: "2026-10-01"},
	}
	if err := Write(dir, project, want); err != nil {
		t.Fatal(err)
	}
	if got := Read(dir, project); !reflect.DeepEqual(got, want) {
		t.Errorf("Read = %#v, want %#v", got, want)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != name(project) {
		t.Errorf("dir holds %v, want only %s", entries, name(project))
	}
}

func TestWriteUnwritable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	if err := Write(dir, project, nil); err == nil {
		t.Error("Write into read-only dir: want error")
	}
}

func TestWriteEmptyDir(t *testing.T) {
	if err := Write("", project, nil); err == nil {
		t.Error(`Write(""): want error`)
	}
}

func TestSession(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	s := herdr.Session{Agent: "claude", Kind: "id", Value: "abc"}
	if got := ReadSession(dir, project, "m1"); got != (herdr.Session{}) {
		t.Errorf("missing: got %v, want zero", got)
	}
	if err := WriteSession(dir, project, "m1", s); err != nil {
		t.Fatal(err)
	}
	if got := ReadSession(dir, project, "m1"); got != s {
		t.Errorf("round trip: got %v, want %v", got, s)
	}
	if got := ReadSession(dir, "/other", "m1"); got != (herdr.Session{}) {
		t.Errorf("other project: got %v, want zero", got)
	}
	newer := herdr.Session{Agent: "codex", Kind: "id", Value: "def"}
	if err := WriteSession(dir, "/other", "m1", newer); err != nil {
		t.Fatal(err)
	}
	if err := WriteSession(dir, project, "m1", newer); err != nil {
		t.Fatal(err)
	}
	if got := ReadSession(dir, project, "m1"); got != newer {
		t.Errorf("overwrite: got %v, want %v", got, newer)
	}
}

func TestSessionBroken(t *testing.T) {
	dir := t.TempDir()
	if err := WriteSession(dir, project, "m1", herdr.Session{Agent: "claude"}); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "sessions", "*", "m1"))
	if len(files) != 1 {
		t.Fatalf("want one session file, got %v", files)
	}
	if err := os.WriteFile(files[0], []byte(`{"agent":`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ReadSession(dir, project, "m1"); got != (herdr.Session{}) {
		t.Errorf("broken: got %v, want zero", got)
	}
}

func TestSessionEmptyDir(t *testing.T) {
	if err := WriteSession("", project, "m1", herdr.Session{Agent: "claude"}); err == nil {
		t.Error(`WriteSession(""): want error`)
	}
	if got := ReadSession("", project, "m1"); got != (herdr.Session{}) {
		t.Errorf(`ReadSession(""): got %v, want zero`, got)
	}
}

func TestMainPane(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if got, ok := ReadMain(dir, project, "m1"); got != "" || ok {
		t.Errorf("missing: got %q, %v", got, ok)
	}
	if err := WriteMain(dir, project, "m1", "w1:p1"); err != nil {
		t.Fatal(err)
	}
	if err := WriteMain(dir, "/other", "m1", "w1:p2"); err != nil {
		t.Fatal(err)
	}
	if got, ok := ReadMain(dir, project, "m1"); got != "w1:p1" || !ok {
		t.Errorf("round trip: got %q, %v", got, ok)
	}
	if got, _ := ReadMain(dir, "/other", "m1"); got != "w1:p2" {
		t.Errorf("other project: got %q", got)
	}
	if err := WriteMain(dir, project, "m1", ""); err != nil {
		t.Fatal(err)
	}
	if got, ok := ReadMain(dir, project, "m1"); got != "" || !ok {
		t.Errorf("an unknown pane is recorded as empty, got %q, %v", got, ok)
	}
	if got, ok := ReadMain("", project, "m1"); got != "" || ok {
		t.Errorf(`ReadMain(""): got %q, %v`, got, ok)
	}
	if err := WriteMain("", project, "m1", "w1:p1"); err == nil {
		t.Error(`WriteMain(""): want error`)
	}
}

func TestMainPaneUnreadable(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "mains", hash(project), "m1"), 0o755); err != nil { // a directory cannot be read as a file
		t.Fatal(err)
	}
	if got, ok := ReadMain(dir, project, "m1"); got != "" || ok {
		t.Errorf("unreadable: got %q, %v", got, ok)
	}
}

func TestBaseRecord(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if got, ok := ReadBase(dir, project, "m1"); got != "" || ok {
		t.Errorf("missing: got %q, %v", got, ok)
	}
	if got := ReadBases(dir, project); len(got) != 0 {
		t.Errorf("missing: got %v", got)
	}
	for _, w := range []struct{ project, change, ref string }{
		{project, "m1", "main"}, {project, "m1", "develop"}, {project, "m2", "wave-3"}, {"/other", "m1", "release/2.x"},
	} {
		if err := WriteBase(dir, w.project, w.change, w.ref); err != nil {
			t.Fatal(err)
		}
	}
	if got, ok := ReadBase(dir, project, "m1"); got != "develop" || !ok {
		t.Errorf("replaced: got %q, %v", got, ok)
	}
	if got, _ := ReadBase(dir, "/other", "m1"); got != "release/2.x" {
		t.Errorf("other project: got %q", got)
	}
	if err := os.MkdirAll(filepath.Join(dir, "bases", hash(project), "m3"), 0o755); err != nil { // a directory cannot be read as a file
		t.Fatal(err)
	}
	if got, ok := ReadBase(dir, project, "m3"); got != "" || ok {
		t.Errorf("unreadable: got %q, %v", got, ok)
	}
	if err := os.WriteFile(filepath.Join(dir, "bases", hash(project), "m4"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got, ok := ReadBase(dir, project, "m4"); got != "" || ok {
		t.Errorf("empty: got %q, %v", got, ok)
	}
	if got, want := ReadBases(dir, project), map[string]string{"m1": "develop", "m2": "wave-3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ReadBases = %v, want %v", got, want)
	}
	if _, ok := ReadBase("", project, "m1"); ok || ReadBases("", project) != nil || WriteBase("", project, "m1", "main") == nil {
		t.Error(`empty dir: want nothing and an error`)
	}
}

func TestMarks(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if got := ReadMarks(dir, project); len(got) != 0 {
		t.Errorf("missing: got %v", got)
	}
	for change, why := range map[string]string{"m1": "escalation", "m2": "stall", "m3": "handoff"} {
		if err := WriteMark(dir, project, change, why); err != nil {
			t.Fatal(err)
		}
	}
	if err := WriteMark(dir, "/other", "m1", "stall"); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"m1": "escalation", "m2": "stall", "m3": "handoff"}
	if got := ReadMarks(dir, project); !reflect.DeepEqual(got, want) {
		t.Errorf("ReadMarks = %v, want %v", got, want)
	}
	if got := ReadMarks(dir, "/other"); !reflect.DeepEqual(got, map[string]string{"m1": "stall"}) {
		t.Errorf("equally named Changes in two Projects must stay apart, got %v", got)
	}
	if err := WriteMark(dir, project, "m2", "escalation"); err != nil { // the newer reason wins
		t.Fatal(err)
	}
	ClearMark(dir, project, "m1")
	ClearMark(dir, project, "m1") // clearing twice does no harm
	if got := ReadMarks(dir, project); !reflect.DeepEqual(got, map[string]string{"m2": "escalation", "m3": "handoff"}) {
		t.Errorf("after clear and overwrite: %v", got)
	}
	marks := filepath.Join(dir, "attention", hash(project))
	if err := os.WriteFile(filepath.Join(marks, "broken"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(marks, "unknown"), []byte(`{"why":"bored"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ReadMarks(dir, project); len(got) != 2 {
		t.Errorf("a broken file and an unknown reason must be skipped, got %v", got)
	}
	if WriteMark(dir, project, "m4", "bored") == nil {
		t.Error("unknown reason: want an error")
	}
	if ReadMarks("", project) != nil || WriteMark("", project, "m1", "stall") == nil {
		t.Error(`empty dir: want nil and an error`)
	}
}

func TestUserDirIgnoresPluginStateDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("HERDR_PLUGIN_STATE_DIR", t.TempDir())
	base, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := UserDir(), filepath.Join(base, "spec-kanban"); got != want {
		t.Errorf("UserDir() = %q, want %q", got, want)
	}
}

func TestWaveBeforeM22(t *testing.T) { // no reasons, Handoff or watcher: zero values
	dir := filepath.Join(t.TempDir(), "state")
	if err := writeAtomic(waves(dir, project), "1.json", []byte(`{"project":"`+project+`","number":1,"members":["a","b"],"dropped":["b"]}`)); err != nil {
		t.Fatal(err)
	}
	got := ReadWaves(dir, project)
	if len(got) != 1 || got[0].Reasons != nil || got[0].HandedOff || got[0].Watcher != 0 || !reflect.DeepEqual(got[0].Dropped, []string{"b"}) {
		t.Errorf("got %+v", got)
	}
}

func TestWaves(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if got := ReadWaves(dir, project); got != nil {
		t.Errorf("missing: got %v", got)
	}
	w2 := Wave{Project: project, Number: 2, Branch: "wave-2", Path: "/wt/wave-2", Base: "main", Coordinator: "w2:p1", Main: "w1:p1",
		Members: []string{"f5-bar", "c4-foo"}, Dropped: []string{"c4-foo"}, Reasons: map[string]string{"c4-foo": "API conflicts"}, HandedOff: true, Watcher: 4242}
	w1 := Wave{Project: project, Number: 1, Branch: "wave-1", Path: "/wt/wave-1", Members: []string{"m1"}, Finished: true}
	other := Wave{Project: "/other", Number: 1, Branch: "wave-1", Path: "/wt2/wave-1", Members: []string{"x"}}
	for _, w := range []Wave{w2, w1, other} {
		if err := WriteWave(dir, w); err != nil {
			t.Fatal(err)
		}
	}
	if got := ReadWaves(dir, project); !reflect.DeepEqual(got, []Wave{w1, w2}) {
		t.Errorf("ReadWaves: got %+v", got)
	}
	if got, ok := FindWave(dir, 2, "/wt/wave-2/openspec"); !ok || !reflect.DeepEqual(got, w2) {
		t.Errorf("FindWave in the wave worktree: got %+v, %v", got, ok)
	}
	if got, ok := FindWave(dir, 1, "/wt2/wave-1"); !ok || got.Project != "/other" {
		t.Errorf("FindWave by worktree picks the other Project: got %+v, %v", got, ok)
	}
	if got, ok := FindWave(dir, 1, project+"/sub"); !ok || got.Project != project {
		t.Errorf("FindWave by Project: got %+v, %v", got, ok)
	}
	if _, ok := FindWave(dir, 3, project); ok {
		t.Error("FindWave of an unknown number: want none")
	}
	if got, ok := FindWave(dir, 2, "/elsewhere"); !ok || got.Number != 2 {
		t.Error("FindWave outside every Project: want the only wave 2")
	}
	if _, ok := FindWave(dir, 1, "/elsewhere"); ok {
		t.Error("FindWave outside every Project with two waves 1: want none")
	}
	if got := Badges(ReadWaves(dir, project)); !reflect.DeepEqual(got, map[string]int{"f5-bar": 2}) {
		t.Errorf("Badges skip dropped members and finished waves: got %v", got)
	}
	RemoveWave(dir, w1)
	if got := ReadWaves(dir, project); !reflect.DeepEqual(got, []Wave{w2}) {
		t.Errorf("after RemoveWave: got %+v", got)
	}
	if err := WriteWave("", w1); err == nil {
		t.Error(`WriteWave(""): want error`)
	}
	if got := ReadWaves("", project); got != nil {
		t.Errorf(`ReadWaves(""): got %v`, got)
	}
}

func TestWavesBroken(t *testing.T) {
	dir := t.TempDir()
	d := filepath.Join(dir, "waves", hash(project))
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(d, "1.json"), []byte("{"), 0o644)
	os.WriteFile(filepath.Join(d, "2.json"), []byte(`{"project":"/elsewhere","number":2}`), 0o644)
	if got := ReadWaves(dir, project); got != nil {
		t.Errorf("broken and foreign records are skipped: got %+v", got)
	}
}

func TestNextWave(t *testing.T) {
	tests := []struct {
		name     string
		waves    []Wave
		branches []string
		want     int
	}{
		{"first wave", nil, nil, 1},
		{"after recorded waves", []Wave{{Number: 1}, {Number: 4}}, []string{"wave-2"}, 5},
		{"lost record, branch left", nil, []string{"wave-3", "main", "wave-x", "wave-03b"}, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NextWave(tt.waves, tt.branches); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func failure(i int) Failure {
	return Failure{Time: time.Date(2026, 11, 13, 10, 0, i, 0, time.UTC), Project: project, Change: "m1", Step: "run", Error: "boom\n" + strconv.Itoa(i)}
}

func TestAppendFailure(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "user")
	for i := range 2 {
		if err := AppendFailure(dir, failure(i)); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := ReadFailures(dir), []Failure{failure(0), failure(1)}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	info, err := os.Stat(filepath.Join(dir, "failures.log"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("failures.log: %v, %v, want mode 0600", info, err)
	}
}

func TestAppendFailureKeepsNewest100(t *testing.T) {
	dir := t.TempDir()
	for i := range 101 {
		if err := AppendFailure(dir, failure(i)); err != nil {
			t.Fatal(err)
		}
	}
	got := ReadFailures(dir)
	if len(got) != 100 || !reflect.DeepEqual(got[0], failure(1)) || !reflect.DeepEqual(got[99], failure(100)) {
		t.Errorf("got %d records from %v to %v, want 100 from 1 to 100", len(got), got[0].Time, got[len(got)-1].Time)
	}
	info, err := os.Stat(filepath.Join(dir, "failures.log"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("trimmed failures.log: %v, %v, want mode 0600", info, err)
	}
}

func TestFailuresBrokenLine(t *testing.T) {
	dir := t.TempDir()
	if err := AppendFailure(dir, failure(0)); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(dir, "failures.log"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("{not json\n{}\n")
	f.Close()
	if err := AppendFailure(dir, failure(1)); err != nil {
		t.Fatal(err)
	}
	if got, want := ReadFailures(dir), []Failure{failure(0), failure(1)}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want the valid records %v", got, want)
	}
	for i := 2; i <= 100; i++ { // over the limit: the rewrite drops the broken lines
		if err := AppendFailure(dir, failure(i)); err != nil {
			t.Fatal(err)
		}
	}
	data, _ := os.ReadFile(filepath.Join(dir, "failures.log"))
	if strings.Contains(string(data), "not json") || strings.Count(string(data), "\n") != 100 {
		t.Errorf("after the rewrite: %d lines, broken line kept: %v", strings.Count(string(data), "\n"), strings.Contains(string(data), "not json"))
	}
}

func TestFailuresUnwritableAndMissing(t *testing.T) {
	if got := ReadFailures(t.TempDir()); got != nil {
		t.Errorf("missing log: got %v", got)
	}
	if ReadFailures("") != nil || AppendFailure("", failure(0)) == nil {
		t.Error(`dir "": want no records and a write error`)
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	if err := AppendFailure(dir, failure(0)); err == nil {
		t.Error("AppendFailure into read-only dir: want error")
	}
}

func TestOpened(t *testing.T) {
	dir := t.TempDir()
	if _, err := ReadOpened(dir, project); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing record: got %v, want fs.ErrNotExist", err)
	}
	at := time.Date(2026, 11, 13, 10, 0, 0, 123, time.UTC)
	if err := WriteOpened(dir, project, at); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadOpened(dir, project); err != nil || !got.Equal(at) {
		t.Errorf("got %v, %v, want %v", got, err, at)
	}
	if _, err := ReadOpened(dir, "/other"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("other Project: got %v, want fs.ErrNotExist", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "opened", hash(project)), []byte("yesterday"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadOpened(dir, project); err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Errorf("broken record: got %v, want a parse error", err)
	}
	if _, err := ReadOpened("", project); err == nil || WriteOpened("", project, at) == nil {
		t.Error(`dir "": want errors`)
	}
}

func TestStages(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if got := ReadStages(dir, project); len(got) != 0 {
		t.Errorf("missing: got %v", got)
	}
	report := func(change string, names ...string) {
		t.Helper()
		for _, n := range names {
			if err := WriteStage(dir, project, change, n); err != nil {
				t.Fatal(err)
			}
		}
	}
	report("loop", "implement", "review", "fix", "review")         // review after fix: round 2
	report("fixed", "implement", "review", "fix", "review", "fix") // fix keeps the round
	report("twice", "review", "review")                            // review twice: round stays
	report("early", "fix")                                         // out of order: no round
	report("started", "implement")
	report("handed", "review", "fix", "review", "handoff") // handoff keeps the round
	report("resumed", "review", "handoff", "review")       // a review after a resumed Handoff: next round
	if err := WriteStage(dir, "/other", "loop", "fix"); err != nil {
		t.Fatal(err)
	}
	want := map[string]work.Stage{
		"loop": {Name: "review", Round: 2}, "fixed": {Name: "fix", Round: 2}, "twice": {Name: "review", Round: 1},
		"early": {Name: "fix"}, "started": {Name: "implement"}, "handed": {Name: "handoff", Round: 2}, "resumed": {Name: "review", Round: 2},
	}
	if got := ReadStages(dir, project); !reflect.DeepEqual(got, want) {
		t.Errorf("ReadStages = %v, want %v", got, want)
	}
	if got := ReadStages(dir, "/other"); !reflect.DeepEqual(got, map[string]work.Stage{"loop": {Name: "fix"}}) {
		t.Errorf("equally named Changes in two Projects must stay apart, got %v", got)
	}
	if WriteStage(dir, project, "loop", "test") == nil {
		t.Error("unknown stage: want an error")
	}
	if got := ReadStages(dir, project)["loop"]; got != (work.Stage{Name: "review", Round: 2}) {
		t.Errorf("an unknown stage must leave the record alone, got %v", got)
	}
	ClearStage(dir, project, "loop")
	ClearStage(dir, project, "loop") // clearing twice does no harm
	if _, ok := ReadStages(dir, project)["loop"]; ok {
		t.Error("cleared stage still read")
	}
	stages := filepath.Join(dir, "stages", hash(project))
	if err := os.WriteFile(filepath.Join(stages, "broken"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stages, "unknown"), []byte(`{"stage":"test"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ReadStages(dir, project); len(got) != 6 {
		t.Errorf("a broken file and an unknown stage must be skipped, got %v", got)
	}
	if WriteStage("", project, "loop", "review") == nil {
		t.Error("no directory: want an error")
	}
}
