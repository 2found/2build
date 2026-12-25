package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/orca"
	"github.com/2found/2build/internal/ticket"
)

// queueFixture is taskFixture on a machine whose load the test sets, with the
// watcher's retry running in process instead of as a bbs child.
func queueFixture(t *testing.T) (load *float64, log string) {
	t.Helper()
	_, log = taskFixture(t)
	bin := filepath.Join(filepath.Dir(log), "bin", "orca")
	stub, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	served := strings.Replace(string(stub), "else:\n    out({})", `elif args[:2] == ["terminal", "list"]:
    out({"terminals": [{"handle": h, "title": h, "connected": True, "agentIdentity": "codex"} for h in ("fm-task", "term_new")]})
else:
    out({})`, 1)
	if err := os.WriteFile(bin, []byte(served), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := foreman.Save(foreman.Record{ID: "fm-task", WorkspaceTitle: "fm-task", Agent: "codex", Heartbeat: foreman.Now()}); err != nil {
		t.Fatal(err)
	}
	load = new(float64)
	oldBroker, oldRun := newResourceBroker, runQueuedLaunch
	newResourceBroker = func() *foreman.ResourceBroker {
		return &foreman.ResourceBroker{Dir: filepath.Join(os.Getenv("BABYSIT_HOME"), "resources"), Probe: func() foreman.HostResources {
			// A load above the CPUs comes with no free memory: load alone does
			// not hold a team's first worker.
			host := foreman.HostResources{CPUs: 8, TotalMemoryBytes: 32 << 30, AvailableMemoryBytes: 16 << 30, MemoryKnown: true, Load1: *load, LoadKnown: true}
			if *load > 8 {
				host.AvailableMemoryBytes = 1 << 30
			}
			return host
		}}
	}
	runQueuedLaunch = func(task foreman.Task) error { return foremanTask([]string{"launch", task.ID}) }
	t.Cleanup(func() { newResourceBroker, runQueuedLaunch = oldBroker, oldRun })
	return load, log
}

func launches(t *testing.T, log string) (n int) {
	t.Helper()
	calls, _ := os.ReadFile(log)
	return strings.Count(string(calls), "agent launch")
}

func handoffCount(t *testing.T) int {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(os.Getenv("BABYSIT_PROJECT_HOME"), "tickets", "bs-child", "handoffs", "*.md"))
	return len(files)
}

