package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/ticket"
)

// trunkTicket is an in_review ticket worked on main of a fresh repo, with the
// process in that checkout.
func trunkTicket(t *testing.T) (repo string, env identity.Env, th string) {
	t.Helper()
	repo = copyRepo(t, "f", "a\n")
	env = identity.Env{ProjectHome: t.TempDir(), Ticket: "bs-trunk001"}
	th = ticket.New(env).Home()
	put(t, filepath.Join(th, "index.json"), `{"id":"bs-trunk001","status":"in_review","updated_at":"2026-01-02T00:00:00Z"}`)
	if err := ticket.WriteManifest(filepath.Join(th, "manifest.yaml"), env.Ticket, "", []ticket.Repo{{Name: "r", Branch: "main", Base: "main"}}); err != nil {
		t.Fatal(err)
	}
	t.Chdir(repo)
	sweepCache = map[string]sweepEntry{}
	return repo, env, th
}

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, path, body)
}

func record(t *testing.T, th string) {
	t.Helper()
	if err := writeLanding(th); err != nil {
		t.Fatal(err)
	}
}

func wantLanded(t *testing.T, th string, want bool) {
	t.Helper()
	sweepCache = map[string]sweepEntry{}
	if got := landed(th); got != want {
		t.Fatalf("landed = %v, want %v", got, want)
	}
}

func commitAll(t *testing.T, repo string) {
	t.Helper()
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-qm", "work")
}

func TestTrunkTicketClosesOnceItsFilesAreCommitted(t *testing.T) {
	repo, env, th := trunkTicket(t)
	put(t, filepath.Join(repo, "f"), "changed\n")
	put(t, filepath.Join(repo, "dir/new file"), "n\n")
	record(t, th)
	wantLanded(t, th, false)

	gitIn(t, repo, "add", "f")
	wantLanded(t, th, false) // staged is not committed
	gitIn(t, repo, "commit", "-qm", "half")
	wantLanded(t, th, false) // the new file is still untracked

	put(t, filepath.Join(repo, "dir/new file"), "edited after the gate\n")
	commitAll(t, repo)
	wantLanded(t, th, true)

	sweepCache = map[string]sweepEntry{}
	if err := reconcileOne(io.Discard, env, env.Ticket, false, true); err != nil {
		t.Fatal(err)
	}
	doc := ticket.ReadDoc(filepath.Join(th, "index.json"))
	if doc.Get("status") != "done" || doc.Get("done_at") == "" {
		t.Fatalf("status = %q done_at = %q", doc.Get("status"), doc.Get("done_at"))
	}
}

func TestStrayFromBeforeTheTicketDoesNotHoldIt(t *testing.T) {
	repo, _, th := trunkTicket(t)
	put(t, filepath.Join(repo, "notes"), "n\n")
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(repo, "notes"), old, old); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(th, "index.json"), `{"status":"in_review","created_at":"`+time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)+`"}`)
	put(t, filepath.Join(repo, "f"), "changed\n")
	record(t, th)
	gitIn(t, repo, "add", "f")
	gitIn(t, repo, "commit", "-qm", "work")
	wantLanded(t, th, true)
}

func TestTrunkDeletionLands(t *testing.T) {
	repo, _, th := trunkTicket(t)
	if err := os.Remove(filepath.Join(repo, "f")); err != nil {
		t.Fatal(err)
	}
	record(t, th)
	wantLanded(t, th, false)
	commitAll(t, repo)
	wantLanded(t, th, true)
}

func TestTrunkTicketStaysOpen(t *testing.T) {
	repo, _, th := trunkTicket(t)
	record(t, th) // nothing changed, no start
	wantLanded(t, th, false)

	// Discarded work, and a commit that touches none of it.
	put(t, filepath.Join(repo, "f"), "changed\n")
	record(t, th)
	gitIn(t, repo, "checkout", "-q", "--", "f")
	put(t, filepath.Join(repo, "other"), "o\n")
	commitAll(t, repo)
	wantLanded(t, th, false)

	// Committed, but the ticket is not in review.
	put(t, filepath.Join(repo, "f"), "again\n")
	record(t, th)
	commitAll(t, repo)
	put(t, filepath.Join(th, "index.json"), `{"status":"in_progress"}`)
	wantLanded(t, th, false)
}

func TestTrunkWorkCommittedBeforeTheGateLands(t *testing.T) {
	repo, _, th := trunkTicket(t)
	start := gitOut("rev-parse", "HEAD")
	put(t, filepath.Join(th, "checkpoint.json"), `{"start_sha":"`+start+`"}`)
	put(t, filepath.Join(repo, "f"), "changed\n")
	commitAll(t, repo)
	record(t, th)
	wantLanded(t, th, true)
}

func TestCloseReviewedBefore(t *testing.T) {
	_, env, th := trunkTicket(t)
	index := filepath.Join(th, "index.json")
	var out strings.Builder
	run := func(day string, dry bool) string {
		t.Helper()
		out.Reset()
		if err := closeReviewedBefore(&out, env, day, dry); err != nil {
			t.Fatal(err)
		}
		return ticket.ReadDoc(index).Get("status")
	}
	if got := run("2026-01-02", false); got != "in_review" || out.Len() != 0 {
		t.Fatalf("updated on the day must stay: %s %q", got, out.String())
	}
	if got := run("2026-01-03", true); got != "in_review" || !strings.Contains(out.String(), "bs-trunk001") {
		t.Fatalf("dry run: %s %q", got, out.String())
	}
	if got := run("2026-01-03", false); got != "done" || ticket.ReadDoc(index).Get("done_at") == "" {
		t.Fatalf("not closed: %s", got)
	}
	history, err := os.ReadFile(filepath.Join(th, "history.jsonl"))
	if err != nil || !strings.Contains(string(history), "closed in bulk: no landing record") {
		t.Fatalf("history = %s %v", history, err)
	}
}

func TestBlankTicketIsReused(t *testing.T) {
	_, env, th := trunkTicket(t)
	if got := blankTicket(env, "main"); got != "" {
		t.Fatalf("a ticket in review is not blank: %s", got)
	}
	put(t, filepath.Join(th, "index.json"), `{"id":"bs-trunk001"}`)
	put(t, filepath.Join(th, "checkpoint.json"), `{}`)
	if err := ticket.WriteManifest(filepath.Join(th, "manifest.yaml"), env.Ticket, "", []ticket.Repo{{Name: "r", Branch: "main", Base: "main"}}); err != nil {
		t.Fatal(err)
	}
	if got := blankTicket(env, "main"); got != env.Ticket {
		t.Fatalf("blankTicket = %q", got)
	}
	if got := blankTicket(env, "other"); got != "" {
		t.Fatalf("another checkout's ticket: %s", got)
	}
	put(t, filepath.Join(th, "plan.md"), "p\n")
	if got := blankTicket(env, "main"); got != "" {
		t.Fatalf("a planned ticket is not blank: %s", got)
	}
}
