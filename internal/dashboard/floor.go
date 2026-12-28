package dashboard

// The floor facts: each project's factory, and where each ticket stands in it
// and in what state. Everything here is derived from records the walk already
// read, plus the workers (workers.go); no git process and no Orca call.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/2found/2build/internal/factory"
	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/nextstep"
	"github.com/2found/2build/internal/orca"
	"github.com/2found/2build/internal/ticket"
)

const (
	doneStaysFor = 7 * 24 * time.Hour
	// A run that stopped writing checkpoints is stuck after quietAfter, and
	// abandoned rather than stuck after forgottenAfter.
	quietAfter     = 120 * time.Minute
	forgottenAfter = 7 * 24 * time.Hour
)

type floorProject struct {
	slug    string
	repoDir string // "" when no folder of this project is known
	block   *Project
	factory *factory.Factory
	tickets []*floorTicket
}

type floorTicket struct {
	id, dir    string
	row        *Ticket // the row in projects.<slug>.tickets
	doc        ticket.Doc
	checkpoint map[string]interface{}

	project *floorProject
	workers []*floorWorker
	kind    string // the newest open Dispatch of a kind that names a stage
	stage   string
	gate    string // the gate its pending approval stands at
}

// standFloor fills every project's factory, flow and upkeep and the floor of
// every ticket on it, and returns the workers.
func (s *Store) standFloor(o Options, projects []*floorProject, leads []foreman.Record, agents []orca.Agent, now time.Time) []Worker {
	byID := map[string][]*floorTicket{}
	for _, p := range projects {
		p.repoDir = s.repoDirOf(o, p)
		f, problems, fallback := loadFactory(o, p.repoDir)
		p.factory = f
		if f.Dir != "" || len(problems) > 0 {
			view := f.View(problems, fallback, time.Time{})
			if f.Name.En == "" {
				view["name"] = factory.Text{En: p.slug}
			}
			p.block.Factory = view
		}
		p.block.Dir = p.repoDir
		if p.repoDir != "" {
			p.block.Next = nextstep.Request(p.repoDir)
		}
		if o.Flow != nil {
			p.block.Flow = o.Flow(p.repoDir)
		}
		if o.Upkeep != nil {
			p.block.Upkeep = o.Upkeep(p.slug, p.repoDir, upkeepFixes(p.tickets))
		}
		for _, t := range p.tickets {
			t.project = p
			byID[t.id] = append(byID[t.id], t)
		}
	}

	workers := s.gatherWorkers(o, projects, byID, leads, agents, now)
	for _, p := range projects {
		for _, t := range p.tickets {
			t.stage = standsAt(p.factory, t)
			t.row.Floor = floorOf(t, now)
		}
	}
	return workerRows(workers)
}

// loadFactory never fails a poll: without a usable factory it is the built-in
// default.
func loadFactory(o Options, repoDir string) (f *factory.Factory, problems []factory.Problem, fallback string) {
	defer func() {
		if r := recover(); r != nil {
			o.warn("factory files of " + repoDir + " could not be read")
			f, problems, fallback = nil, nil, "builtin"
		}
		if f == nil || len(f.Floor().Stages) == 0 {
			f, _ = factory.Load("")
		}
	}()
	if o.Factory != nil {
		f, problems, fallback = o.Factory(repoDir)
	}
	return f, problems, fallback
}

// repoDirOf is the folder a project's work happens in: recordedDir, else the newest ticket manifest naming an absolute checkout that still exists.
func (s *Store) repoDirOf(o Options, p *floorProject) string {
	if dir := s.recordedDir(o, p.slug); dir != "" {
		return dir
	}
	newest := slices.Clone(p.tickets)
	sort.SliceStable(newest, func(i, j int) bool { return newest[i].row.UpdatedAt > newest[j].row.UpdatedAt })
	for _, t := range newest {
		m, err := Cached(&s.files, filepath.Join(t.dir, "manifest.yaml"), ticket.ReadManifest)
		if err != nil {
			continue
		}
		// A cross-repo ticket lists sibling checkouts too: the row named like
		// the project is this one's.
		first := ""
		for _, r := range m.Repos {
			if !isDir(r.Canonical) {
				continue
			}
			if r.Name != "" && (p.slug == r.Name || strings.HasSuffix(p.slug, "-"+r.Name)) {
				return r.Canonical
			}
			if first == "" {
				first = r.Canonical
			}
		}
		if first != "" {
			return first
		}
	}
	return ""
}

// recordedDir is the launch repo for the current project, else what
// projects/<slug>/dir records, while that folder exists.
func (s *Store) recordedDir(o Options, slug string) string {
	if slug == o.CurrentSlug && o.CurrentDir != "" {
		return o.CurrentDir
	}
	home := filepath.Join(o.StateDir, "projects", slug)
	recorded, _ := Cached(&s.files, filepath.Join(home, "dir"), func(string) (string, error) {
		return identity.ProjectDir(home), nil
	})
	if isDir(recorded) {
		return recorded
	}
	return ""
}

