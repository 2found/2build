package dashboard

// The weekly upkeep works in ordinary tickets labelled UpkeepLabel. What the
// command layer shows and refuses about them is read here, by the rules the
// floor already uses.

import (
	"path/filepath"
	"slices"
	"sort"
)

// UpkeepLabel marks the ticket an upkeep round works in.
const UpkeepLabel = "upkeep"

// UpkeepFix is one upkeep ticket of a project.
type UpkeepFix struct {
	Ticket string `json:"ticket"`
	Title  string `json:"title"`
	At     string `json:"at"` // when it was opened
	Status string `json:"status"`
	// Open says the ticket still holds a fix, or a run, nobody has closed.
	Open bool `json:"-"`
}

// ProjectUpkeep reads, outside a poll, the folder a project's files are read
// from ("" when none is known) and its upkeep tickets, newest first.
func ProjectUpkeep(o Options, slug string) (repoDir string, fixes []UpkeepFix) {
	_, tickets := projectBlock(o, filepath.Join(o.StateDir, "projects", slug))
	return repoDirOf(o, &floorProject{slug: slug, tickets: tickets}), upkeepFixes(tickets)
}

func upkeepFixes(tickets []*floorTicket) []UpkeepFix {
	var fixes []UpkeepFix
	for _, t := range tickets {
		labels, _ := t.doc.Value("labels").([]interface{})
		if !slices.Contains(labels, any(UpkeepLabel)) {
			continue
		}
		status := t.status()
		if t.cancelled() && status != "duplicate" {
			status = "cancelled"
		}
		fixes = append(fixes, UpkeepFix{
			Ticket: t.id, Title: fieldStr(t.row, "title"), At: fieldStr(t.row, "created_at"),
			Status: status, Open: status != "done" && !t.cancelled(),
		})
	}
	sort.SliceStable(fixes, func(i, j int) bool { return fixes[i].At > fixes[j].At })
	return fixes
}
