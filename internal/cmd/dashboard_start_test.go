package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/2found/2build/internal/ticket"
)

// startBench is a project in a real checkout, a fake Orca that logs its calls
// and answers `agent list` from $AGENTS and `terminal list` from $TERMINALS, and a fake agent CLI.
func startBench(t *testing.T) (s *dashServer, repo, calls string) {
	t.Helper()
	s, _ = sandboxServer(t)
	lineOpened = map[string]time.Time{}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("BABYSIT_HOME", s.stateDir)
	t.Setenv("AGENTS", "[]")
	t.Setenv("TERMINALS", "[]")
	bin := t.TempDir()
	calls = filepath.Join(bin, "calls.log")
	orcaStub := `#!/bin/sh
printf '%s\n' "$*" >> ` + calls + `
case "$1 $2" in
 "status --json") echo '{"ok":true,"result":{"runtime":{"reachable":true,"state":"ready"}}}' ;;
 "agent list") printf '{"ok":true,"result":{"agents":%s}}\n' "$AGENTS" ;;
 "terminal list") printf '{"ok":true,"result":{"terminals":%s}}\n' "$TERMINALS" ;;
 "repo list") echo '{"ok":true,"result":{"repos":[]}}' ;;
 "terminal create") echo '{"ok":true,"result":{"terminal":{"handle":"term_new"}}}' ;;
 *) echo '{"ok":true,"result":{}}' ;;
esac
`
	for name, body := range map[string]string{"orca": orcaStub, "claude": "#!/bin/sh\n"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("ORCA_CLI_COMMAND", filepath.Join(bin, "orca"))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	repo, err := filepath.EvalSymlinks(copyRepo(t, "a.txt", "one\n"))
	if err != nil {
		t.Fatal(err)
	}
	return s, repo, calls
}

func answer(t *testing.T, s *dashServer, path, body string, code int) map[string]any {
	t.Helper()
	w := post(t, s, path, body)
	if w.Code != code {
		t.Fatalf("POST %s: %d, want %d: %s", path, w.Code, code, w.Body)
	}
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func addRepo(t *testing.T, s *dashServer, repo string) string {
	t.Helper()
	return answer(t, s, "/api/projects", `{"dir":"`+repo+`"}`, http.StatusOK)["project"].(string)
}

func orcaCalls(t *testing.T, calls string) string {
	t.Helper()
	b, _ := os.ReadFile(calls)
	return string(b)
}

func lineOf(t *testing.T, s *dashServer, project, id string) (lineEntry, ticket.Doc) {
	t.Helper()
	st, err := s.ticketStore(project, id)
	if err != nil {
		t.Fatal(err)
	}
	doc := ticket.ReadDoc(st.IndexPath())
	return readLine(doc), doc
}

func TestRequestStartsAnAgentInOrca(t *testing.T) {
	s, repo, calls := startBench(t)
	project := addRepo(t, s, repo)
	if got := s.projectDir(project); got != repo {
		t.Fatalf("project folder = %q, want %q", got, repo)
	}
	got := answer(t, s, "/api/requests", `{"project":"`+project+`","text":"Add a don't-panic button\nmore"}`, http.StatusOK)
	if got["line"] != lineStarted || got["terminal"] != "term_new" {
		t.Fatalf("answer = %v", got)
	}
	id := got["ticket"].(string)
	e, doc := lineOf(t, s, project, id)
	if e.State != lineStarted || e.Terminal != "term_new" || e.Session == "" || e.Auto {
		t.Errorf("line = %+v", e)
	}
	if doc.Get("title") != "Add a don't-panic button" {
		t.Errorf("title = %q", doc.Get("title"))
	}
	log := orcaCalls(t, calls)
	for _, want := range []string{"terminal create --title Add a don't-panic button", "path:" + repo,
		"AGENT_ROLE=dashboard BABYSIT_TICKET=" + id + " claude", "/bbs:autopilot " + id} {
		if !strings.Contains(log, want) {
			t.Errorf("orca was not asked for %q:\n%s", want, log)
		}
	}
	if strings.Contains(log, "--auto") {
		t.Error("a plain request must ask before building")
	}
}

func TestRequestWaitsForATakenCheckout(t *testing.T) {
	s, repo, calls := startBench(t)
	project := addRepo(t, s, repo)
	mustWrite(t, filepath.Join(repo, "a.txt"), "two\n")
	got := answer(t, s, "/api/requests", `{"project":"`+project+`","text":"Second","auto":true}`, http.StatusOK)
	if got["line"] != lineQueued || !strings.Contains(got["why"].(string), "1 changed file") {
		t.Fatalf("answer = %v", got)
	}
	if strings.Contains(orcaCalls(t, calls), "terminal create") {
		t.Fatal("a queued ticket opened a terminal")
	}
	id := got["ticket"].(string)
	if e, _ := lineOf(t, s, project, id); e.State != lineQueued || !e.Auto {
		t.Errorf("line = %+v", e)
	}
	answer(t, s, "/api/tickets/"+project+"/"+id+"/start", `{"now":true}`, http.StatusOK)
	if !strings.Contains(orcaCalls(t, calls), "/bbs:autopilot --auto "+id) {
		t.Error("start anyway did not start")
	}
	t.Setenv("TERMINALS", `[{"handle":"term_new"}]`)
	answer(t, s, "/api/tickets/"+project+"/"+id+"/start", `{"now":true}`, http.StatusConflict)
}

func TestCheckoutTakenByAnAgent(t *testing.T) {
	s, repo, _ := startBench(t)
	project := addRepo(t, s, repo)
	t.Setenv("AGENTS", `[{"terminalHandle":"t1","state":"waiting","title":"Fix login","worktreeId":"r::`+repo+`"}]`)
	got := answer(t, s, "/api/requests", `{"project":"`+project+`","text":"Next"}`, http.StatusOK)
	if got["line"] != lineQueued || !strings.Contains(got["why"].(string), "Fix login") {
		t.Fatalf("answer = %v", got)
	}
}

func TestShelvedRequestOpensNothing(t *testing.T) {
	s, repo, calls := startBench(t)
	project := addRepo(t, s, repo)
	got := answer(t, s, "/api/requests", `{"project":"`+project+`","text":"Later","shelf":true}`, http.StatusOK)
	if e, _ := lineOf(t, s, project, got["ticket"].(string)); e.State != "" {
		t.Errorf("line = %+v", e)
	}
	if strings.Contains(orcaCalls(t, calls), "terminal create") {
		t.Error("a shelved request opened a terminal")
	}
	answer(t, s, "/api/requests", `{"project":"`+project+`","text":"  "}`, http.StatusBadRequest)
}

func TestTakeFinishedWork(t *testing.T) {
	s, repo, calls := startBench(t)
	project := addRepo(t, s, repo)
	id := answer(t, s, "/api/requests", `{"project":"`+project+`","text":"Ship me"}`, http.StatusOK)["ticket"].(string)
	take := "/api/tickets/" + project + "/" + id + "/take"
	answer(t, s, take, `{"release":true}`, http.StatusUnprocessableEntity) // still being built

	st, _ := s.ticketStore(project, id)
	if err := statusSet(st, "in_review", "test"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TERMINALS", `[{"handle":"term_new"}]`)
	answer(t, s, take, `{}`, http.StatusOK)
	log := orcaCalls(t, calls)
	if !strings.Contains(log, "terminal send --terminal term_new") || !strings.Contains(log, "Do not release") {
		t.Errorf("the open session was not asked:\n%s", log)
	}
	if strings.Count(log, "terminal create") != 1 {
		t.Error("a second session was opened although the first is still there")
	}
	answer(t, s, take, `{"release":true}`, http.StatusUnprocessableEntity) // already on its way

	t.Setenv("TERMINALS", "[]")
	answer(t, s, take, `{"release":true}`, http.StatusOK)
	if log = orcaCalls(t, calls); strings.Count(log, "terminal create") != 2 || !strings.Contains(log, "/bbs:release") {
		t.Errorf("a closed session was not replaced:\n%s", log)
	}
}

func TestAddProject(t *testing.T) {
	s, repo, _ := startBench(t)
	plain := filepath.Join(t.TempDir(), "idea")
	if got := post(t, s, "/api/projects", `{"dir":"`+plain+`"}`); got.Code != http.StatusUnprocessableEntity || !strings.Contains(got.Body.String(), "not_git") {
		t.Fatalf("a folder without git: %d %s", got.Code, got.Body)
	}
	t.Setenv("GIT_AUTHOR_NAME", "T")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "T")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@example.com")
	got := answer(t, s, "/api/projects", `{"dir":"`+plain+`","create":true}`, http.StatusOK)
	if got["project"] == "" || got["ready"] != true {
		t.Errorf("answer = %v", got)
	}
	// Files that were there before are for an agent to learn, and to save.
	mustWrite(t, filepath.Join(plain, "app.js"), "x\n")
	if projectReady(plain) {
		t.Error("a folder with files has nothing to learn")
	}
	// Another folder of the same name would take over this one's tickets.
	other := filepath.Join(t.TempDir(), "idea")
	if got := post(t, s, "/api/projects", `{"dir":"`+other+`","create":true}`); got.Code != http.StatusUnprocessableEntity || !strings.Contains(got.Body.String(), "already a project") {
		t.Errorf("a second idea: %d %s", got.Code, got.Body)
	}
	// A copy of a checkout is the same project.
	first := copyRepo(t, "a.txt", "a\n")
	copied := filepath.Join(t.TempDir(), "copy")
	for _, args := range [][]string{{"-C", first, "remote", "add", "origin", "https://example.com/acme/shop.git"}, {"clone", "-q", first, copied}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if one, two := addRepo(t, s, first), addRepo(t, s, copied); one != two || one != "acme-shop" {
		t.Errorf("a checkout is %q and its copy %q", one, two)
	}
	answer(t, s, "/api/projects", `{"dir":"relative"}`, http.StatusBadRequest)
	home, _ := os.UserHomeDir()
	answer(t, s, "/api/projects", `{"dir":"`+home+`","create":true}`, http.StatusUnprocessableEntity)
	if _, err := os.Stat(filepath.Join(home, ".git")); err == nil {
		t.Error("the home folder became a repository")
	}

	project := addRepo(t, s, repo)
	var setup struct {
		Orca     string
		Agent    map[string]string
		Projects []setupProject
	}
	w := send(t, s, "GET", "/api/setup")
	if err := json.Unmarshal(w.Body.Bytes(), &setup); err != nil {
		t.Fatal(err)
	}
	if setup.Orca != "ready" || setup.Agent["state"] != "plugin" {
		t.Errorf("setup = %+v", setup)
	}
	found := false
	for _, p := range setup.Projects {
		found = found || p.Slug == project && p.Dir == repo
	}
	if !found {
		t.Errorf("%s is not listed: %+v", project, setup.Projects)
	}
}

func TestStartRoutesRefuseAnotherOrigin(t *testing.T) {
	s, _, calls := startBench(t)
	for _, path := range []string{"/api/orca/open", "/api/folder", "/api/projects", "/api/projects/p/setup", "/api/requests",
		"/api/tickets/p/t/start", "/api/tickets/p/t/take", "/api/sessions/h/show"} {
		if w := postFrom(s, path, "https://evil.example"); w.Code != http.StatusForbidden {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
	if log := orcaCalls(t, calls); log != "" {
		t.Errorf("Orca was reached:\n%s", log)
	}
}

func postFrom(s *dashServer, path, origin string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", path, strings.NewReader("{}"))
	r.Header.Set("Origin", origin)
	w := httptest.NewRecorder()
	s.mux().ServeHTTP(w, r)
	return w
}

func TestRequestWaitsWhenOrcaIsMissing(t *testing.T) {
	s, repo, _ := startBench(t)
	project := addRepo(t, s, repo)
	t.Setenv("ORCA_CLI_COMMAND", filepath.Join(t.TempDir(), "gone"))
	got := answer(t, s, "/api/requests", `{"project":"`+project+`","text":"Keep me"}`, http.StatusOK)
	if got["line"] != lineQueued || got["why"] != "Orca is not installed" {
		t.Fatalf("answer = %v", got)
	}
	answer(t, s, "/api/tickets/"+project+"/"+got["ticket"].(string)+"/start", `{"now":true}`, http.StatusBadGateway)
	if _, doc := lineOf(t, s, project, got["ticket"].(string)); doc.Get("title") != "Keep me" {
		t.Errorf("the request was lost: %v", doc)
	}
}

func TestTwoRequestsInARowTakeTurns(t *testing.T) {
	s, repo, calls := startBench(t)
	project := addRepo(t, s, repo)
	first := answer(t, s, "/api/requests", `{"project":"`+project+`","text":"One"}`, http.StatusOK)
	if got := answer(t, s, "/api/requests", `{"project":"`+project+`","text":"Two"}`, http.StatusOK); got["line"] != lineQueued {
		t.Errorf("second = %v", got)
	}
	// a second dashboard does not know when this one opened a session
	lineOpened = map[string]time.Time{}
	answer(t, s, "/api/tickets/"+project+"/"+first["ticket"].(string)+"/start", `{"now":true}`, http.StatusConflict)
	if n := strings.Count(orcaCalls(t, calls), "terminal create"); n != 1 {
		t.Errorf("%d sessions opened", n)
	}
}

// Work made from the dashboard closes itself once committed, like any other.
func TestRequestedWorkLandsWhenCommitted(t *testing.T) {
	s, repo, _ := startBench(t)
	project := addRepo(t, s, repo)
	id := answer(t, s, "/api/requests", `{"project":"`+project+`","text":"New page"}`, http.StatusOK)["ticket"].(string)
	st, _ := s.ticketStore(project, id)
	if got, want := readJSONField(filepath.Join(st.Home(), "checkpoint.json"), "start_sha"), gitOutIn(repo, "rev-parse", "HEAD"); got != want {
		t.Errorf("start_sha = %q, want %q", got, want)
	}
	mustWrite(t, filepath.Join(repo, "page.html"), "p\n")
	if err := statusSet(st, "in_review", "test"); err != nil {
		t.Fatal(err)
	}
	t.Chdir(repo)
	if err := writeLanding(st.Home()); err != nil {
		t.Fatal(err)
	}
	if landed(st.Home()) {
		t.Fatal("landed before the commit")
	}
	commitAll(t, repo)
	sweepCache = map[string]sweepEntry{}
	if !landed(st.Home()) {
		t.Error("not landed after the commit")
	}
}

func TestCheckoutHoldsUntilWorkIsAccepted(t *testing.T) {
	s, repo, _ := startBench(t)
	project := addRepo(t, s, repo)
	env, err := s.projectEnv(project)
	if err != nil {
		t.Fatal(err)
	}
	first := answer(t, s, "/api/requests", `{"project":"`+project+`","text":"First"}`, http.StatusOK)["ticket"].(string)
	taken := func(open ...string) string {
		handles := map[string]bool{}
		for _, h := range open {
			handles[h] = true
		}
		return checkoutTaken(ticket.New(env), repo, nil, handles)
	}
	// Another dashboard on this machine knows it from disk alone.
	lineOpened = map[string]time.Time{}
	if got := taken(); got != "a session is just starting" {
		t.Errorf("just started: %q", got)
	}
	st, _ := s.ticketStore(project, first)
	e := readLine(ticket.ReadDoc(st.IndexPath()))
	e.At = "2026-01-01T00:00:00Z"
	if err := writeLine(st, e); err != nil {
		t.Fatal(err)
	}
	// Orca shows the terminal, but no agent has reported: it may be asking to
	// trust the folder.
	if got := taken("term_new"); !strings.Contains(got, "First") {
		t.Errorf("silent session: %q", got)
	}
	if got := taken(); got != "" {
		t.Errorf("closed session: %q", got)
	}
	stray, page := filepath.Join(repo, "notes.txt"), filepath.Join(repo, "page.html")
	mustWrite(t, stray, "n\n")
	mustWrite(t, page, "p\n")
	old := time.Now().Add(-1000 * time.Hour)
	if err := os.Chtimes(stray, old, old); err != nil {
		t.Fatal(err)
	}
	if got := taken(); !strings.HasPrefix(got, "1 changed file") {
		t.Errorf("a new file that nobody accepted: %q", got)
	}
}
