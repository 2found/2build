package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/ticket"
)

// The floor is only as good as the text it reads. A design.md can be bland
// while the prototype it describes is a checkout screen, and design-ui may
// have relocated the spec via pointers.design — both were blind spots that let
// a Stripe prototype auto-approve under an unbounded grant.
func TestDesignTextReadsThePrototypeAndTheDesignPointer(t *testing.T) {
	home := t.TempDir()
	tickets := filepath.Join(home, "tickets", "bs-test")
	if err := os.MkdirAll(tickets, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(tickets, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("design.md", "Adds an upgrade panel. Tokens from DESIGN.md.")
	write("prototype.html", `<button data-stripe-checkout>Pay</button>`)
	write("index.json", `{"pointers":{"design":"spec/real-design.md"}}`)
	if err := os.MkdirAll(filepath.Join(tickets, "spec"), 0o755); err != nil {
		t.Fatal(err)
	}
	write("spec/real-design.md", "the invoice total is recomputed on renewal")

	st := ticket.New(identity.Env{ProjectHome: home, Ticket: "bs-test"})
	got := designText(st, "Coverage: AC1 maps to plan step 2")

	for _, want := range []string{"stripe-checkout", "invoice total"} {
		if !strings.Contains(got, want) {
			t.Errorf("design corpus missed %q — floor cannot see it", want)
		}
	}
	if hits := floorHits(got); len(hits) == 0 {
		t.Error("floor cleared a prototype with a Stripe checkout and an invoice")
	}
}

func TestFloorCatchesNonDelegablePaths(t *testing.T) {
	hits := []string{
		"adds a Stripe checkout step to the pricing page",
		"the invoice total is recomputed",
		"gate the route behind the login session",
		"adds a permission check for the admin role",
		"the migration drops the legacy column",
		"users can delete their workspace",
		"stores the API key in the vault",
	}
	for _, s := range hits {
		if got := floorHits(s); len(got) == 0 {
			t.Errorf("floor missed a non-delegable path: %q", s)
		}
	}

	misses := []string{
		"adds a sort control to the ticket table",
		"the empty state gets an illustration",
		"renames the column header and widens it",
		"the author byline moves under the title",
	}
	for _, s := range misses {
		if got := floorHits(s); len(got) > 0 {
			t.Errorf("floor tripped on ordinary UI work: %q hit %v", s, got)
		}
	}
}

// The floor is biased to escalate: a sentence that merely mentions a
// non-delegable noun still escalates, and that is the intended tradeoff.
func TestFloorIsBiasedToEscalate(t *testing.T) {
	if got := floorHits("no payment code is touched by this change"); len(got) == 0 {
		t.Error("floor should trip on a denial that names a money path")
	}
}

// Three words are auth vocabulary in the abstract and presentation vocabulary
// in practice — design tokens, ARIA roles, Claude Code sessions. Matching them
// bare fired the floor on every user-facing ticket, i.e. on exactly the work
// the grant exists to automate. These are the real strings from the
// bs-bfq34gq0 design artifacts.
func TestFloorDoesNotTripOnPresentationVocabulary(t *testing.T) {
	misses := []string{
		"tokens come from web/src/styles; the badge is token-skinned",
		"reuses the existing status and text tokens from DESIGN.md",
		`<div role="tab" aria-selected="true">Plan</div>`,
		`the dialog is role="dialog" with role="img" on the thumbnail`,
		"one worker per Claude Code session, listed under ~/.babysit/sessions/",
		"the sessions column shows which foreman owns the workspace",
		"the plan starts from a greenfield checkout at HEAD 33c66d8",
		"workers may run `git checkout -b feat/x` inside their own worktree",
	}
	for _, s := range misses {
		if got := floorHits(s); len(got) > 0 {
			t.Errorf("floor tripped on presentation vocabulary: %q hit %v", s, got)
		}
	}
}

// Precision, not a weaker floor: the genuine auth paths behind those same
// words still escalate, spelled the way an auth path is actually written.
func TestFloorStillCatchesTheGenuineAuthPaths(t *testing.T) {
	hits := []string{
		"the endpoint authenticates on a bearer token",
		"stores the access token in localStorage",
		"rotates the refresh token on every request",
		"the session cookie is now SameSite=None",
		"lets an operator change a user role from the members table",
		"gates the export behind an admin role check",
		"adds role-based access to the settings page",
		"the pricing page gains an annual toggle",
		"an operator can update price on the plan row",
		"the checkout page adds a saved-card form",
		"a new checkout flow charges the saved card on submit",
	}
	for _, s := range hits {
		if got := floorHits(s); len(got) == 0 {
			t.Errorf("floor missed a genuine non-delegable path: %q", s)
		}
	}
}

func TestParseRubricAcceptsMarkdown(t *testing.T) {
	rubric := `
- **Coverage** — AC1 maps to plan step 2, AC2 to the empty-state section
- **Host-page consistency**: borrows the toolbar from tickets/board
* Reuse — uses <DataTable> and <Badge> from the shared kit
Prototype inspected: read prototype.html, tokens match DESIGN.md scale
  Scope — nothing beyond the ticket wording
`
	filled, missing := parseRubric(rubric)
	if len(missing) != 0 {
		t.Fatalf("unfilled lines in a complete rubric: %v", missing)
	}
	if !strings.Contains(filled["coverage"], "AC1") {
		t.Errorf("coverage evidence lost: %q", filled["coverage"])
	}
	if !strings.Contains(filled["host-page consistency"], "toolbar") {
		t.Errorf("host-page evidence lost: %q", filled["host-page consistency"])
	}
}

func TestParseRubricRejectsPlaceholders(t *testing.T) {
	rubric := `
Coverage: AC1 maps to plan step 2 and AC2 to the list section
Host-page consistency: n/a
Reuse: -
Prototype inspected: ok
Scope: nothing beyond the ticket wording
`
	_, missing := parseRubric(rubric)
	for _, want := range []string{"host-page consistency", "reuse", "prototype inspected"} {
		found := false
		for _, m := range missing {
			if m == want {
				found = true
			}
		}
		if !found {
			t.Errorf("placeholder passed as evidence for %q (missing=%v)", want, missing)
		}
	}
}

func TestParseRubricReportsEveryMissingLine(t *testing.T) {
	_, missing := parseRubric("Coverage: AC1 maps to plan step 2 of the plan")
	if len(missing) != 4 {
		t.Fatalf("want 4 unfilled lines, got %v", missing)
	}
}

// Gate order is the invariant AC3 rests on: floor before Allows. floorHits is
// unit-tested alone, and Allows is unit-tested alone — neither would catch a
// refactor that ran Allows first and let default autonomy approve a Stripe
// change. This pins the ordered gate under the most permissive posture.
func TestSelfResolveGateFloorBeatsDefaultAutonomy(t *testing.T) {
	home := t.TempDir()
	tickets := filepath.Join(home, "tickets", "bs-stripe")
	if err := os.MkdirAll(tickets, 0o755); err != nil {
		t.Fatal(err)
	}
	// Floor keyword lives in design text the gate reads, not only the rubric.
	if err := os.WriteFile(filepath.Join(tickets, "design.md"),
		[]byte("Adds a Stripe checkout step to the pricing page.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Complete rubric with real evidence — if the gate fails, it must be the
	// floor, not an unfilled line.
	rubric := `
Coverage: AC1 maps to plan step 2, the checkout CTA on the pricing page
Host-page consistency: borrows the existing pricing page toolbar layout
Reuse: uses the shared <Button> and <Panel> from the design kit
Prototype inspected: read prototype.html; tokens match DESIGN.md spacing scale
Scope: nothing beyond the pricing-page CTA request wording
`
	// Most permissive posture: nil Grant, no Hold — default autonomy.
	rec := foreman.Record{ID: "fm-auto"}
	if ok, reason := rec.Allows("bs-stripe", time.Now()); !ok {
		t.Fatalf("precondition: default autonomy must Allow, got deny (%s)", reason)
	}

	st := ticket.New(identity.Env{ProjectHome: home, Ticket: "bs-stripe"})
	env := identity.Env{ProjectHome: home, Ticket: "bs-stripe"}
	code, filled, reason := selfResolveGate(st, env, rec, rubric)
	if code != exitFloor {
		t.Fatalf("selfResolveGate code = %d (%s, filled=%v), want exitFloor=%d — floor must beat default autonomy",
			code, reason, filled, exitFloor)
	}
	if code == 0 {
		t.Fatal("selfResolveGate returned 0 — a Stripe design would have been auto-approved")
	}
}

// A gate the project's factory files add is asked under its own id, and only a
// person answers it; the same kind of approval stays self-resolvable elsewhere.
func TestSelfResolveNeverAnswersAProjectGate(t *testing.T) {
	repo := copyRepo(t, "a.txt", "a\n")
	t.Chdir(repo)
	home := t.TempDir()
	env := identity.Env{ProjectHome: home, Ticket: "bs-gate"}
	st := ticket.New(env)
	st.EnsureDirs()
	ask := func(kind string) int {
		doc := ticket.Doc{"id": "bs-gate", "approval": map[string]interface{}{"state": "pending", "kind": kind}}
		if err := ticket.WriteDoc(st.IndexPath(), doc); err != nil {
			t.Fatal(err)
		}
		code, _, reason := selfResolveGate(st, env, foreman.Record{ID: "fm-auto", Auto: true}, `
Coverage: AC1 maps to plan step 2, the empty list on the archive page
Host-page consistency: borrows the existing archive page toolbar layout
Reuse: uses the shared <Button> and <Panel> from the design kit
Prototype inspected: read prototype.html; spacing matches DESIGN.md
Scope: nothing beyond the archive page request wording
`)
		t.Logf("%s: %d %s", kind, code, reason)
		return code
	}
	if code := ask("push-go"); code != 0 {
		t.Fatalf("without factory files: code %d", code)
	}
	dir := filepath.Join(repo, ".babysit", "factory", "workflows")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "default.yaml"), []byte("blueprint: {"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := ask("push-go"); code != exitGrant {
		t.Errorf("files that cannot be read: code %d, want %d", code, exitGrant)
	}
	if code := ask("plan"); code != 0 {
		t.Errorf("a plan review with unreadable files: code %d, want 0", code)
	}
	if err := os.WriteFile(filepath.Join(dir, "default.yaml"), []byte(`blueprint:
  start: { to: build }
  stages:
    build: { worker: build, to: end }
  gates:
    push-go: { after: build, prompt: "Push it?" }
    design-go: { after: build }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := ask("push-go"); code != exitGrant {
		t.Errorf("a declared gate: code %d, want %d", code, exitGrant)
	}
	if code := ask("design-go"); code != 0 {
		t.Errorf("a built-in gate: code %d, want 0", code)
	}
	// Declared only on the ticket's branch, or only in the primary checkout.
	worktree := filepath.Join(t.TempDir(), "wt")
	runGit(t, repo, "worktree", "add", "-q", "--detach", worktree)
	t.Chdir(worktree)
	if code := ask("push-go"); code != exitGrant {
		t.Errorf("a gate of the primary checkout, from a worktree: code %d, want %d", code, exitGrant)
	}
	if err := os.CopyFS(filepath.Join(worktree, ".babysit"), os.DirFS(filepath.Join(repo, ".babysit"))); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(repo, ".babysit")); err != nil {
		t.Fatal(err)
	}
	if code := ask("push-go"); code != exitGrant {
		t.Errorf("a gate of the worktree alone: code %d, want %d", code, exitGrant)
	}
}
