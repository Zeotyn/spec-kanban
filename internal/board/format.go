package board

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/zeotyn/spec-kanban/internal/theme"
	"github.com/zeotyn/spec-kanban/internal/work"
)

// FitName shortens name in the middle with "…" to at most width runes, keeping more of the start.
func FitName(name string, width int) string {
	r := []rune(name)
	if len(r) <= width {
		return name
	}
	if width < 2 {
		return string(r[:max(width, 0)])
	}
	keep := width - 1
	return string(r[:keep-keep/2]) + "…" + string(r[len(r)-keep/2:])
}

// age formats d rounded down as minutes, hours, days (under two weeks) or weeks.
func age(d time.Duration) string {
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%dm", max(int(d/time.Minute), 0))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d/time.Hour))
	case d < 14*24*time.Hour:
		return fmt.Sprintf("%dd", int(d/(24*time.Hour)))
	}
	return fmt.Sprintf("%dw", int(d/(7*24*time.Hour)))
}

// milestone returns "M<N>" for names starting with "m<digits>-", else "".
func milestone(name string) string {
	if !strings.HasPrefix(name, "m") {
		return ""
	}
	n := strings.IndexFunc(name[1:], func(r rune) bool { return r < '0' || r > '9' })
	if n < 1 || name[1+n] != '-' {
		return ""
	}
	return "M" + name[1:1+n]
}

// matches reports whether name contains filter, ignoring case; a filter "m<N>" (either case) instead
// matches exactly the names with milestone badge "M<N>".
func matches(name, filter string) bool {
	if b := strings.ToUpper(filter); b != "" && milestone(strings.ToLower(filter)+"-") == b {
		return milestone(name) == b
	}
	return strings.Contains(strings.ToLower(name), strings.ToLower(filter))
}

// planMarks renders proposal, specs, design, tasks as "P S D T", "-" for skipped, "·" otherwise.
func planMarks(artifacts map[string]string) string {
	marks := make([]string, 4)
	for i, a := range []string{"proposal", "specs", "design", "tasks"} {
		switch artifacts[a] {
		case "done":
			marks[i] = strings.ToUpper(a[:1])
		case "skipped":
			marks[i] = "-"
		default:
			marks[i] = "·"
		}
	}
	return strings.Join(marks, " ")
}

// draftReason says why c is in Draft: the planning artifacts neither done nor skipped, in the order of
// planMarks, else that it has no task; "" when c is not in Draft.
func draftReason(c work.Item) string {
	if c.Phase != work.Draft {
		return ""
	}
	if c.Artifacts == nil {
		return "draft: planning unknown"
	}
	var missing []string
	for _, a := range []string{"proposal", "specs", "design", "tasks"} {
		if s := c.Artifacts[a]; s != "done" && s != "skipped" {
			missing = append(missing, a)
		}
	}
	if len(missing) == 0 {
		return "draft: no tasks"
	}
	return "draft: " + strings.Join(missing, ", ") + " missing"
}

// StageLine renders where an agent's loop on a Change is (see the review-stages spec): the stages in
// order with the done ones marked ✓ and the current one ● after its round, or, when that is wider
// than width, a symbol per stage followed by the current one. A stopped stage and handoff have one
// line for every width.
func StageLine(s work.Stage, width int) string {
	current := s.Name
	if s.Round > 0 {
		current += fmt.Sprintf(" %d", s.Round)
	}
	switch {
	case s.Name == "handoff":
		return "✓ ready to merge"
	case s.Stopped:
		return "■ stopped in " + current
	}
	at := slices.Index(work.Stages, s.Name)
	full, short := make([]string, len(work.Stages)), ""
	for i, name := range work.Stages {
		switch {
		case i < at:
			full[i], short = name+" ✓", short+"✓"
		case i == at:
			full[i], short = current+" ●", short+"●"
		default:
			full[i], short = name, short+"○"
		}
	}
	if line := strings.Join(full, " › "); lipgloss.Width(line) <= width {
		return line
	}
	return short + " " + current
}

// progressBar renders done/total as width cells, the filled ones in fill and the empty ones faint,
// followed by " done/total".
func progressBar(done, total, width int, fill lipgloss.Color) string {
	if total <= 0 {
		return "no tasks"
	}
	filled := (min(done, total)*width*2 + total) / (2 * total) // rounded to nearest
	return lipgloss.NewStyle().Foreground(fill).Render(strings.Repeat("█", filled)) +
		theme.Faint.Render(strings.Repeat("░", width-filled)) + fmt.Sprintf(" %d/%d", done, total)
}

// phaseColor is the colour of Phase p's column title, rule and Progress bars.
func phaseColor(p work.Phase) lipgloss.Color {
	switch p {
	case work.Ready:
		return theme.Accent
	case work.InProgress:
		return "3" // yellow
	case work.Review:
		return "2" // green
	}
	return theme.Dim
}
