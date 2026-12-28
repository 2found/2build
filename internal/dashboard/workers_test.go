package dashboard

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/2found/2build/internal/factory"
)

// ticketOn writes one ticket whose run is at step, in a repo folder the
// manifest names.
func ticketOn(t *testing.T, state, repo, id, status, step string) {
	t.Helper()
	dir := "projects/proj/tickets/" + id + "/"
	put(t, state, dir+"index.json", `{"id":"`+id+`","status":"`+status+`","updated_at":"`+stamp(time.Minute)+`"}`)
	put(t, state, dir+"checkpoint.json", `{"step":"`+step+`","status":"in_progress","updated_at":"`+stamp(time.Minute)+`"}`)
	put(t, state, dir+"manifest.yaml", "ticket: "+id+"\nrepos:\n  - name: proj\n    canonical: "+repo+"\n")
}

func session(t *testing.T, state, id, ticketID, cwd string, ago time.Duration) {
	t.Helper()
	aged(t, put(t, state, "sessions/"+id+".yaml", "version: 1\nticket: "+ticketID+"\ncwd: "+cwd+"\n"), ago)
}

func compose(state string, team ...TeamWorker) (tickets map[string]Floor, workers map[string]Worker, project *Project) {
	var cache factory.Cache
	s := Compose(Options{
		StateDir:    state,
		Factory:     cache.Get,
		TeamWorkers: func() []TeamWorker { return team },
	})
	project = s.Projects["proj"]
	tickets, workers = map[string]Floor{}, map[string]Worker{}
	for _, row := range project.Tickets {
		if row.Floor != nil {
			tickets[row.ID] = *row.Floor
		}
	}
	for _, w := range s.Workers {
		workers[w.ID] = w
	}
	return tickets, workers, project
}

func TestFloorDirectSessionOnMain(t *testing.T) {
	state, repo := t.TempDir(), t.TempDir()
	ticketOn(t, state, repo, "bs-a", "in_progress", "review-pr")
	ticketOn(t, state, repo, "bs-old", "done", "done")
	session(t, state, "cc-live", "bs-a", repo, 2*time.Minute)
	session(t, state, "cx-finished", "bs-old", filepath.Join(repo, "sub"), time.Minute)
	session(t, state, "cc-gone", "bs-a", repo, 31*time.Minute)
	session(t, state, "cc-lead", "bs-a", repo, time.Minute)
	put(t, state, "foremen/fm-a.yaml", "id: fm-a\nsession: lead\n")
	put(t, state, "activity/cc-live.json", `{"v":1,"kind":"test","at":"`+stamp(time.Minute)+`"}`)
	put(t, state, "activity/cx-finished.json", `{"v":1,"kind":`)
	put(t, state, "analytics/skill-usage.jsonl", `{"skill":"qa","agent_session":"live","model":"opus"}`+"\n")

	tickets, workers, project := compose(state)
	if f := tickets["bs-a"]; f.Stage != "review" || f.State != "running" {
		t.Errorf("floor = %v", f)
	}
	if len(workers) != 2 {
		t.Fatalf("workers = %v, want the live one and the finished ticket's", workers)
	}
	w := workers["cc-live"]
	if w.Ticket != "bs-a" || w.Stage != "review" || w.Project != "proj" || w.Harness != "claude" ||
		w.Via != "direct" || w.Model != "opus" || w.Activity.Kind != "test" || w.Stuck != nil {
		t.Errorf("worker = %v", w)
	}
	// A done ticket's session is on no ticket; a broken activity file is unknown.
	if w := workers["cx-finished"]; w.Ticket != "" || w.Stage != "" || w.Activity != nil || w.Project != "proj" || w.Harness != "codex" {
		t.Errorf("finished = %v", w)
	}
	// A project without files of its own draws the shared line.
	if project.Factory != nil || project.Dir != repo {
		t.Errorf("project = %+v", project)
	}
}

func TestFloorActivityKeepsASessionLive(t *testing.T) {
	state := t.TempDir()
	ticketOn(t, state, t.TempDir(), "bs-a", "in_progress", "implement")
	session(t, state, "cc-s", "bs-a", "/nowhere", 45*time.Minute)
	put(t, state, "activity/cc-s.json", `{"v":1,"kind":"edit","at":"`+stamp(time.Minute)+`"}`)
	if _, workers, _ := compose(state); workers["cc-s"].ID == "" {
		t.Error("a session with recent activity is not listed")
	}
}

