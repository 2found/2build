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

func compose(state string, team ...TeamWorker) (tickets map[string]obj, workers map[string]obj, project obj) {
	var cache factory.Cache
	s := Compose(Options{
		StateDir: state, SnapshotAt: stamp(0), DecisionsCap: 10, SkillEventsCap: 10,
		Factory:     cache.Get,
		TeamWorkers: func() []TeamWorker { return team },
	})
	project, _ = s["projects"].(obj)["proj"].(obj)
	tickets, workers = map[string]obj{}, map[string]obj{}
	for _, r := range project["tickets"].(arr) {
		row := r.(obj)
		tickets[row["id"].(string)], _ = row["floor"].(obj)
	}
	for _, r := range s["workers"].(arr) {
		row := r.(obj)
		workers[row["id"].(string)] = row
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
	if f := tickets["bs-a"]; f["stage"] != "review" || f["state"] != "running" {
		t.Errorf("floor = %v", f)
	}
	if len(workers) != 2 {
		t.Fatalf("workers = %v, want the live one and the finished ticket's", workers)
	}
	w := workers["cc-live"]
	if w["ticket"] != "bs-a" || w["stage"] != "review" || w["project"] != "proj" || w["harness"] != "claude" ||
		w["via"] != "direct" || w["model"] != "opus" || w["activity"].(obj)["kind"] != "test" || w["stuck"] != nil {
		t.Errorf("worker = %v", w)
	}
	// A done ticket's session is on no ticket; a broken activity file is unknown.
	if w := workers["cx-finished"]; w["ticket"] != nil || w["stage"] != nil || w["activity"] != nil || w["project"] != "proj" || w["harness"] != "codex" {
		t.Errorf("finished = %v", w)
	}
	if name := project["factory"].(map[string]any)["name"].(factory.Text); name.En != "proj" {
		t.Errorf("name = %v", name)
	}
}

func TestFloorActivityKeepsASessionLive(t *testing.T) {
	state := t.TempDir()
	ticketOn(t, state, t.TempDir(), "bs-a", "in_progress", "implement")
	session(t, state, "cc-s", "bs-a", "/nowhere", 45*time.Minute)
	put(t, state, "activity/cc-s.json", `{"v":1,"kind":"edit","at":"`+stamp(time.Minute)+`"}`)
	if _, workers, _ := compose(state); workers["cc-s"] == nil {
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
	if w := workers["cc-s"]; w["via"] != "orca" || w["ticket"] != "bs-a" || w["stage"] != "assemble" || w["harness"] != "omp" || w["model"] != "m" {
		t.Errorf("joined = %v", w)
	}
	if f := tickets["bs-a"]; f["stage"] != "assemble" || f["state"] != "running" {
		t.Errorf("bs-a = %v", f)
	}
	w := workers["t2.d1"]
	if w["activity"] != nil || w["stuck"] == nil || tickets["bs-b"]["state"] != "stuck" || tickets["bs-b"]["why"] != "No report after 3 nudges" {
		t.Errorf("stalled = %v, floor %v", w, tickets["bs-b"])
	}
	// Unwatched and launched long ago: nothing says it is there.
	if workers["t3.d1"] != nil || tickets["bs-c"]["state"] != "waiting" {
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
	if w := workers["cc-s"]; w == nil || w["ticket"] != "bs-mine" || w["via"] == "orca" {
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
		s := Compose(Options{StateDir: state, SnapshotAt: stamp(0), Factory: cache.Get})
		p := s["projects"].(obj)["proj"].(obj)
		view := p["factory"].(map[string]any)
		row := p["tickets"].(arr)[0].(obj)
		return row["floor"].(obj)["stage"].(string), view["check"].(map[string]any)["problems"].([]map[string]any), view["fallback"]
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
	panics := Compose(Options{StateDir: state, SnapshotAt: stamp(0), Factory: func(string) (*factory.Factory, []factory.Problem, string) { panic("boom") }})
	if panics["projects"].(obj)["proj"].(obj)["factory"] == nil {
		t.Error("a panicking factory took the project's block")
	}
}
