package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/2found/2build/internal/identity"
)

func queued(t *testing.T, s *dashServer, project, text string) string {
	t.Helper()
	got := answer(t, s, "/api/requests", `{"project":"`+project+`","text":"`+text+`"}`, http.StatusOK)
	if got["line"] != lineQueued {
		t.Fatalf("answer = %v", got)
	}
	return got["ticket"].(string)
}

// dirty changes the checkout's tracked file and returns the undo. The content
// is read back: copyRepo keeps one template per file name, whatever body a
// later caller asks for.
func dirty(t *testing.T, repo string) (clean func()) {
	t.Helper()
	path := filepath.Join(repo, "a.txt")
	was, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, path, string(was)+"more\n")
	return func() { mustWrite(t, path, string(was)) }
}

// The runner starts the oldest queued ticket once the checkout is free, one per
// checkout, and the row says why the others wait.
func TestQueueStartsTheOldestWhenTheCheckoutIsFree(t *testing.T) {
	s, repo, calls := startBench(t)
	project := addRepo(t, s, repo)
	clean := dirty(t, repo)
	first, second := queued(t, s, project, "First"), queued(t, s, project, "Second")
	// Seconds-resolution stamps tie; make the order plain.
	st, _ := s.ticketStore(project, first)
	if err := writeLine(st, lineEntry{State: lineQueued, At: "2026-01-01T00:00:00Z", Auto: true}); err != nil {
		t.Fatal(err)
	}
	why := func(id string) string {
		for _, row := range snapshot(t, s).Projects[project].Tickets {
			if row.ID == id && row.Line != nil {
				return row.Line.Why
			}
		}
		return ""
	}

	s.stepQueue()
	if got := why(first); !strings.Contains(got, "1 changed file") || why(second) != got {
		t.Errorf("why = %q, %q", got, why(second))
	}
	if strings.Contains(orcaCalls(t, calls), "terminal create") {
		t.Fatal("a taken checkout started a ticket")
	}

	clean()
	s.stepQueue()
	if e, _ := lineOf(t, s, project, first); e.State != lineStarted || !e.Auto {
		t.Fatalf("first = %+v, why %q", e, s.queue.waiting(project, first))
	}
	if got := why(second); got != "waits its turn" {
		t.Errorf("second: %q", got)
	}
	// Orca does not list the new session yet: the checkout is still not free.
	s.stepQueue()
	if e, _ := lineOf(t, s, project, second); e.State != lineQueued {
		t.Errorf("second = %+v", e)
	}
	if n := strings.Count(orcaCalls(t, calls), "terminal create"); n != 1 {
		t.Errorf("%d sessions opened", n)
	}
}

func TestQueueSkipsHeldTicketsAndBacksOffAFailure(t *testing.T) {
	s, repo, calls := startBench(t)
	project := addRepo(t, s, repo)
	clean := dirty(t, repo)
	paused, broken := queued(t, s, project, "Paused"), queued(t, s, project, "Broken")
	answer(t, s, "/api/tickets/"+project+"/"+paused+"/control", `{"action":"pause"}`, http.StatusOK)
	clean()
	stub := os.Getenv("ORCA_CLI_COMMAND")
	b, _ := os.ReadFile(stub)
	mustWrite(t, stub, strings.Replace(string(b), `"terminal create") echo '{"ok":true,"result":{"terminal":{"handle":"term_new"}}}'`,
		`"terminal create") echo '{"ok":false,"error":{"message":"no room"}}'; exit 1`, 1))

	s.stepQueue()
	s.stepQueue()
	if n := strings.Count(orcaCalls(t, calls), "terminal create"); n != 1 {
		t.Errorf("a failure was retried at once: %d tries", n)
	}
	if e, _ := lineOf(t, s, project, broken); e.State != lineQueued || !strings.Contains(e.Why, "no room") {
		t.Errorf("broken = %+v, why %q", e, s.queue.waiting(project, broken))
	}
	if e, _ := lineOf(t, s, project, paused); e.State != lineQueued || e.Why != "" {
		t.Errorf("paused = %+v", e)
	}
}

// A ticket someone began without the queue leaves it.
func TestQueueLetsGoOfWorkThatBegan(t *testing.T) {
	s, repo, calls := startBench(t)
	project := addRepo(t, s, repo)
	clean := dirty(t, repo)
	id := queued(t, s, project, "By hand")
	st, _ := s.ticketStore(project, id)
	if err := statusSet(st, "in_progress", "test"); err != nil {
		t.Fatal(err)
	}
	clean()
	s.stepQueue()
	if e, _ := lineOf(t, s, project, id); e.State != "" || strings.Contains(orcaCalls(t, calls), "terminal create") {
		t.Errorf("line = %+v", e)
	}
	answer(t, s, "/api/tickets/"+project+"/"+id+"/start", `{"now":true}`, http.StatusConflict)
}

func TestSessionWriterRecordsTerminalAndProjectDir(t *testing.T) {
	s, repo, _ := startBench(t)
	project := addRepo(t, s, repo)
	home := filepath.Join(s.stateDir, "projects", project)
	if err := os.Remove(filepath.Join(home, "dir")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORCA_TERMINAL_HANDLE", "term_7")
	t.Setenv("BABYSIT_PROJECT_HOME", "")
	recordProjectDir(repo)
	if got := identity.ProjectDir(home); got != repo {
		t.Errorf("dir = %q, want %q", got, repo)
	}
	// A second clone does not move the project.
	clone := filepath.Join(t.TempDir(), filepath.Base(repo))
	gitIn(t, repo, "clone", "-q", ".", clone)
	recordProjectDir(clone)
	if got := identity.ProjectDir(home); got != repo {
		t.Errorf("moved to %q", got)
	}
	sessions := filepath.Join(s.stateDir, "sessions")
	writeSessionRecord(sessions, "cc-x", repo, "", false)
	b, _ := os.ReadFile(filepath.Join(sessions, "cc-x.yaml"))
	if !strings.Contains(string(b), "\nterminal: term_7\n") {
		t.Errorf("session = %s", b)
	}
}

// A repository an agent only passes through does not become a project.
func TestRecordProjectDirNeedsExistingState(t *testing.T) {
	s, repo, _ := startBench(t)
	recordProjectDir(repo)
	entries, err := os.ReadDir(filepath.Join(s.stateDir, "projects"))
	if err != nil || len(entries) != 1 {
		t.Errorf("projects = %v %v", entries, err)
	}
}