func isDir(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// readObject is a file holding one JSON object.
func readObject(path string) (map[string]interface{}, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var v map[string]interface{}
	err = json.Unmarshal(b, &v)
	return v, err
}

func (t *floorTicket) status() string  { return t.doc.Get("status") }
func (t *floorTicket) control() string { return t.doc.Get("control.state") }
func (t *floorTicket) atGate() bool    { return t.doc.Get("approval.state") == "pending" }

func (t *floorTicket) cancelled() bool {
	return t.status() == "cancelled" || t.status() == "duplicate" || t.control() == ticket.ControlCancelled
}

func (t *floorTicket) run(key string) string { s, _ := t.checkpoint[key].(string); return s }

// storedStage is the checkpoint's own stage record.
func (t *floorTicket) storedStage(key string) string {
	m, _ := t.checkpoint["stage"].(map[string]interface{})
	s, _ := m[key].(string)
	return s
}

// standsAt is the stage a ticket is at, from the strongest fact to the weakest.
// An id the factory no longer has is passed through.
func standsAt(f *factory.Factory, t *floorTicket) string {
	stages := f.Floor().Stages
	if t.atGate() {
		if g, ok := f.GateFor(t.doc.Get("approval.kind")); ok {
			t.gate = g.ID
			return g.After
		}
	}
	if t.status() == "done" {
		return stages[len(stages)-1].ID
	}
	if t.kind != "" {
		if id := f.StageFor(t.kind); id != "" {
			return id
		}
	}
	if step := t.run("step"); step != "" {
		// An older bbs moves the step and leaves the stage behind.
		if id := t.storedStage("id"); id != "" && t.storedStage("step") == step {
			return id
		}
		if id := f.StageFor(step); id != "" {
			return id
		}
	}
	if t.status() == "in_review" {
		if id := f.StageFor("in_review"); id != "" {
			return id
		}
	}
	if start := f.Floor().Start; len(start) > 0 {
		return start[0].To
	}
	return stages[0].ID
}

// floorOf is the ticket's `floor`, or nil when it is not on the floor.
func floorOf(t *floorTicket, now time.Time) *Floor {
	status := t.status()
	if t.cancelled() || t.doc.Get("kind") == ticket.KindMilestone {
		return nil
	}
	if len(t.doc.Children()) > 0 && !t.atGate() && len(t.workers) == 0 {
		return nil
	}
	// When the stage was entered, else the last time the run or the record moved.
	entered := orStr(t.run("updated_at"), t.row.UpdatedAt)
	if t.storedStage("id") == t.stage {
		entered = orStr(t.storedStage("since"), entered)
	}
	floor := &Floor{Stage: t.stage}
	set := func(state, since string) *Floor {
		floor.State, floor.Since = state, since
		return floor
	}
	switch {
	case status == "done":
		doneAt := orStr(t.doc.Get("done_at"), t.row.UpdatedAt)
		if when, ok := parseTime(doneAt); !ok || now.Sub(when) > doneStaysFor {
			return nil
		}
		return set("done", doneAt)
	case t.control() == ticket.ControlPaused:
		return set("paused", t.doc.Get("control.at"))
	case t.atGate():
		floor.Gate = t.gate
		return set("gate", t.doc.Get("approval.at"))
	}
	if since, why, ok := stuckTicket(t, now); ok {
		floor.Why = why
		return set("stuck", since)
	}
	if len(t.workers) > 0 {
		return set("running", entered)
	}
	return set("waiting", entered)
}

// blocked reports a ticket somebody marked blocked, with the run's own note.
func (t *floorTicket) blocked() (since, why string, ok bool) {
	switch {
	case t.run("status") == "blocked":
		return t.run("updated_at"), orStr(t.run("note"), "Marked blocked"), true
	case t.status() == "blocked":
		return t.row.UpdatedAt, "Marked blocked", true
	}
	return "", "", false
}

func stuckTicket(t *floorTicket, now time.Time) (since, why string, ok bool) {
	if since, why, ok = t.blocked(); ok {
		return since, why, true
	}
	for _, w := range t.workers {
		if w.stuckWhy != "" {
			return w.stuckSince, w.stuckWhy, true
		}
	}
	// Nobody is on a run that says it is in progress. Session files are gone by
	// now, so the checkpoint's own time is the only witness. A ticket handed over
	// for review is not stuck, whatever its last checkpoint says.
	if len(t.workers) == 0 && t.status() != "in_review" && t.run("status") == "in_progress" {
		since = t.run("updated_at")
		if when, ok := parseTime(since); ok {
			if age := now.Sub(when); age > quietAfter && age <= forgottenAfter {
				return since, "No activity since " + when.UTC().Format("2006-01-02 15:04 UTC"), true
			}
		}
	}
	return "", "", false
}

func parseTime(s string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, s)
	return t, err == nil
}

func orStr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
