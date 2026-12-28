package dashboard

// The workers: sessions seen lately, the Team's unsettled Dispatches and Orca's
// sessions. A Dispatch or an Orca session and the session file of it are one
// worker.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/orca"
)

const (
	sessionLive = 30 * time.Minute
	// A Dispatch nobody has seen yet counts for as long as a launch may take.
	launchGrace = 10 * time.Minute
)

// TeamWorker is a Team Dispatch that has not settled, with what the batch
// watcher last saw of it.
type TeamWorker struct {
	Dispatch, Ticket, Kind, Project string
	Worktree, Agent, Model          string
	LaunchedAt                      string
	Terminal                        string
	Watched                         bool // in an open batch, and in sight
	Stalled                         bool // silent through every nudge
	PaneSince                       string
	Nudges                          int
}

type floorWorker struct {
	id, project, harness, model, via string
	ticket                           string // as recorded; gatherWorkers resolves it
	cwd                              string
	activity                         *Activity
	stuckSince, stuckWhy             string
	seen                             time.Time
	on                               *floorTicket // nil: on no ticket of the floor
	title, terminal                  string
	asks                             bool
}

// gatherWorkers lists who is working and hangs each on its ticket.
func (s *Store) gatherWorkers(o Options, projects []*floorProject, byID map[string][]*floorTicket, leads []foreman.Record, agents []orca.Agent, now time.Time) []*floorWorker {
	sessions, leadTerminals := s.liveSessions(o.StateDir, leads, agents, now)
	var team []TeamWorker
	if o.TeamWorkers != nil {
		team = o.TeamWorkers()
	}
	// Newest first, so a ticket takes the kind of its latest Dispatch and that
	// Dispatch gets the session seen last.
	sort.SliceStable(team, func(i, j int) bool { return team[i].LaunchedAt > team[j].LaunchedAt })

	var out []*floorWorker
	for _, d := range team {
		w := joinSession(sessions, d)
		if w == nil {
			launched, ok := parseTime(d.LaunchedAt)
			if !d.Watched && (!ok || now.Sub(launched) >= launchGrace) {
				continue
			}
			w = &floorWorker{id: d.Dispatch, ticket: d.Ticket, seen: launched}
			if at, ok := parseTime(d.PaneSince); ok && d.Watched {
				w.seen = at
			}
			out = append(out, w)
		}
		w.via, w.ticket, w.project = "orca", d.Ticket, d.Project
		w.terminal = orStr(w.terminal, d.Terminal)
		w.harness, w.model = orStr(d.Agent, orStr(w.harness, "unknown")), orStr(d.Model, w.model)
		if d.Stalled {
			w.stuckSince, w.stuckWhy = d.PaneSince, "No report after "+strconv.Itoa(d.Nudges)+" nudges"
		}
		if t := ticketAt(byID, d.Ticket, w.cwd, d.Project); t != nil && !t.cancelled() {
			w.on = t
			if t.kind == "" && d.Kind != "ticket" && d.Kind != "phase" {
				t.kind = d.Kind
			}
		}
	}

	models, _ := Cached(&s.files, filepath.Join(o.StateDir, "analytics", "skill-usage.jsonl"), sessionModels)
	for _, w := range sessions {
		if w.via != "orca" {
			// A binding outlives its work until the next checkpoint, so a
			// finished ticket no longer says what this session is doing.
			if t := ticketAt(byID, w.ticket, w.cwd, ""); t != nil && !t.cancelled() && t.status() != "done" {
				w.on = t
				if since, why, ok := t.blocked(); ok {
					w.stuckSince, w.stuckWhy = since, why
				}
			}
			w.project = projectAt(projects, w.cwd)
			if w.project == "" {
				if t := ticketAt(byID, w.ticket, w.cwd, ""); t != nil {
					w.project = t.project.slug
				}
			}
			_, uuid, _ := strings.Cut(w.id, "-")
			w.model = models[uuid]
		}
		out = append(out, w)
	}
	out = joinAgents(out, projects, agents, leadTerminals)

	// Which tickets are on the floor depends on who is working on them.
	for _, w := range out {
		if w.on != nil {
			w.on.workers = append(w.on.workers, w)
			w.project = w.on.project.slug
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].seen.Equal(out[j].seen) {
			return out[i].seen.After(out[j].seen)
		}
		return out[i].id < out[j].id
	})
	return out
}