func TestFloorTeamDispatches(t *testing.T) {
	state, repo, worktree := t.TempDir(), t.TempDir(), t.TempDir()
	for _, id := range []string{"bs-a", "bs-b", "bs-c"} {
		ticketOn(t, state, repo, id, "in_progress", "implement")
	}
	session(t, state, "cc-s", "", worktree, time.Minute)
	tickets, workers, _ := compose(state,
		TeamWorker{Dispatch: "t1.d1", Ticket: "bs-a", Kind: "integration", Project: "proj", Agent: "omp", Model: "m", Worktree: worktree, LaunchedAt: stamp(time.Hour)},
		TeamWorker{Dispatch: "t2.d1", Ticket: "bs-b", Kind: "ticket", Project: "proj", Agent: "claude", LaunchedAt: stamp(time.Hour), Watched: true, Stalled: true, Nudges: 3, PaneSince: stamp(time.Minute)},
		TeamWorker{Dispatch: "t3.d1", Ticket: "bs-c", Kind: "ticket", Project: "proj", Agent: "claude", LaunchedAt: stamp(time.Hour)},
	)
	// Joined by worktree: one worker, the session's id and the Dispatch's facts.
	if w := workers["cc-s"]; w.Via != "orca" || w.Ticket != "bs-a" || w.Stage != "assemble" || w.Harness != "omp" || w.Model != "m" {
		t.Errorf("joined = %v", w)
	}
	if f := tickets["bs-a"]; f.Stage != "assemble" || f.State != "running" {
		t.Errorf("bs-a = %v", f)
	}
	w := workers["t2.d1"]
	if w.Activity != nil || w.Stuck == nil || tickets["bs-b"].State != "stuck" || tickets["bs-b"].Why != "No report after 3 nudges" {
		t.Errorf("stalled = %v, floor %v", w, tickets["bs-b"])
	}
	// Unwatched and launched long ago: nothing says it is there.
	if workers["t3.d1"].ID != "" || tickets["bs-c"].State != "waiting" {
		t.Errorf("unseen dispatch = %v, floor %v", workers["t3.d1"], tickets["bs-c"])
	}
}

// A Dispatch in the primary checkout must not take over a session there that is
// on another ticket.
func TestFloorDispatchLeavesABoundSession(t *testing.T) {
	state, repo := t.TempDir(), t.TempDir()
	ticketOn(t, state, repo, "bs-a", "in_progress", "implement")
	ticketOn(t, state, repo, "bs-mine", "in_progress", "implement")
	session(t, state, "cc-s", "bs-mine", repo, time.Minute)
	_, workers, _ := compose(state,
		TeamWorker{Dispatch: "t1.d1", Ticket: "bs-a", Kind: "ticket", Project: "proj", Agent: "claude", Worktree: repo, LaunchedAt: stamp(time.Minute)})
	if w := workers["cc-s"]; w.Ticket != "bs-mine" || w.Via == "orca" {
		t.Errorf("the session on another ticket = %v", w)
	}
}

func TestFloorFollowsTheFactoryFiles(t *testing.T) {
	state, repo := t.TempDir(), t.TempDir()
	ticketOn(t, state, repo, "bs-a", "in_progress", "polish")
	write := func(body string) {
		put(t, repo, ".babysit/factory/workflows/default.yaml", body)
	}
	write("blueprint:\n  start: { to: polish }\n  stages:\n    polish:\n      displayName: Polish\n      steps: [polish, \"*\"]\n      to: end\n")
	var cache factory.Cache
	floor := func() (string, []map[string]any, any) {
		p := Compose(Options{StateDir: state, Factory: cache.Get}).Projects["proj"]
		if p.Factory == nil {
			t.Fatal("a project with its own files has no factory")
		}
		return p.Tickets[0].Floor.Stage, p.Factory["check"].(map[string]any)["problems"].([]map[string]any), p.Factory["fallback"]
	}
	if stage, problems, fallback := floor(); stage != "polish" || len(problems) != 0 || fallback != nil {
		t.Fatalf("custom stage: %s %v %v", stage, problems, fallback)
	}
	write("blueprint: [")
	if stage, problems, fallback := floor(); stage != "polish" || len(problems) == 0 || fallback != "last" {
		t.Errorf("broken: %s %v %v", stage, problems, fallback)
	}
	cache = factory.Cache{}
	if stage, _, fallback := floor(); stage != "build" || fallback != "builtin" {
		t.Errorf("broken on a cold start: %s %v", stage, fallback)
	}
	if err := os.RemoveAll(filepath.Join(repo, ".babysit")); err != nil {
		t.Fatal(err)
	}
	panics := Compose(Options{StateDir: state, Factory: func(string) (*factory.Factory, []factory.Problem, string) { panic("boom") }})
	if p := panics.Projects["proj"]; p.Tickets[0].Floor == nil {
		t.Error("a panicking factory took the project's floor")
	}
}
