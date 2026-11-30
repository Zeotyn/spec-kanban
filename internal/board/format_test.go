package board

import (
	"testing"
	"time"

	"github.com/zeotyn/spec-kanban/internal/work"
)

func TestFitName(t *testing.T) {
	for _, c := range []struct {
		name  string
		width int
		want  string
	}{
		{"m1-board-view", 13, "m1-board-view"},
		{"m1-board-view", 20, "m1-board-view"},
		{"m1-board-view", 12, "m1-boa…-view"},
		{"abcdefghij", 6, "abc…ij"},
		{"abcdefghij", 5, "ab…ij"},
		{"abcdefghij", 2, "a…"},
		{"abcdefghij", 1, "a"},
		{"abcdefghij", 0, ""},
		{"add-a-very-long-change-name-that-never-ends-in-any-column", 20, "add-a-very…ny-column"},
	} {
		if got := FitName(c.name, c.width); got != c.want {
			t.Errorf("FitName(%q, %d) = %q, want %q", c.name, c.width, got, c.want)
		}
	}
}

func TestAge(t *testing.T) {
	for _, c := range []struct {
		d    time.Duration
		want string
	}{
		{-time.Minute, "0m"},
		{30 * time.Second, "0m"},
		{59 * time.Minute, "59m"},
		{60 * time.Minute, "1h"},
		{23*time.Hour + 59*time.Minute, "23h"},
		{24 * time.Hour, "1d"},
		{13*24*time.Hour + 23*time.Hour, "13d"},
		{14 * 24 * time.Hour, "2w"},
		{29 * 24 * time.Hour, "4w"},
	} {
		if got := age(c.d); got != c.want {
			t.Errorf("age(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestMilestone(t *testing.T) {
	for name, want := range map[string]string{
		"m1-board-view": "M1",
		"m12-x":         "M12",
		"add-dark-mode": "",
		"m-x":           "",
		"mx-y":          "",
		"m1":            "",
		"m1x-y":         "",
		"":              "",
	} {
		if got := milestone(name); got != want {
			t.Errorf("milestone(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestPlanMarks(t *testing.T) {
	for _, c := range []struct {
		artifacts map[string]string
		want      string
	}{
		{nil, "· · · ·"},
		{map[string]string{"proposal": "done", "specs": "skipped"}, "P - · ·"},
		{map[string]string{"proposal": "done", "specs": "done", "design": "done", "tasks": "done"}, "P S D T"},
		{map[string]string{"proposal": "ready", "specs": "blocked", "design": "skipped", "tasks": "done"}, "· · - T"},
	} {
		if got := planMarks(c.artifacts); got != c.want {
			t.Errorf("planMarks(%v) = %q, want %q", c.artifacts, got, c.want)
		}
	}
}

func TestDraftReason(t *testing.T) {
	all := map[string]string{"proposal": "done", "specs": "skipped", "design": "done", "tasks": "done"}
	for _, c := range []struct {
		name string
		item work.Item
		want string
	}{
		{"not Draft", work.Item{Phase: work.Ready, Artifacts: map[string]string{"proposal": "done"}}, ""},
		{"design missing", work.Item{Phase: work.Draft,
			Artifacts: map[string]string{"proposal": "done", "specs": "skipped", "design": "ready", "tasks": "done"}}, "draft: design missing"},
		{"several missing in order", work.Item{Phase: work.Draft,
			Artifacts: map[string]string{"tasks": "blocked", "design": "ready", "specs": "ready", "proposal": "done"}}, "draft: specs, design, tasks missing"},
		{"absent key counts as missing", work.Item{Phase: work.Draft,
			Artifacts: map[string]string{"proposal": "done", "specs": "done", "tasks": "done"}}, "draft: design missing"},
		{"all done without tasks", work.Item{Phase: work.Draft, Artifacts: all}, "draft: no tasks"},
		{"Artifacts nil", work.Item{Phase: work.Draft}, "draft: planning unknown"},
		{"unknown ids ignored", work.Item{Phase: work.Draft,
			Artifacts: map[string]string{"proposal": "done", "specs": "done", "design": "done", "tasks": "done", "plan": "ready"}}, "draft: no tasks"},
	} {
		if got := draftReason(c.item); got != c.want {
			t.Errorf("%s: draftReason = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestProgressBar(t *testing.T) {
	for _, c := range []struct {
		done, total, width int
		want               string
	}{
		{0, 5, 5, "░░░░░ 0/5"},
		{5, 5, 5, "█████ 5/5"},
		{6, 5, 5, "█████ 6/5"},
		{1, 3, 10, "███░░░░░░░ 1/3"},
		{2, 3, 10, "███████░░░ 2/3"},
		{5, 11, 10, "█████░░░░░ 5/11"},
		{0, 0, 10, "no tasks"},
	} {
		if got := progressBar(c.done, c.total, c.width, "3"); got != c.want {
			t.Errorf("progressBar(%d, %d, %d) = %q, want %q", c.done, c.total, c.width, got, c.want)
		}
	}
}

func TestMatches(t *testing.T) {
	for _, c := range []struct {
		name, filter string
		want         bool
	}{
		{"m1-board-view", "board", true},
		{"f1-instant-board-open", "board", true},
		{"m2-change-detail", "board", false},
		{"m1-board-view", "BOARD", true},
		{"m1-board-view", "", true},
		{"m1-board-view", "m1", true},
		{"m10-cleanup", "m1", false},
		{"fix-m1-typo", "m1", false},
		{"m1-board-view", "M1", true},
		{"m10-cleanup", "M1", false},
		{"add-dark-mode", "m", true},
		{"fix-m1-typo", "m1-", true},
		{"m10-cleanup", "m1-", false},
	} {
		if got := matches(c.name, c.filter); got != c.want {
			t.Errorf("matches(%q, %q) = %v, want %v", c.name, c.filter, got, c.want)
		}
	}
}

func TestStageLine(t *testing.T) {
	review2 := work.Stage{Name: "review", Round: 2}
	for _, c := range []struct {
		stage work.Stage
		width int
		want  string
	}{
		{review2, 40, "implement ✓ › review 2 ● › fix › handoff"},
		{review2, 39, "✓●○○ review 2"},
		{review2, 0, "✓●○○ review 2"},
		{work.Stage{Name: "implement"}, 40, "implement ● › review › fix › handoff"},
		{work.Stage{Name: "implement"}, 20, "●○○○ implement"},
		{work.Stage{Name: "fix", Round: 1}, 42, "implement ✓ › review ✓ › fix 1 ● › handoff"},
		{work.Stage{Name: "fix", Round: 1}, 41, "✓✓●○ fix 1"},
		{work.Stage{Name: "fix"}, 40, "implement ✓ › review ✓ › fix ● › handoff"},
		{work.Stage{Name: "review", Round: 2, Stopped: true}, 40, "■ stopped in review 2"},
		{work.Stage{Name: "implement", Stopped: true}, 10, "■ stopped in implement"},
		{work.Stage{Name: "handoff", Round: 2}, 40, "✓ ready to merge"},
		{work.Stage{Name: "handoff"}, 0, "✓ ready to merge"},
	} {
		if got := StageLine(c.stage, c.width); got != c.want {
			t.Errorf("StageLine(%+v, %d) = %q, want %q", c.stage, c.width, got, c.want)
		}
	}
}