// workerRows renders the workers once every ticket has its stage and floor.
func workerRows(workers []*floorWorker) []Worker {
	out := []Worker{}
	for _, w := range workers {
		row := Worker{
			ID: w.id, Project: w.project, Harness: w.harness, Model: w.model, Via: w.via, Activity: w.activity,
			Title: w.title, Terminal: w.terminal, Asks: w.asks,
		}
		if w.on != nil && w.on.row.Floor != nil {
			row.Ticket, row.Stage = w.on.id, w.on.stage
		}
		if w.stuckWhy != "" {
			row.Stuck = &Stuck{Since: w.stuckSince, Why: w.stuckWhy}
		}
		if !w.seen.IsZero() {
			row.SeenAt = w.seen.UTC().Format(time.RFC3339)
		}
		out = append(out, row)
	}
	return out
}

// liveSessions are the sessions seen lately or whose terminal Orca still shows
// at work, newest first, one per terminal. Leads are left out, a lead coordinates
// workers and is not one; their terminals are returned so that Orca's row for
// one is not taken for a worker either.
func (s *Store) liveSessions(stateDir string, records []foreman.Record, agents []orca.Agent, now time.Time) ([]*floorWorker, map[string]bool) {
	leads, leadTerminals, busy := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, r := range records {
		if r.Session != "" {
			leads[r.Session] = true
		}
		if r.WorkspaceRef != "" {
			leadTerminals[r.WorkspaceRef] = true
		}
	}
	for _, a := range agents {
		if a.Handle != "" && a.State != "done" {
			busy[a.Handle] = true
		}
	}
	dir := filepath.Join(stateDir, "sessions")
	entries, _ := os.ReadDir(dir)
	var out []*floorWorker
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".yaml")
		if e.IsDir() || !ok || strings.HasPrefix(id, ".") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		f, _ := Cached(&s.files, filepath.Join(dir, e.Name()), parseFlatYAML)
		prefix, uuid, _ := strings.Cut(id, "-")
		if leads[id] || leads[uuid] {
			leadTerminals[f["terminal"]] = true
			continue
		}
		seen := info.ModTime()
		activity, _ := Cached(&s.files, filepath.Join(stateDir, "activity", id+".json"), readActivity)
		if activity != nil {
			if at, ok := parseTime(activity.At); ok && at.After(seen) {
				seen = at
			}
		}
		if now.Sub(seen) > sessionLive && !busy[f["terminal"]] {
			continue
		}
		out = append(out, &floorWorker{
			id: id, ticket: f["ticket"], cwd: f["cwd"], terminal: f["terminal"], seen: seen, activity: activity,
			harness: harnessOf(prefix), via: "direct",
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].seen.After(out[j].seen) })
	// A terminal runs one session at a time: an older file is the one before it.
	taken := map[string]bool{}
	out = slices.DeleteFunc(out, func(w *floorWorker) bool {
		old := taken[w.terminal]
		taken[w.terminal] = w.terminal != ""
		return old
	})
	return out, leadTerminals
}

// joinAgents adds what Orca knows: to the worker in the same terminal its title,
// whether it asks, and that it is idle; and a worker for every agent at work
// that no session file or Dispatch accounts for.
func joinAgents(workers []*floorWorker, projects []*floorProject, agents []orca.Agent, leadTerminals map[string]bool) []*floorWorker {
	byTerminal := map[string]*floorWorker{}
	for _, w := range workers {
		if w.terminal != "" {
			byTerminal[w.terminal] = w
		}
	}
	for _, a := range agents {
		if w := byTerminal[a.Handle]; w != nil && a.Handle != "" {
			w.title, w.asks = a.Title, a.NeedsPerson()
			if a.State == "done" && !w.seen.IsZero() {
				w.activity = &Activity{Kind: "idle", At: w.seen.UTC().Format(time.RFC3339)}
			}
			continue
		}
		if a.State == "done" || leadTerminals[a.Handle] && a.Handle != "" {
			continue
		}
		workers = append(workers, &floorWorker{
			id: orStr(a.Handle, "chat:"+a.Dir+":"+a.Title), via: "orca", harness: orStr(a.Name, "unknown"),
			project: projectAt(projects, a.Dir), title: a.Title, terminal: a.Handle, asks: a.NeedsPerson(),
		})
	}
	return workers
}

