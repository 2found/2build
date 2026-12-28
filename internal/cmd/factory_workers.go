package cmd

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/2found/2build/internal/dashboard"
	"github.com/2found/2build/internal/foreman"
)

// taskRecords keeps the Task records between polls: they are never deleted, so
// most of them never change again.
var taskRecords struct {
	sync.Mutex
	dashboard.Memo
}

// openTasks is foreman.OpenTasksIn, rereading only the records that changed.
func openTasks(home string) []foreman.Task {
	taskRecords.Lock()
	defer taskRecords.Unlock()
	defer taskRecords.Sweep()
	dir := filepath.Join(home, "tasks")
	entries, _ := os.ReadDir(dir)
	var out []foreman.Task
	for _, e := range entries {
		t, err := dashboard.Cached(&taskRecords.Memo, filepath.Join(dir, e.Name(), "task.json"), func(string) (*foreman.Task, error) {
			return foreman.OpenTaskIn(home, e.Name())
		})
		if err == nil && t != nil {
			out = append(out, *t)
		}
	}
	slices.SortStableFunc(out, func(a, b foreman.Task) int { return cmp.Compare(a.CreatedAt, b.CreatedAt) })
	return out
}

// teamWorkers reads the unsettled Dispatches under home and what each lead's
// batch watcher last saw of them. Files only: a poll never asks Orca.
func teamWorkers(home string) []dashboard.TeamWorker {
	batches := map[string]foremanBatch{}
	var out []dashboard.TeamWorker
	for _, t := range openTasks(home) {
		d := t.Current()
		w := dashboard.TeamWorker{
			Dispatch: d.ID, Ticket: t.Ticket, Kind: t.Kind,
			Worktree: d.Worktree, Terminal: d.Terminal, Agent: d.Agent, Model: d.Model, LaunchedAt: d.LaunchedAt,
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
