// Package sidebar writes the Project summary into herdr's Space rows.
package sidebar

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/zeotyn/spec-kanban/internal/board"
	"github.com/zeotyn/spec-kanban/internal/work"
)

// width is the longest value a token may have; it fits sidebar_width = 34.
const width = 28

var labels = [...]string{work.Draft: "draft", work.Ready: "ready", work.InProgress: "wip", work.Review: "review"}

// Summary returns the Most recently modified Change with its Progress ("" when there is no open
// Change) and the open Changes per Phase, led by ⚑<n> when n of them are in waiting.
func Summary(changes []work.Item, waiting map[string]bool) (change, phases string) {
	var counts [len(labels)]int
	n := 0 // waiting
	for _, c := range changes {
		if c.Phase == work.Archived {
			continue
		}
		counts[c.Phase]++
		if waiting[c.Name] {
			n++
		}
	}
	latest := mostRecent(changes)
	if latest == nil {
		return "", "no open changes"
	}

	head := "no tasks "
	if latest.Total > 0 {
		filled := min(latest.Done, latest.Total) * 6 / latest.Total // floor: full only when all are done
		head = strings.Repeat("▰", filled) + strings.Repeat("▱", 6-filled) + fmt.Sprintf(" %d/%d ", latest.Done, latest.Total)
	}
	change = head + board.FitName(latest.Name, width-len([]rune(head)))

	var parts []string
	for p, n := range counts {
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, labels[p]))
		}
	}
	prefix := ""
	if n > 0 {
		prefix = fmt.Sprintf("⚑%d ", n)
	}
	for len(parts) > 1 && len([]rune(prefix+strings.Join(parts, " · "))) > width {
		parts = parts[1:] // Draft is the least urgent, and the Board shows it anyway
	}
	return change, prefix + strings.Join(parts, " · ")
}

// mostRecent returns the Most recently modified Change of changes, the first by name on a tie; nil
// when none is open.
func mostRecent(changes []work.Item) *work.Item {
	var latest *work.Item
	for i, c := range changes {
		if c.Phase != work.Archived && (latest == nil || cmp.Or(c.Modified.Compare(latest.Modified), cmp.Compare(latest.Name, c.Name)) > 0) {
			latest = &changes[i]
		}
	}
	return latest
}

// Stage returns the stage of the Most recently modified Change in stages in the Card's short form,
// "" when it has none.
func Stage(changes []work.Item, stages map[string]work.Stage) string {
	if latest := mostRecent(changes); latest != nil {
		if s, ok := stages[latest.Name]; ok {
			return board.StageLine(s, 0)
		}
	}
	return ""
}
