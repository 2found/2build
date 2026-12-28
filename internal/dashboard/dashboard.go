// Package dashboard composes what the served dashboard reads out of ~/.babysit
// state: the poll (types.go), one ticket's detail and the history.
package dashboard

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/2found/2build/internal/factory"
	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/orca"
	"github.com/2found/2build/internal/ticket"
)

// Options says whose state to read and what the command layer adds to it.
type Options struct {
	StateDir string
	Version  string
	// CurrentSlug and CurrentDir are the project and primary checkout the
	// dashboard was launched from, "" outside a repository.
	CurrentSlug string
	CurrentDir  string
	Warn        func(msg string) // stderr sink

	// The callbacks below come from the command layer, which this package never
	// imports. All are optional.

	// Factory is factory.Cache.Get; nil draws every project with the built-in
	// default. A repo dir "" means the project's folder is not known.
	Factory func(repoDir string) (*factory.Factory, []factory.Problem, string)
	// TeamWorkers lists the Team's unsettled Dispatches, read once per Compose.
	TeamWorkers func() []TeamWorker
	// Flow and Upkeep fill their project blocks; absent without one.
	Flow   func(repoDir string) map[string]any
	Upkeep func(slug, repoDir string, fixes []UpkeepFix) map[string]any
	// Orca is the last answer about Orca's sessions; it must not wait for one.
	Orca func() (state string, agents []orca.Agent)
	// Waiting is why a queued ticket has not started, "" when unknown.
	Waiting func(project, ticket string) string
}

func (o Options) warn(msg string) {
	if o.Warn != nil {
		o.Warn(msg)
	}
}

// Store holds what was read between polls. The zero value is ready.
type Store struct {
	mu    sync.Mutex
	files Memo // what the poll reads

	logMu sync.Mutex
	logs  Memo // what the history reads
}

// Compose reads the poll with a store of its own.
func Compose(o Options) *Snapshot { return new(Store).Compose(o) }

var slugBad = regexp.MustCompile(`[^a-zA-Z0-9_.-]`)

func badSlug(s string) bool {
	return s == "" || s == "." || s == ".." || strings.Contains(s, "/") || slugBad.MatchString(s)
}

// Compose builds the poll.
func (s *Store) Compose(o Options) *Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer s.files.Sweep()
	return s.compose(o, sortedDirs(filepath.Join(o.StateDir, "projects")))
}

// Queued are the queued tickets of every project that has some.
func (s *Store) Queued(o Options) map[string][]*Ticket {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string][]*Ticket{}
	for _, dir := range sortedDirs(filepath.Join(o.StateDir, "projects")) {
		slug := filepath.Base(dir)
		if badSlug(slug) {
			continue
		}
		tickets, _ := s.tickets(o, dir)
		for _, t := range tickets {
			if t.row.Line != nil && t.row.Line.State == LineQueued {
				out[slug] = append(out[slug], t.row)
			}
		}
	}
	return out
}

func (s *Store) compose(o Options, projectDirs []string) *Snapshot {

	line, _ := factory.Load("")
	snap := &Snapshot{
		Schema: 3, Version: o.Version, Home: Home{Dir: o.CurrentDir},
		Line:     line.View(nil, "", time.Time{}),
		Projects: map[string]*Project{}, Warnings: []Warning{},
	}

	var floors []*floorProject
	for _, dir := range projectDirs {
		slug := filepath.Base(dir)
		if badSlug(slug) {
			if _, err := os.Stat(filepath.Join(dir, "tickets")); err == nil {
				snap.Warnings = append(snap.Warnings, Warning{Project: slug, Reason: "rejected by path-traversal guard"})
			}
			continue
		}
		p := &floorProject{slug: slug, block: &Project{}}
		var bad []Warning
		p.tickets, bad = s.tickets(o, dir)
		p.block.Tickets = rows(p.tickets)
		snap.Projects[slug] = p.block
		snap.Warnings = append(snap.Warnings, bad...)
		floors = append(floors, p)
	}
	if _, ok := snap.Projects[o.CurrentSlug]; ok {
		snap.Home.Project = o.CurrentSlug
	}

	var agents []orca.Agent
	if o.Orca != nil {
		snap.Orca, agents = o.Orca()
	}
	if o.Waiting != nil {
		for _, p := range floors {
			for _, t := range p.tickets {
				if l := t.row.Line; l != nil && l.State == LineQueued {
					l.Why = orStr(o.Waiting(p.slug, t.id), l.Why)
				}
			}
		}
	}
	// Adds each project's factory and each ticket's place on the floor.
	leads := s.leads(o.StateDir)
	snap.Workers = s.standFloor(o, floors, leads, agents, time.Now())
	snap.Teams = teams(leads, floors)
	return snap
}

// ProjectDir is the checkout of one project, "" when no folder of it is known.
func (s *Store) ProjectDir(o Options, slug string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := &floorProject{slug: slug}
	if dir := s.recordedDir(o, slug); dir != "" {
		return dir
	}
	p.tickets, _ = s.tickets(o, filepath.Join(o.StateDir, "projects", slug))
	return s.repoDirOf(o, p)
}

