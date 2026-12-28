package cmd

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/ticket"
)

// floorTeam adds one open Dispatch on the sandbox's ticket, stalled in the
// lead's open batch.
func floorTeam(t *testing.T, state string) foreman.Task {
	t.Helper()
	task, err := foreman.CreateTask("fm-a", "bs-aaaa1111", "ticket", []byte("spec"))
	if err != nil {
		t.Fatal(err)
	}
	task, err = foreman.UpdateTask(task.ID, func(tk *foreman.Task) error {
		tk.ProjectHome = filepath.Join(state, "projects", "proj")
		_, err := tk.OpenDispatch(foreman.Dispatch{Agent: "claude", Model: "opus"})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	err = saveBatch("fm-a", foremanBatch{ID: "fm-a-1", Tasks: []batchMember{{
		Task: task.ID, Dispatch: task.Current().ID, Stalled: true, Nudges: 2, Since: "2026-01-02T03:04:05Z",
	}}})
	if err != nil {
		t.Fatal(err)
	}
	return task
}

func TestFloorTeamWorkersFromTasksAndBatch(t *testing.T) {
	s, _ := sandboxServer(t)
	state := s.stateDir
	task := floorTeam(t, state)

	got := teamWorkers(state)
	if len(got) != 1 {
		t.Fatalf("workers = %+v", got)
	}
	w := got[0]
	if w.Dispatch != task.Current().ID || w.Ticket != "bs-aaaa1111" || w.Project != "proj" || w.Model != "opus" ||
		!w.Watched || !w.Stalled || w.Nudges != 2 || w.PaneSince == "" {
		t.Errorf("worker = %+v", w)
	}
	// A settled batch is no longer watched.
	b, _ := loadBatchIn(state, "fm-a")
	b.WokeAt = isoNow()
	if err := saveBatch("fm-a", b); err != nil {
		t.Fatal(err)
	}
	if w := teamWorkers(state)[0]; w.Watched || w.Stalled {
		t.Errorf("after the batch closed = %+v", w)
	}
}

func TestFloorSnapshotCarriesTheTeamWorker(t *testing.T) {
	s, _ := sandboxServer(t)
	floorTeam(t, s.stateDir)
	got := snapshot(t, s)
	if len(got.Workers) != 1 || got.Workers[0].Via != "orca" {
		t.Errorf("workers = %+v", got.Workers)
	}
	if floor := got.Projects["proj"].Tickets[0].Floor; floor == nil || floor.State != "stuck" {
		t.Errorf("floor = %+v", floor)
	}
}

func TestCheckpointWritesTheStage(t *testing.T) {
	t.Setenv("BABYSIT_SKIP_COMMENT", "1")
	isolateSessions(t)
	repo := initSnapshotRepo(t)
	t.Chdir(repo)
	project := filepath.Join(t.TempDir(), "project")
	path := filepath.Join(project, "tickets", "ap-04", "checkpoint.json")
	mustMkdirAll(t, filepath.Dir(path))
	a := &apState{slug: "project", branch: "main", ticket: "ap-04", stateRoot: project}
	at := func(step string) map[string]interface{} {
		t.Helper()
		if err := a.checkpointV2(checkpointV2Input{Ticket: "ap-04", Workflow: "builder", Step: step, Status: "in_progress", Force: true}); err != nil {
			t.Fatal(err)
		}
		stage, _ := ticket.ReadDoc(path)["stage"].(map[string]interface{})
		return stage
	}

	first := at("implement")
	if first["id"] != "build" || first["step"] != "implement" {
		t.Fatalf("stage = %v", first)
	}
	// Same stage: since stands. A new stage restamps it.
	cp := ticket.ReadDoc(path)
	cp["stage"].(map[string]interface{})["since"] = "2026-01-02T03:04:05Z"
	if err := writeJSONAtomic(path, cp); err != nil {
		t.Fatal(err)
	}
	if s := at("implement-m3"); s["id"] != "build" || s["step"] != "implement-m3" || s["since"] != "2026-01-02T03:04:05Z" {
		t.Errorf("same stage = %v", s)
	}
	if s := at("qa"); s["id"] != "qa" || s["since"] == "2026-01-02T03:04:05Z" {
		t.Errorf("new stage = %v", s)
	}

	// The project's files answer when they are sound, the built-in when not.
	mustMkdirAll(t, filepath.Join(repo, ".babysit", "factory", "workflows"))
	workflow := filepath.Join(repo, ".babysit", "factory", "workflows", "default.yaml")
	mustWrite(t, workflow, "blueprint:\n  start: { to: polish }\n  stages:\n    polish:\n      displayName: Polish\n      steps: [\"*\"]\n      to: end\n")
	if s := at("qa"); s["id"] != "polish" {
		t.Errorf("custom stage = %v", s)
	}
	mustWrite(t, workflow, "blueprint: [")
	if s := at("qa"); s["id"] != "qa" {
		t.Errorf("broken files = %v", s)
	}
}

// `bbs team snapshot` reads none of what the floor added.
func TestTeamSnapshotIgnoresTheCheckpointStage(t *testing.T) {
	home := isolateSessions(t)
	env := identity.Env{ProjectHome: filepath.Join(home, "projects", "proj"), Slug: "proj", Ticket: "bs-aaaa1111"}
	st := ticket.New(env)
	st.EnsureDirs()
	mustWrite(t, st.IndexPath(), `{"id":"bs-aaaa1111","status":"in_progress"}`)
	read := func(checkpoint string) string {
		t.Helper()
		mustWrite(t, filepath.Join(st.Home(), "checkpoint.json"), checkpoint)
		s, err := projectRead(st)
		if err != nil {
			t.Fatal(err)
		}
		s.Observed = time.Time{}.Format(time.RFC3339)
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	plain := read(`{"schema_version":2,"ticket":"bs-aaaa1111","step":"qa"}`)
	staged := read(`{"schema_version":2,"ticket":"bs-aaaa1111","step":"qa","stage":{"id":"qa","step":"qa","since":"2026-01-02T03:04:05Z"}}`)
	if plain != staged {
		t.Errorf("team snapshot changed:\n%s\n%s", plain, staged)
	}
}