// parseFlatYAML reads the session-writer's flat key:value schema.
func parseFlatYAML(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, ln := range strings.Split(string(b), "\n") {
		ln = strings.TrimRight(ln, "\r")
		if ln == "" || strings.HasPrefix(ln, "#") || !strings.Contains(ln, ":") {
			continue
		}
		k, v, _ := strings.Cut(ln, ":")
		out[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), "'\"")
	}
	return out, nil
}

// readActivity is the session's last kind of work, nil when it is not known: a
// missing or malformed file must never read as working.
func readActivity(path string) (*Activity, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var a struct {
		V        int
		Kind, At string
	}
	if json.Unmarshal(b, &a) != nil || a.V != 1 || a.Kind == "" {
		return nil, nil
	}
	if _, ok := parseTime(a.At); !ok {
		return nil, nil
	}
	return &Activity{Kind: a.Kind, At: a.At}, nil
}

func harnessOf(prefix string) string {
	switch prefix {
	case "cc":
		return "claude"
	case "cx":
		return "codex"
	case "grok", "omp":
		return prefix
	}
	return "unknown"
}

// joinSession gives a Dispatch the session running it: one bound to its ticket,
// else one inside its worktree that is on no ticket. sessions is ordered newest first.
func joinSession(sessions []*floorWorker, d TeamWorker) *floorWorker {
	worktree := strings.TrimPrefix(d.Worktree, "path:")
	for _, match := range []func(*floorWorker) bool{
		func(w *floorWorker) bool { return d.Ticket != "" && w.ticket == d.Ticket },
		func(w *floorWorker) bool {
			return w.ticket == "" && filepath.IsAbs(worktree) && within(worktree, w.cwd)
		},
	} {
		for _, w := range sessions {
			if w.via != "orca" && match(w) {
				return w
			}
		}
	}
	return nil
}

// ticketAt finds a ticket by id. An id two projects hold is settled by the
// project named, else by the folder the session is in.
func ticketAt(byID map[string][]*floorTicket, id, cwd, project string) *floorTicket {
	found := byID[id]
	for _, t := range found {
		if t.project.slug == project || (project == "" && within(t.project.repoDir, cwd)) {
			return t
		}
	}
	if len(found) > 0 {
		return found[0]
	}
	return nil
}

// projectAt is the project whose repo folder holds cwd, the innermost winning.
func projectAt(projects []*floorProject, cwd string) string {
	slug, length := "", 0
	for _, p := range projects {
		if len(p.repoDir) > length && within(p.repoDir, cwd) {
			slug, length = p.slug, len(p.repoDir)
		}
	}
	return slug
}

// within reports whether path is dir or inside it, through symlinks too.
func within(dir, path string) bool {
	if dir == "" || path == "" {
		return false
	}
	inside := func(dir, path string) bool {
		rel, err := filepath.Rel(dir, path)
		return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	}
	if inside(dir, path) {
		return true
	}
	realDir, err1 := filepath.EvalSymlinks(dir)
	realPath, err2 := filepath.EvalSymlinks(path)
	return err1 == nil && err2 == nil && inside(realDir, realPath)
}

// sessionModels maps a harness session id to the model its latest skill run
// named.
func sessionModels(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.Contains(line, `"model"`) {
			continue
		}
		var m struct {
			Model        string `json:"model"`
			Session      string `json:"session"`
			AgentSession string `json:"agent_session"`
		}
		if json.Unmarshal([]byte(line), &m) != nil || m.Model == "" || m.Model == "unknown" {
			continue
		}
		for _, id := range []string{m.Session, m.AgentSession} {
			if id != "" {
				out[id] = m.Model
			}
		}
	}
	return out, nil
}