// leads are the Team lead records, by id.
func (s *Store) leads(stateDir string) []foreman.Record {
	dir := filepath.Join(stateDir, "foremen")
	entries, _ := os.ReadDir(dir)
	var out []foreman.Record
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".yaml")
		if e.IsDir() || !ok {
			continue
		}
		r, err := Cached(&s.files, filepath.Join(dir, e.Name()), func(string) (foreman.Record, error) {
			return foreman.LoadIn(dir, id)
		})
		if err == nil && r.ID != "" {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// teams counts each lead's tickets here: the assignment lives on the ticket, so
// a counter on the record would be a second copy of the same fact.
func teams(leads []foreman.Record, projects []*floorProject) []Team {
	assigned := map[string]int{}
	for _, p := range projects {
		for _, t := range p.tickets {
			assigned[t.row.Assignee]++
		}
	}
	out := []Team{}
	for _, r := range leads {
		out = append(out, Team{
			ID: r.ID, Owner: r.Owner, ProjectDir: r.ProjectDir, WorkspaceDir: r.WorkspaceDir,
			WorkspaceRef: r.WorkspaceRef, WorkspaceTitle: r.WorkspaceTitle, Session: r.Session,
			Status: r.Status, Heartbeat: r.Heartbeat, Unreachable: r.Unreachable, Assigned: assigned[r.ID],
		})
	}
	return out
}

func rows(tickets []*floorTicket) []*Ticket {
	out := make([]*Ticket, 0, len(tickets))
	for _, t := range tickets {
		out = append(out, t.row)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].UpdatedAt > out[j].UpdatedAt })
	return out
}

// runNoteRunes bounds the checkpoint note a row carries; the detail has it whole.
const runNoteRunes = 200

// tickets reads a project's records, in id order, and names those that cannot
// be read. A directory without index.json holds no record.
func (s *Store) tickets(o Options, projectDir string) ([]*floorTicket, []Warning) {
	project := filepath.Base(projectDir)
	ids, _ := ticket.TicketIDs(projectDir)
	var out []*floorTicket
	var bad []Warning
	docs := map[string]ticket.Doc{}
	titles := map[string]string{}
	for _, id := range ids {
		// Anything else is a scratch or stray folder, never a ticket.
		if !strings.HasPrefix(id, "bs-") {
			continue
		}
		dir := filepath.Join(projectDir, "tickets", id)
		doc, err := Cached(&s.files, filepath.Join(dir, "index.json"), func(path string) (ticket.Doc, error) {
			d, err := ticket.ReadDocStrict(path)
			if err != nil {
				o.warn("skipping " + id + " -- " + indexReason(err) + " at " + path)
			}
			return d, err
		})
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			bad = append(bad, Warning{Project: project, Ticket: id, Reason: indexReason(err)})
			continue
		}
		docs[id] = doc
		t := &floorTicket{id: id, dir: dir, doc: doc}
		t.checkpoint, _ = Cached(&s.files, filepath.Join(dir, "checkpoint.json"), readObject)

		title, blank := strings.TrimSpace(doc.Get("title")), false
		if title == "" {
			h1, err := Cached(&s.files, filepath.Join(dir, "requirement.md"), func(path string) (string, error) {
				return ticket.RequirementH1(path), nil
			})
			title = h1
			if os.IsNotExist(err) {
				_, err = os.Stat(filepath.Join(dir, "plan.md"))
				blank = os.IsNotExist(err)
			}
		}
		titles[id] = orStr(title, id)
		t.row = &Ticket{Blank: blank}
		out = append(out, t)
	}

	// The planning fields and what only the whole project can say: milestone and
	// phase placement, effective blockers, readiness, the loop check date.
	plan := map[string]ticket.PlanRow{}
	for _, r := range ticket.DerivePlan(docs, func(id string) string { return titles[id] }, ticket.Today()) {
		plan[r.ID] = r
	}
	for _, t := range out {
		fillRow(t.row, plan[t.id], t)
	}
	return out, bad
}

func fillRow(row *Ticket, p ticket.PlanRow, t *floorTicket) {
	d := t.doc
	*row = Ticket{
		Blank: row.Blank,
		ID:    p.ID, Title: p.Title, Status: orStr(p.Status, "unknown"),
		Parent: p.Parent, Children: p.Children, Size: d.Get("pointers.ticket_size"),
		Assignee: p.Assignee, Branch: d.Get("pointers.branch"), Role: p.Role, Person: p.Person,
		Product: p.Product, Labels: p.Labels, Milestone: p.Milestone, Phase: p.Phase,
		Start: p.Start, Due: p.Due, DoneAt: p.DoneAt, CreatedAt: d.Get("created_at"), UpdatedAt: p.UpdatedAt,
		BlockedBy: p.BlockedBy, Ready: p.Ready, CheckDue: p.CheckDue, Overdue: p.Overdue, Loop: p.Loop,
	}
	if p.Kind != ticket.KindWork {
		row.Kind = p.Kind
	}
	if state := d.Get("control.state"); state != "" {
		row.Control = &Control{State: state, PriorStatus: d.Get("control.prior_status"),
			Note: d.Get("control.note"), Actor: d.Get("control.actor"), At: d.Get("control.at")}
	}
	if l := LineOf(d); l.State != "" {
		row.Line = &l
	}
	if state := d.Get("approval.state"); state != "" {
		row.Approval = &Approval{State: state, Kind: d.Get("approval.kind"), Note: d.Get("approval.note"),
			RequestedBy: d.Get("approval.requested_by"), At: d.Get("approval.at")}
	}
	if ticket.StatusSettled(p.Status) {
		return
	}
	run := Run{Workflow: t.run("workflow"), Step: t.run("step"), Status: t.run("status"),
		Note: t.run("note"), UpdatedAt: t.run("updated_at")}
	if r := []rune(run.Note); len(r) > runNoteRunes {
		run.Note = string(r[:runNoteRunes])
	}
	if run != (Run{}) {
		row.Run = &run
	}
}

func indexReason(err error) string {
	if re, ok := err.(*ticket.ReadError); ok && re.Kind == ticket.KindUnreadable {
		return "unreadable index.json: " + err.Error()
	}
	return "corrupt index.json: " + err.Error()
}

func sortedDirs(parent string) []string {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, filepath.Join(parent, e.Name()))
		}
	}
	sort.Strings(out)
	return out
}
