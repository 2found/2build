package cmd

import (
	"path/filepath"

	"github.com/2found/2build/internal/dashboard"
	"github.com/2found/2build/internal/foreman"
)

// teamWorkers reads the unsettled Dispatches under home and what each lead's
// batch watcher last saw of them. Files only: a poll never asks Orca.
func teamWorkers(home string) []dashboard.TeamWorker {
	batches := map[string]foremanBatch{}
	var out []dashboard.TeamWorker
	for _, t := range foreman.OpenTasksIn(home) {
		d := t.Current()
		w := dashboard.TeamWorker{
			Dispatch: d.ID, Ticket: t.Ticket, Kind: t.Kind,
			Worktree: d.Worktree, Agent: d.Agent, Model: d.Model, LaunchedAt: d.LaunchedAt,
		}
		if t.ProjectHome != "" {
			w.Project = filepath.Base(t.ProjectHome)
		}
		b, read := batches[t.Foreman]
		if !read {
			b, _ = loadBatchIn(home, t.Foreman)
			batches[t.Foreman] = b
		}
		// A settled batch is no longer watched, so what it recorded is history.
		for _, m := range b.Tasks {
			if b.open() && m.Task == t.ID && m.Dispatch == d.ID {
				w.Watched = m.Unseen == ""
				w.Stalled, w.PaneSince, w.Nudges = m.Stalled, m.Since, m.Nudges
			}
		}
		out = append(out, w)
	}
	return out
}