// A launch on a busy machine waits on its Task: the lead hands it to the batch
// and ends its turn, and the watcher starts it, once, when load drops.
func TestQueuedLaunchStartsFromTheWatcher(t *testing.T) {
	load, log := queueFixture(t)
	*load = 20
	task := createTask(t, "fm-task", "--kind", "ticket")
	out := captureStdout(t, func() {
		if err := foremanTask([]string{"launch", task, "--agent", "codex", "--worktree", t.TempDir(),
			"--profile", "standard", "--phase-class", "critical"}); err != nil {
			t.Fatal(err)
		}
	})
	if !strings.Contains(out, "ADMISSION=queued\n") || launches(t, log) != 0 {
		t.Fatalf("queued launch: %q, %d launches", out, launches(t, log))
	}
	if !ticketHasWorker("bs-child") {
		t.Fatal("a queued ticket reads as undispatched, so next would dispatch it twice")
	}
	out = captureStdout(t, func() {
		if err := foremanBatchCommand([]string{"fm-task", "--tasks", task}); err != nil {
			t.Fatal(err)
		}
		if err := foremanBatchCommand([]string{"show", "fm-task"}); err != nil {
			t.Fatal(err)
		}
	})
	if !strings.Contains(out, "STATUS=queued") || !strings.Contains(out, `QUEUED_FOR="memory pressure`) {
		t.Fatalf("batch show: %q", out)
	}
	client, err := orca.Preflight()
	if err != nil {
		t.Fatal(err)
	}
	r, _ := foreman.Load("fm-task")
	now, handoffs := time.Now(), handoffCount(t)
	tick := func(at time.Time) (line string) {
		captureStdout(t, func() { line = watchTick(client, r, batchWatchOpts(), at) })
		return line
	}
	if line := tick(now); line != "" || launches(t, log) != 0 || handoffCount(t) != handoffs {
		t.Fatalf("still busy: %q, %d launches, %d new handoffs", line, launches(t, log), handoffCount(t)-handoffs)
	}
	// Past the budget of a silent worker the lead hears it once.
	if line := tick(now.Add(31 * time.Minute)); !strings.Contains(line, "queued:"+task) {
		t.Fatalf("long wait: %q", line)
	}
	if line := tick(now.Add(32 * time.Minute)); line != "" {
		t.Fatalf("repeated wake: %q", line)
	}
	*load = 1
	if line := tick(now.Add(33 * time.Minute)); !strings.Contains(line, "LAUNCHED "+task) || launches(t, log) != 1 {
		t.Fatalf("room again: %q, %d launches", line, launches(t, log))
	}
	tk, _ := foreman.LoadTask(task)
	if d := tk.Current(); tk.Queued != nil || d == nil || d.Status != foreman.DispatchOpen || d.Model == "" {
		t.Fatalf("task after launch: %+v", tk)
	}
	tick(now.Add(34 * time.Minute))
	if b, _ := loadBatch("fm-task"); b.Tasks[0].Status != foreman.DispatchOpen || launches(t, log) != 1 {
		t.Fatalf("batch member %+v, %d launches", b.Tasks[0], launches(t, log))
	}
}

// One queued launch starts per tick: load follows a new worker with a delay.
func TestQueuedLaunchesStartOnePerTick(t *testing.T) {
	load, log := queueFixture(t)
	*load = 20
	a, b := createTask(t, "fm-task"), createTask(t, "fm-task")
	captureStdout(t, func() {
		for _, task := range []string{a, b} {
			if err := foremanTask([]string{"launch", task, "--agent", "codex", "--worktree", t.TempDir(), "--profile", "standard"}); err != nil {
				t.Fatal(err)
			}
		}
		*load = 1
		batch := foremanBatch{Tasks: []batchMember{{Task: a}, {Task: b}}}
		batchStartQueued(&batch, batchWatchOpts(), time.Now())
		if launches(t, log) != 1 {
			t.Fatalf("first tick started %d", launches(t, log))
		}
		batchStartQueued(&batch, batchWatchOpts(), time.Now())
	})
	if launches(t, log) != 2 {
		t.Fatalf("second tick left %d started", launches(t, log))
	}
}

// A launch that cannot start says so once and gives its capacity back.
func TestQueuedLaunchFailureOwesTheLeadOneWake(t *testing.T) {
	load, _ := queueFixture(t)
	*load = 20
	task := createTask(t, "fm-task")
	captureStdout(t, func() {
		if err := foremanTask([]string{"launch", task, "--agent", "codex", "--worktree", t.TempDir(), "--profile", "standard"}); err != nil {
			t.Fatal(err)
		}
	})
	runQueuedLaunch = func(foreman.Task) error { return os.ErrPermission }
	b := foremanBatch{Tasks: []batchMember{{Task: task}}}
	if _, attention := batchStartQueued(&b, batchWatchOpts(), time.Now()); strings.Join(attention, ",") != "launch-failed:"+task {
		t.Fatalf("attention %v", attention)
	}
	b.Reported = []string{"launch-failed:" + task}
	if _, attention := batchStartQueued(&b, batchWatchOpts(), time.Now()); len(attention) != 0 {
		t.Fatalf("repeated attention %v", attention)
	}
	// Handing the batch over again re-arms it: a second failure is news.
	captureStdout(t, func() {
		if err := saveBatch("fm-task", b); err != nil {
			t.Fatal(err)
		}
		if err := foremanBatchCommand([]string{"fm-task", "--tasks", task}); err != nil {
			t.Fatal(err)
		}
	})
	if again, _ := loadBatch("fm-task"); len(again.Reported) != 0 {
		t.Fatalf("re-armed batch still counts %v as delivered", again.Reported)
	}
	captureStdout(t, func() {
		if err := foremanTask([]string{"abandon", task, "--reason", "not needed"}); err != nil {
			t.Fatal(err)
		}
	})
	if tk, _ := foreman.LoadTask(task); tk.Queued != nil {
		t.Fatal("abandon left the launch queued")
	}
}

