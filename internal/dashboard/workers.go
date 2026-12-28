package dashboard

// The workers: sessions seen lately, and the Team's unsettled Dispatches. A
// Dispatch and the session running it are one worker.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/2found/2build/internal/foreman"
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
	Watched                         bool // in an open batch, and in sight
	Stalled                         bool // silent through every nudge
	PaneSince                       string
	Nudges                          int
}

type floorWorker struct {
	id, project, harness, model, via string
	ticket                           string // as recorded; gatherWorkers resolves it
	cwd                              string
	activity                         obj
	stuckSince, stuckWhy             string
	seen                             time.Time
	on                               *floorTicket // nil: on no ticket of the floor
}

// gatherWorkers lists who is working and hangs each on its ticket.
func gatherWorkers(o Options, projects []*floorProject, byID map[string][]*floorTicket, skillEvents arr, now time.Time) []*floorWorker {
	sessions := liveSessions(o.StateDir, now)
	var team []TeamWorker
	if o.TeamWorkers != nil {
		team = o.TeamWorkers()
	}
	// Newest first, so a ticket takes the kind of its latest Dispatch and that
	// Dispatch gets the session seen last.
	sort.SliceStable(team, func(i, j int) bool { return team[i].LaunchedAt > team[j].LaunchedAt })
	sort.SliceStable(sessions, func(i, j int) bool { return sessions[i].seen.After(sessions[j].seen) })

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

	models := sessionModels(skillEvents)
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

	// Which tickets are on the floor depends on who is working on them.
	for _, w := range out {
		if w.on != nil {
			w.on.workers = append(w.on.workers, w)
			w.project = w.on.project.slug
		}
	}
	// With one project selected, the others' workers are not in this snapshot.
	kept := out[:0]
	for _, w := range out {
		known := false
		for _, p := range projects {
			known = known || p.slug == w.project
		}
		if !known {
			w.project = ""
		}
		if known || o.SlugOverride == "" {
			kept = append(kept, w)
		}
	}
	sort.SliceStable(kept, func(i, j int) bool {
		if !kept[i].seen.Equal(kept[j].seen) {
			return kept[i].seen.After(kept[j].seen)
		}
		return kept[i].id < kept[j].id
	})
	return kept
}

// workerRows renders the workers once every ticket has its stage and floor.
func workerRows(workers []*floorWorker) arr {
	out := arr{}
	for _, w := range workers {
		row := obj{
			"id": w.id, "project": w.project, "ticket": nil, "stage": nil,
			"harness": w.harness, "model": nilIfEmpty(w.model), "via": w.via,
			"activity": nil, "stuck": nil, "seen_at": nil,
		}
		if w.on != nil && w.on.row["floor"] != nil {
			row["ticket"], row["stage"] = w.on.id, w.on.stage
		}
		if w.activity != nil {
			row["activity"] = w.activity
		}
		if w.stuckWhy != "" {
			row["stuck"] = obj{"since": nilIfEmpty(w.stuckSince), "why": w.stuckWhy}
		}
		if !w.seen.IsZero() {
			row["seen_at"] = w.seen.UTC().Format(time.RFC3339)
		}
		out = append(out, row)
	}
	return out
}

// liveSessions are the sessions seen lately, leads left out: a lead coordinates
// workers and is not one.
func liveSessions(stateDir string, now time.Time) []*floorWorker {
	leads := map[string]bool{}
	for _, r := range foreman.ListIn(filepath.Join(stateDir, "foremen")) {
		if r.Session != "" {
			leads[r.Session] = true
		}
	}
	dir := filepath.Join(stateDir, "sessions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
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
		prefix, uuid, _ := strings.Cut(id, "-")
		if leads[id] || leads[uuid] {
			continue
		}
		seen := info.ModTime()
		activity, at := readActivity(filepath.Join(stateDir, "activity", id+".json"))
		if at.After(seen) {
			seen = at
		}
		if now.Sub(seen) > sessionLive {
			continue
		}
		f := parseFlatYAML(filepath.Join(dir, e.Name()))
		out = append(out, &floorWorker{
			id: id, ticket: f["ticket"], cwd: f["cwd"], seen: seen, activity: activity,
			harness: harnessOf(prefix), via: "direct",
		})
	}
	return out
}

// readActivity is the session's last kind of work, nil when it is not known: a
// missing or malformed file must never read as working.
func readActivity(path string) (obj, time.Time) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, time.Time{}
	}
	var a struct {
		V        int
		Kind, At string
	}
	if json.Unmarshal(b, &a) != nil || a.V != 1 || a.Kind == "" {
		return nil, time.Time{}
	}
	at, ok := parseTime(a.At)
	if !ok {
		return nil, time.Time{}
	}
	return obj{"kind": a.Kind, "at": a.At}, at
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
func sessionModels(skillEvents arr) map[string]string {
	out := map[string]string{}
	for _, r := range skillEvents {
		m, _ := r.(map[string]interface{})
		model, _ := m["model"].(string)
		if model == "" || model == "unknown" {
			continue
		}
		for _, k := range []string{"session", "agent_session"} {
			if id, _ := m[k].(string); id != "" {
				out[id] = model
			}
		}
	}
	return out
}
