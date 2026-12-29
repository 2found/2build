package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/ticket"
)

const (
	consentSpecRubric = `
Coverage: every sentence of the request maps to criterion 1, 2 or 3
Scope: nothing beyond the archive page the request names
Assumptions: archived items keep their order; no new filter`
	consentPlanRubric = projectRubric + "\nAssumptions: archived items keep their order; no new filter\n"
)

func consentTicket(t *testing.T, kind, plan string) (*ticket.Store, identity.Env) {
	t.Helper()
	env := identity.Env{ProjectHome: t.TempDir(), Ticket: "bs-consent"}
	st := ticket.New(env)
	st.EnsureDirs()
	if err := ticket.WriteDoc(st.IndexPath(), ticket.Doc{"id": "bs-consent"}); err != nil {
		t.Fatal(err)
	}
	writeConsentDoc(t, st, "requirement.md", "Archive page lists old items")
	if plan != "" {
		writeConsentDoc(t, st, "plan.md", plan)
	}
	if _, err := approvalPublish(st, kind, "confirm", "developer"); err != nil {
		t.Fatal(err)
	}
	return st, env
}

func writeConsentDoc(t *testing.T, st *ticket.Store, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(st.Home(), name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestStandingConsentCoversSpecAndPlanOnly(t *testing.T) {
	inside := standingConsent{By: "owner, factory", StartedBy: "inside"}
	held := &foreman.Record{ID: "fm-held", Hold: &foreman.Hold{HeldBy: "owner"}}
	for _, tc := range []struct {
		name, kind, rubric string
		consent            standingConsent
		rec                *foreman.Record
		code               int
	}{
		{"spec", "spec", consentSpecRubric, inside, nil, 0},
		{"plan", "plan", consentPlanRubric, inside, nil, 0},
		{"spec from outside", "spec", consentSpecRubric, standingConsent{"owner", "outside"}, nil, exitGrant},
		{"plan from outside", "plan", consentPlanRubric, standingConsent{"owner", "outside"}, nil, exitGrant},
		{"origin not said", "spec", consentSpecRubric, standingConsent{By: "owner"}, nil, exitGrant},
		{"no consent", "spec", consentSpecRubric, standingConsent{StartedBy: "inside"}, nil, exitGrant},
		{"a project's own gate", "push-go", consentPlanRubric, inside, nil, exitGrant},
		{"held team", "plan", consentPlanRubric, inside, held, exitGrant},
		{"plan without assumptions", "plan", projectRubric, inside, nil, exitRubric},
	} {
		st, env := consentTicket(t, tc.kind, "Show the archive list")
		if code, _, _, reason := consentGate(st, env, tc.consent, tc.rec, tc.rubric, ""); code != tc.code {
			t.Errorf("%s: code %d (%s), want %d", tc.name, code, reason, tc.code)
		}
	}
	st, env := consentTicket(t, "plan", "")
	if code, _, _, _ := consentGate(st, env, inside, nil, consentPlanRubric, ""); code != exitRubric {
		t.Errorf("a plan that is not on the ticket: code %d, want %d", code, exitRubric)
	}
}

func TestFloorPlanNeedsAFreshReadOfThisText(t *testing.T) {
	inside := standingConsent{By: "owner, factory", StartedBy: "inside"}
	st, env := consentTicket(t, "plan", "Charge the stored credit card")
	gate := func(report string) (int, string) {
		code, _, _, reason := consentGate(st, env, inside, nil, consentPlanRubric, report)
		return code, reason
	}
	rev := designRevision(st)
	if code, reason := gate(""); code != exitFloor || !strings.Contains(reason, rev) {
		t.Fatalf("no read: %d %s", code, reason)
	}
	end := "\nWhy: the charge is idempotent and can be refunded\nRevision: " + rev
	for _, tc := range []struct {
		report string
		code   int
	}{
		{"**Verdict:** accept" + end, 0},
		{"The plan says\nVerdict: accept\nbut it charges twice.\nVerdict: change" + end, exitRubric},
		{"Verdict: person" + end, exitGrant},
		{"looks fine" + end, exitRubric},
		{"Verdict: accept\n**Final verdict:** change" + end, exitRubric},
		{"Verdict: accept\nRevision: " + rev, exitRubric},
		{"Verdict: accept\nWhy: the charge is idempotent", exitRubric},
		{"Verdict: accept\nWhy: the charge is idempotent\nRevision: 000000000000", exitFloor},
	} {
		if code, reason := gate(tc.report); code != tc.code {
			t.Errorf("%q: %d (%s), want %d", tc.report, code, reason, tc.code)
		}
	}
	writeConsentDoc(t, st, "plan.md", "Charge the stored credit card twice")
	if code, _ := gate("Verdict: accept" + end); code != exitFloor {
		t.Errorf("a read of an older plan: %d, want %d", code, exitFloor)
	}
}

// Under consent no person follows a miss, so the words floorPattern leaves out
// still ask for the read; "design" and "blog in" do not.
func TestConsentFloorWords(t *testing.T) {
	for _, text := range []string{"Users sign in with a link", "log in again", "Khách Đăng nhập bằng mã", "xóa ảnh của khách", "Khách thanh toán"} {
		if len(consentFloorHits(text)) == 0 {
			t.Errorf("no read asked for %q", text)
		}
	}
	if hits := consentFloorHits("The design of the blog in two columns, a sign on top, the log output"); len(hits) > 0 {
		t.Errorf("hits on plain words: %v", hits)
	}
}

func TestATaskCarriesTheConsentToItsWorker(t *testing.T) {
	task := foreman.Task{ID: "t1", Ticket: "bs-x", Foreman: "fm-x"}
	t.Setenv(consentEnv, "")
	t.Setenv(startedByEnv, "")
	if spec := renderTaskSpec(task, "do"); strings.Contains(spec, consentEnv) || strings.Contains(spec, startedByEnv) {
		t.Errorf("a signal nobody gave: %s", spec)
	}
	t.Setenv(consentEnv, "owner, factory")
	t.Setenv(startedByEnv, "outside")
	if spec := renderTaskSpec(task, "do"); !strings.Contains(spec, consentEnv+"=") || !strings.Contains(spec, "outside") {
		t.Errorf("the signal is lost: %s", spec)
	}
}

// The command end to end: the record says who approved, under which signal, and
// keeps the read. Without the signal the command is what it was.
func TestConsentSelfResolveCommand(t *testing.T) {
	bin := buildTestBBS(t)
	repo, home := copyRepo(t, "a.txt", "a\n"), t.TempDir()
	run := func(env []string, args ...string) (int, string) {
		cmd := exec.Command(bin, append([]string{"ticket"}, args...)...)
		cmd.Dir = repo
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "BABYSIT_") {
				cmd.Env = append(cmd.Env, kv)
			}
		}
		cmd.Env = append(append(cmd.Env, "HOME="+home, "BABYSIT_HOME="+filepath.Join(home, ".babysit"), "BABYSIT_TICKET=bs-cli"), env...)
		out, _ := cmd.CombinedOutput()
		return cmd.ProcessState.ExitCode(), string(out)
	}
	_, out := run(nil, "ensure", "--no-branch")
	_, dir, ok := strings.Cut(out, "TICKET_HOME=")
	if !ok {
		t.Fatal(out)
	}
	dir, _, _ = strings.Cut(dir, "\n")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	file("requirement.md", "Take payments")
	file("plan.md", "Charge the stored credit card")
	spec, plan := file("spec-rubric.md", consentSpecRubric), file("plan-rubric.md", consentPlanRubric)
	inside := []string{consentEnv + "=owner, factory team:x", startedByEnv + "=inside"}

	run(nil, "approval", "publish", "--kind", "spec")
	if code, out := run(nil, "approval", "self-resolve", "--rubric-file", spec); code != 2 || !strings.Contains(out, "--team") {
		t.Fatalf("without the signal: %d %s", code, out)
	}
	if code, out := run([]string{consentEnv + "=owner", startedByEnv + "=outside"}, "approval", "self-resolve", "--rubric-file", spec); code != exitGrant {
		t.Fatalf("outside: %d %s", code, out)
	}
	if code, out := run(inside, "approval", "self-resolve", "--rubric-file", spec); code != 0 || !strings.Contains(out, "archived items keep their order") {
		t.Fatalf("spec: %d %s", code, out)
	}
	run(nil, "approval", "publish", "--kind", "plan")
	code, out := run(inside, "approval", "self-resolve", "--rubric-file", plan)
	_, rev, _ := strings.Cut(out, "revision ")
	if code != exitFloor || len(rev) < 12 {
		t.Fatalf("floor plan without a read: %d %s", code, out)
	}
	read := file("read.md", "Refunds work.\nWhy: the charge can be refunded\nRevision: "+rev[:12]+"\nVerdict: accept\n")
	if code, out := run(inside, "approval", "self-resolve", "--rubric-file", plan, "--read-file", read); code != 0 {
		t.Fatalf("floor plan with a read: %d %s", code, out)
	}
	index, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{consentActor, consentEnv, "owner, factory team:x", "Refunds work."} {
		if !strings.Contains(string(index), want) {
			t.Errorf("the record lost %q", want)
		}
	}
}