// A ticket keeps one route: the first launch pins it and a repair launched
// without one follows it. Hard work still has to name its reason.
func TestLaunchPinsAndFollowsTheTicketRoute(t *testing.T) {
	_, log := queueFixture(t)
	first := createTask(t, "fm-task", "--kind", "ticket")
	// The policy is the primary checkout's: its settings file is untracked, so
	// the ticket's worktree does not have it.
	repo := copyRepo(t, "f", "a\n")
	worktree := filepath.Join(t.TempDir(), "wt")
	runGit(t, repo, "worktree", "add", "-q", "--detach", worktree)
	mustMkdirAll(t, filepath.Join(repo, ".babysit"))
	mustWrite(t, filepath.Join(repo, ".babysit", "settings.json"),
		`{"foreman":{"models":{"tiers":{"max":{"codex":{"model":"repo-model"}}}}}}`)
	launch := []string{"launch", first, "--agent", "codex", "--worktree", worktree, "--profile", "standard", "--complexity", "hard", "--phase-class", "critical"}
	if err := foremanTask(launch); err == nil || !strings.Contains(err.Error(), "--hard-reason") || launches(t, log) != 0 {
		t.Fatalf("hard without a reason: %v", err)
	}
	captureStdout(t, func() {
		if err := foremanTask(append(launch, "--hard-reason", "auth")); err != nil {
			t.Fatal(err)
		}
	})
	doc := ticket.ReadDoc(storeForTicket(resolveProject(), "bs-child").IndexPath())
	if doc.Get("pointers.worker_agent") != "codex" || doc.Get("pointers.worker_model") != "repo-model" {
		t.Fatalf("route not pinned: agent %q model %q", doc.Get("pointers.worker_agent"), doc.Get("pointers.worker_model"))
	}
	repair := createTask(t, "fm-task", "--kind", "repair")
	captureStdout(t, func() {
		if err := foremanTask([]string{"launch", repair, "--worktree", t.TempDir(), "--profile", "standard"}); err != nil {
			t.Fatal(err)
		}
	})
	tk, _ := foreman.LoadTask(repair)
	if d := tk.Current(); d.Agent != "codex" || d.Model != doc.Get("pointers.worker_model") {
		t.Fatalf("repair route %+v", d)
	}
}

func TestTeamListHidesTeamsNotSeenForAWeek(t *testing.T) {
	t.Setenv("BABYSIT_HOME", t.TempDir())
	for id, seen := range map[string]time.Time{"fm-new": time.Now(), "fm-old": time.Now().Add(-8 * 24 * time.Hour)} {
		if err := foreman.Save(foreman.Record{ID: id, Heartbeat: seen.UTC().Format(time.RFC3339)}); err != nil {
			t.Fatal(err)
		}
	}
	list := func(args ...string) string {
		return captureStdout(t, func() {
			if err := foremanList(args); err != nil {
				t.Fatal(err)
			}
		})
	}
	if out := list(); !strings.Contains(out, "fm-new") || strings.Contains(out, "fm-old") || !strings.Contains(out, "1 more not seen") {
		t.Fatalf("default list %q", out)
	}
	if out := list("--all"); !strings.Contains(out, "fm-old") || strings.Contains(out, "more not seen") {
		t.Fatalf("full list %q", out)
	}
}
