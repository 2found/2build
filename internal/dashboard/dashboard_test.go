package dashboard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/2found/2build/internal/orca"
)

// put writes one file under the fixture state dir.
func put(t *testing.T, state, rel, body string) string {
	t.Helper()
	path := filepath.Join(state, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// aged sets a file's mtime to d ago.
func aged(t *testing.T, path string, d time.Duration) {
	t.Helper()
	at := time.Now().Add(-d)
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

func encode(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The row is flat, leaves empty values out, and carries no clock: the same facts
// give the same bytes.
func TestSnapshotRow(t *testing.T) {
	state := t.TempDir()
	tk := "projects/proj/tickets/"
	put(t, state, tk+"bs-a/index.json", `{"id":"bs-a","status":"in_progress","kind":"phase","children":["bs-b"],"pointers":{"ticket_size":"m","branch":"main"},"updated_at":"2026-01-03T00:00:00Z","control":null,"approval":{"state":"pending","kind":"plan","comments":[{"body":"secret"}]},"line":{"state":"queued","at":"2026-01-02T00:00:00Z"}}`)
	put(t, state, tk+"bs-a/requirement.md", "# From the heading\n")
	put(t, state, tk+"bs-a/checkpoint.json", `{"workflow":"builder","step":"qa","note":"`+strings.Repeat("é", 300)+`"}`)
	put(t, state, tk+"bs-b/index.json", `{"id":"bs-b","status":"done","updated_at":"2026-01-02T00:00:00Z"}`)
	put(t, state, tk+"bs-b/checkpoint.json", `{"step":"qa"}`)
	// No record: a lock folder, a handoff left behind. Corrupt: one warning.
	put(t, state, tk+"bs-empty/handoffs/x.md", "x")
	put(t, state, tk+"bs-bad/index.json", `{`)

	var store Store
	o := Options{StateDir: state, Version: "9"}
	first := store.Compose(o)
	p := first.Projects["proj"]
	if len(p.Tickets) != 2 || p.Factory != nil || p.Flow != nil || p.Upkeep != nil {
		t.Fatalf("project = %s", encode(t, p))
	}
	a, b := p.Tickets[0], p.Tickets[1]
	if a.Title != "From the heading" || a.Kind != "phase" || a.Phase != "bs-a" || a.Size != "m" || a.Blank ||
		a.Run == nil || len([]rune(a.Run.Note)) != 200 || a.Line.State != "queued" || a.Control != nil {
		t.Errorf("a = %s", encode(t, a))
	}
	if strings.Contains(encode(t, a), "secret") {
		t.Error("approval comments are in the poll")
	}
	if !b.Blank || b.Run != nil || b.Kind != "" || b.Parent != "bs-a" || b.Title != "bs-b" {
		t.Errorf("b = %s", encode(t, b))
	}
	if len(first.Warnings) != 1 || first.Warnings[0].Ticket != "bs-bad" {
		t.Errorf("warnings = %+v", first.Warnings)
	}
	if line := encode(t, first.Line); strings.Contains(line, `"at"`) {
		t.Errorf("the line carries a clock: %s", line)
	}
	if one, two := encode(t, first), encode(t, store.Compose(o)); one != two {
		t.Errorf("the same facts gave other bytes:\n%s\n%s", one, two)
	}
}

// A file is read again only when its mtime or size changed, and forgotten when
// it goes.
func TestStoreRereadsWhatChanged(t *testing.T) {
	state := t.TempDir()
	path := put(t, state, "projects/proj/tickets/bs-a/index.json", `{"title":"one"}`)
	var store Store
	title := func() string {
		p := store.Compose(Options{StateDir: state}).Projects["proj"]
		if len(p.Tickets) == 0 {
			return ""
		}
		return p.Tickets[0].Title
	}
	stamp := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if got := title(); got != "one" {
		t.Fatal(got)
	}
	put(t, state, "projects/proj/tickets/bs-a/index.json", `{"title":"two"}`)
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if got := title(); got != "one" {
		t.Errorf("same mtime and size was reread: %s", got)
	}
	aged(t, path, time.Minute)
	if got := title(); got != "two" {
		t.Errorf("a changed file was not reread: %s", got)
	}
	if err := os.RemoveAll(filepath.Dir(path)); err != nil {
		t.Fatal(err)
	}
	if got := title(); got != "" || len(store.files.files) != 0 {
		t.Errorf("a vanished ticket is kept: %q, %d files", got, len(store.files.files))
	}
}

func TestProjectDir(t *testing.T) {
	state, repo, other := t.TempDir(), t.TempDir(), t.TempDir()
	ticketOn(t, state, other, "bs-a", "in_progress", "implement")
	var store Store
	o := Options{StateDir: state}
	if got := store.ProjectDir(o, "proj"); got != other {
		t.Errorf("from the manifest: %q", got)
	}
	put(t, state, "projects/proj/dir", repo+"\n")
	if got := store.ProjectDir(o, "proj"); got != repo {
		t.Errorf("recorded: %q", got)
	}
	if err := os.Remove(repo); err != nil {
		t.Fatal(err)
	}
	if got := store.Compose(o).Projects["proj"].Dir; got != other {
		t.Errorf("a recorded folder that is gone: %q", got)
	}
}

func TestOrcaWorkers(t *testing.T) {
	state, repo := t.TempDir(), t.TempDir()
	ticketOn(t, state, repo, "bs-a", "in_progress", "implement")
	term := func(id, ticketID, handle string, ago time.Duration) {
		aged(t, put(t, state, "sessions/"+id+".yaml", "ticket: "+ticketID+"\ncwd: "+repo+"\nterminal: "+handle+"\n"), ago)
	}
	term("cc-ask", "bs-a", "term_ask", time.Minute)
	term("cc-before", "bs-a", "term_ask", 2*time.Minute)
	term("cc-idle", "", "term_idle", time.Minute)
	term("cc-old-idle", "", "term_gone", time.Hour)
	term("cc-old-busy", "", "term_busy", time.Hour)
	term("cc-lead", "", "term_lead", time.Minute)
	put(t, state, "foremen/fm.yaml", "id: fm\nsession: lead\n")
	s := Compose(Options{StateDir: state, Orca: func() (string, []orca.Agent) {
		return "ready", []orca.Agent{
			{Handle: "term_ask", Title: "asks", State: "blocked", Name: "claude", Dir: repo},
			{Handle: "term_idle", Title: "idle", State: "done", Dir: repo},
			{Handle: "term_gone", Title: "gone", State: "done", Dir: repo},
			{Handle: "term_busy", Title: "busy", State: "working", Dir: repo},
			{Handle: "term_lead", Title: "lead", State: "working", Dir: repo},
			{Handle: "term_new", Title: "new", State: "waiting", Name: "codex", Dir: repo},
		}
	}})
	got := map[string]Worker{}
	for _, w := range s.Workers {
		got[w.ID] = w
	}
	if s.Orca != "ready" || len(got) != 4 {
		t.Fatalf("orca %q, workers = %s", s.Orca, encode(t, s.Workers))
	}
	if w := got["cc-ask"]; w.Title != "asks" || !w.Asks || w.Terminal != "term_ask" || w.Via != "direct" || w.Ticket != "bs-a" {
		t.Errorf("asking = %+v", w)
	}
	if w := got["cc-idle"]; w.Activity == nil || w.Activity.Kind != "idle" || w.Asks {
		t.Errorf("idle = %+v", w)
	}
	if w := got["cc-old-busy"]; w.Title != "busy" {
		t.Errorf("busy = %+v", w)
	}
	if w := got["term_new"]; w.Via != "orca" || w.Harness != "codex" || w.Project != "proj" || !w.Asks || w.Activity != nil {
		t.Errorf("unknown to bbs = %+v", w)
	}
	if f := s.Projects["proj"].Tickets[0].Floor; f.State != "running" {
		t.Errorf("floor = %+v", f)
	}
}

func TestLog(t *testing.T) {
	state := t.TempDir()
	put(t, state, "projects/2found-app/tickets/bs-a/history.jsonl", `{"ts":"2026-01-01T00:00:00Z","event":"one"}`+"\n"+`{"ts":"2026-01-03T00:00:00Z","event":"three"}`+"\nnot json\n")
	put(t, state, "projects/other/tickets/bs-z/history.jsonl", `{"ts":"2026-01-02T00:00:00Z","event":"elsewhere"}`+"\n")
	put(t, state, "analytics/decisions.jsonl", `{"ts":"2026-01-01T00:00:00Z","ticket":"bs-a","decision":"mine"}`+"\n"+`{"ts":"2026-01-01T00:00:00Z","ticket":"bs-z","slug":"2found-app","decision":"theirs"}`+"\n")
	put(t, state, "analytics/skill-usage.jsonl", strings.Join([]string{
		`{"ts":"2026-01-01T00:00:00Z","skill":"qa","event":"start","repo":"app"}`,
		`{"ts":"2026-01-01T00:01:00Z","skill":"qa","event":"end","repo":"app","outcome":"success","duration_s":60}`,
		`{"ts":"2026-01-02T00:00:00Z","skill":"qa","outcome":"error","repo":"bs-a_worktree"}`,
		`{"ts":"2026-01-02T00:00:00Z","skill":"qa","outcome":"error","repo":"unrelated"}`,
	}, "\n")+"\n")
	put(t, state, "journal.log", "first\nsecond\n")
	var store Store
	one := store.Log(state, "2found-app", 1)
	if one.Totals != (Totals{Timeline: 2, Decisions: 1, Skills: 3}) || len(one.Timeline) != 1 ||
		!strings.Contains(string(one.Timeline[0]), `"three"`) || !strings.Contains(string(one.Timeline[0]), `"project":"2found-app"`) ||
		!strings.Contains(string(one.Decisions[0]), "mine") || one.Journal[0] != "second" {
		t.Errorf("one project = %s", encode(t, one))
	}
	if got, want := encode(t, one.Rollup), `{"per_skill":[{"skill":"qa","runs":2,"total_s":60,"success":1,"error":1}],"per_day":[{"day":"2026-01-01","runs":1},{"day":"2026-01-02","runs":1}],"outcome":[{"outcome":"error","count":1},{"outcome":"success","count":1}]}`; got != want {
		t.Errorf("rollup = %s", got)
	}
	if all := store.Log(state, "", 100); all.Totals != (Totals{Timeline: 3, Decisions: 2, Skills: 4}) {
		t.Errorf("all = %+v", all.Totals)
	}
}

// The next item of a product's own list travels with its project, as a request.
func TestSnapshotNamesTheNextItem(t *testing.T) {
	state, repo := t.TempDir(), t.TempDir()
	put(t, state, "projects/proj/tickets/bs-a/index.json", `{"id":"bs-a","status":"done"}`)
	put(t, repo, "docs/BACKLOG.md", "- [x] **Sign in**\n- [ ] **Book a visit** (R2)\n")
	put(t, repo, "docs/REQUIREMENT.md", "Prototype approved: 2026-12-29\nMarket round: skipped, 2026-12-29\n")
	var store Store
	p := store.Compose(Options{StateDir: state, CurrentSlug: "proj", CurrentDir: repo}).Projects["proj"]
	if p.Next != "Book a visit (an item of docs/BACKLOG.md)" {
		t.Errorf("next = %q in %s", p.Next, encode(t, p))
	}
}
