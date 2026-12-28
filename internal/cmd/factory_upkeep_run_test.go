//go:build unix

package cmd

import (
	"context"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/2found/2build/internal/agent"
	"github.com/2found/2build/internal/ticket"
)

// TestUpkeepEnsureHelper is `bbs ticket ensure` in a child process: the test
// binary stands in for bbs, and runEnsure exits.
func TestUpkeepEnsureHelper(t *testing.T) {
	analytics := os.Getenv("BBS_TEST_ENSURE")
	if analytics == "" {
		t.Skip("run by the upkeep tests")
	}
	_ = os.RemoveAll(os.Getenv("BABYSIT_ANALYTICS_DIR"))
	os.Setenv("BABYSIT_ANALYTICS_DIR", analytics)
	runEnsure(flag.Args()[2:]) // after `ticket ensure`
}

func ensureInChild(t *testing.T) {
	old := upkeepBbs
	t.Cleanup(func() { upkeepBbs = old })
	analytics := t.TempDir()
	upkeepBbs = func(dir string, env []string, args ...string) (string, error) {
		c := exec.Command(os.Args[0], append([]string{"-test.run=^TestUpkeepEnsureHelper$", "--"}, args...)...)
		c.Dir, c.Env = dir, append(env, "BBS_TEST_ENSURE="+analytics)
		out, err := c.CombinedOutput()
		return string(out), err
	}
}

func (f upkeepFixture) ticketPath(t *testing.T, id string) string {
	t.Helper()
	project, _ := upkeepProject(f.repo)
	return filepath.Join(f.home, "projects", project, "tickets", id, "index.json")
}

func upkeepTicket(t *testing.T, f upkeepFixture, id string) ticket.Doc {
	t.Helper()
	return ticket.ReadDoc(f.ticketPath(t, id))
}

// gitState is what of the owner's checkout a round must leave alone.
func gitState(t *testing.T, repo string) string {
	t.Helper()
	var all []string
	for _, args := range [][]string{{"status", "--porcelain"}, {"rev-parse", "HEAD"}, {"branch", "--show-current"}} {
		out, err := upkeepGit(repo, args...)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, out)
	}
	return strings.Join(all, "|")
}

func TestUpkeepRunLeavesTheFixForTheOwner(t *testing.T) {
	f := newUpkeepFixture(t)
	ensureInChild(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "outer")
	// The owner is mid-work on a ticket branch.
	runGit(t, f.repo, "checkout", "-q", "-b", "feat/bs-owner123_work")
	mustWrite(t, filepath.Join(f.repo, "app.txt"), "half done\n")
	before := gitState(t, f.repo)
	record := filepath.Join(f.bin, "record")
	f.script(t, "claude", `{ echo "cwd=$(pwd -P)"; echo "pwd=$PWD"; echo "ticket=$BABYSIT_TICKET"; echo "role=$AGENT_ROLE"; echo "session=$CLAUDE_CODE_SESSION_ID"; printf 'arg=%s\n' "$@"; } > `+shellQuote(record)+`
echo fixed >> app.txt`)

	code, out, errOut := upkeepCLI("run", "--dir", f.repo)
	if code != 0 {
		t.Fatalf("run: %d %s %s", code, out, errOut)
	}
	got := map[string]string{}
	var argv []string
	for _, line := range strings.Split(strings.TrimSpace(readUnit(t, record)), "\n") {
		k, v, _ := strings.Cut(line, "=")
		if k == "arg" {
			argv = append(argv, v)
		} else {
			got[k] = v
		}
	}
	id := got["ticket"]
	worktree := filepath.Join(f.repo, ".babysit", "worktrees", id+"_weekly-upkeep")
	if !strings.HasPrefix(id, "bs-") || got["cwd"] != worktree || got["pwd"] != worktree || got["role"] != "general" || got["session"] != "" {
		t.Errorf("agent saw %v, want worktree %s", got, worktree)
	}
	if want := "-p|--dangerously-skip-permissions|/bbs:autopilot upkeep --auto"; strings.Join(argv, "|") != want {
		t.Errorf("args = %q", argv)
	}
	if gitState(t, f.repo) != before || readUnit(t, filepath.Join(f.repo, "app.txt")) != "half done\n" {
		t.Errorf("the owner's checkout changed: %s -> %s", before, gitState(t, f.repo))
	}
	if readUnit(t, filepath.Join(worktree, "app.txt")) != "one\nfixed\n" {
		t.Error("the fix is not in the worktree, cut from the base branch")
	}
	if dirty, _ := upkeepGit(worktree, "status", "--porcelain"); dirty == "" {
		t.Error("the fix was not left uncommitted")
	}
	doc := upkeepTicket(t, f, id)
	if doc.Get("title") != "Weekly upkeep" || doc.Get("status") == "done" || doc.Get("status") == "cancelled" ||
		!strings.Contains(doc.Get("labels"), "upkeep") {
		t.Errorf("ticket = %v", doc)
	}
	project, _ := upkeepProject(f.repo)
	if upkeepRunning(project) {
		t.Error("the lock is still held")
	}

	// The open fix holds back the next round, scheduled or by hand.
	code, _, errOut = upkeepCLI("run", "--dir", f.repo)
	if code != 1 || !strings.Contains(errOut, "waiting for you: "+id) {
		t.Errorf("second run: %d %s", code, errOut)
	}
	code, out, errOut = upkeepCLI("run", "--scheduled", "--dir", f.repo)
	if code != 0 || errOut != "" || strings.Count(out, "\n") != 1 || !strings.Contains(out, "waiting for you") {
		t.Errorf("second scheduled run: %d %q %q", code, out, errOut)
	}
	if code, out, _ := upkeepCLI("status", "--json", "--dir", f.repo); code != 0 ||
		!strings.Contains(out, `"ticket": "`+id+`"`) || !strings.Contains(out, "waiting for you") {
		t.Errorf("status: %s", out)
	}
}

func TestUpkeepRunClosesAnEmptyRound(t *testing.T) {
	f := newUpkeepFixture(t)
	ensureInChild(t)
	ticketFile := filepath.Join(f.bin, "ticket")
	run := func(body string) (string, int, string) {
		t.Helper()
		f.script(t, "claude", `echo "$BABYSIT_TICKET" > `+shellQuote(ticketFile)+"\n"+body)
		code, out, errOut := upkeepCLI("run", "--dir", f.repo)
		return strings.TrimSpace(readUnit(t, ticketFile)), code, out + errOut
	}
	tickets := filepath.Dir(filepath.Dir(f.ticketPath(t, "any")))
	home := shellQuote(tickets) + `/"$BABYSIT_TICKET"`
	// An agent that did nothing at all did not finish a round.
	silent, code, out := run("exit 0")
	if code != 0 || upkeepTicket(t, f, silent).Get("status") != "cancelled" {
		t.Fatalf("silent round: %d %s %s", code, out, upkeepTicket(t, f, silent).Get("status"))
	}
	// Nothing worth fixing: done, and the next round is free to start.
	id, code, out := run("mkdir -p " + home + "/handoffs; echo measured > " + home + "/handoffs/001-upkeep.md")
	if code != 0 || upkeepTicket(t, f, id).Get("status") != "done" {
		t.Fatalf("empty round: %d %s %s", code, out, upkeepTicket(t, f, id).Get("status"))
	}
	id2, code, out := run("echo boom >&2; exit 7")
	if id2 == id || code != 1 || upkeepTicket(t, f, id2).Get("status") != "cancelled" {
		t.Fatalf("failed round: %d %s %s", code, out, upkeepTicket(t, f, id2).Get("status"))
	}
	// A blocked run keeps its ticket, so the owner sees it.
	blocked, code, out := run(`echo '{"status":"blocked"}' > ` + home + `/checkpoint.json`)
	if code != 0 || upkeepTicket(t, f, blocked).Get("status") == "done" {
		t.Fatalf("blocked round: %d %s", code, out)
	}
	if err := os.RemoveAll(filepath.Dir(f.ticketPath(t, blocked))); err != nil {
		t.Fatal(err)
	}
	// A commit is a change too: it waits for the owner.
	id3, code, out := run("echo more >> app.txt; git commit -qam fix")
	if code != 0 || upkeepTicket(t, f, id3).Get("status") == "done" {
		t.Fatalf("committed round: %d %s", code, out)
	}
}

// waitDead fails the test when pid outlives the round by more than a moment.
func waitDead(t *testing.T, pidFile string) {
	t.Helper()
	pid, err := strconv.Atoi(strings.TrimSpace(readUnit(t, pidFile)))
	if err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(5 * time.Second); syscall.Kill(pid, 0) == nil; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("process %d of the agent survived", pid)
		}
	}
}

func TestUpkeepRunKillsTheWholeGroup(t *testing.T) {
	f := newUpkeepFixture(t)
	ensureInChild(t)
	oldLimit, oldGrace := upkeepTimeLimit, upkeepGrace
	t.Cleanup(func() { upkeepTimeLimit, upkeepGrace = oldLimit, oldGrace })
	upkeepTimeLimit, upkeepGrace = 2*time.Second, 500*time.Millisecond
	// macOS checks a new program at its first start, for seconds on a busy
	// machine: that start must not count against the limits below.
	script := func(body string) {
		f.script(t, "claude", "[ -z \"$WARM\" ] || exit 0\n"+body)
		c := exec.Command(filepath.Join(f.bin, "claude"))
		c.Env = append(os.Environ(), "WARM=1")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("warm: %v %s", err, out)
		}
	}
	pidFile := filepath.Join(f.bin, "child.pid")
	// The agent and its child both ignore SIGTERM.
	script("trap '' TERM\nsleep 60 &\necho $! > " + shellQuote(pidFile) + "\nwait")

	code, _, errOut := upkeepCLI("run", "--dir", f.repo)
	if code != 1 || !strings.Contains(errOut, "limit") || !strings.Contains(errOut, "cancelled") {
		t.Fatalf("run: %d %s", code, errOut)
	}
	waitDead(t, pidFile)
	project, _ := upkeepProject(f.repo)
	if upkeepRunning(project) {
		t.Error("the lock is still held")
	}

	// A child left running after a clean exit goes too, as does one of a
	// round stopped by a signal.
	script("sleep 60 &\necho $! > " + shellQuote(pidFile))
	p, err := agent.ByName("claude")
	if err != nil {
		t.Fatal(err)
	}
	upkeepTimeLimit = time.Minute
	if err := upkeepAgentRun(context.Background(), p, f.repo, os.Environ()); err != nil {
		t.Fatal(err)
	}
	waitDead(t, pidFile)
	script("sleep 60 &\necho $! > " + shellQuote(pidFile) + "\nwait")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := upkeepAgentRun(ctx, p, f.repo, os.Environ()); err == nil || !strings.Contains(err.Error(), "signal") {
		t.Errorf("stopped round: %v", err)
	}
	waitDead(t, pidFile)
}

func TestUpkeepRunWithoutItsAgentOrLock(t *testing.T) {
	f := newUpkeepFixture(t)
	project, _ := upkeepProject(f.repo)
	tickets := filepath.Join(f.home, "projects", project, "tickets")
	release, err := upkeepLock(project)
	if err != nil {
		t.Fatal(err)
	}
	if !upkeepRunning(project) {
		t.Error("a held lock does not read as running")
	}
	code, _, errOut := upkeepCLI("run", "--dir", f.repo)
	if code != 1 || !strings.Contains(errOut, "already going") {
		t.Errorf("locked run: %d %s", code, errOut)
	}
	release()
	t.Setenv("PATH", t.TempDir()+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	code, out, errOut := upkeepCLI("run", "--scheduled", "--agent", "codex", "--dir", f.repo)
	if code != 0 || errOut != "" || strings.Count(out, "\n") != 1 || !strings.Contains(out, `needs "codex" on PATH`) {
		t.Errorf("missing CLI: %d %q %q", code, out, errOut)
	}
	if left, _ := os.ReadDir(tickets); len(left) > 0 {
		t.Errorf("a refused round left tickets: %v", left)
	}
}

// getSnapshot is one served poll.
func getSnapshot(t *testing.T, s *dashServer) string {
	t.Helper()
	w := httptest.NewRecorder()
	s.handleSnapshot(w, httptest.NewRequest("GET", "/api/snapshot", nil))
	return w.Body.String()
}

func TestUpkeepRoutes(t *testing.T) {
	f := newUpkeepFixture(t)
	project, _ := upkeepProject(f.repo)
	for _, p := range []string{project, "elsewhere"} {
		if err := os.MkdirAll(filepath.Join(f.home, "projects", p, "tickets"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var started [][]string
	old := upkeepDetach
	t.Cleanup(func() { upkeepDetach = old })
	upkeepDetach = func(log string, args ...string) error {
		started = append(started, args)
		return nil
	}
	s := &dashServer{stateDir: f.home, currentSlug: project, currentDir: f.repo, origin: "http://127.0.0.1:7"}
	m := http.NewServeMux()
	s.factoryRoutes(m)
	post := func(path, origin, body string, want int, contains string) {
		t.Helper()
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		m.ServeHTTP(w, r)
		if w.Code != want || !strings.Contains(w.Body.String(), contains) {
			t.Errorf("POST %s %s from %q = %d %s, want %d %q", path, body, origin, w.Code, w.Body, want, contains)
		}
	}
	set, run := "/api/projects/"+project+"/upkeep", "/api/projects/"+project+"/upkeep/run"
	installed := func() bool { return upkeepUnitAt(f.repo).installed() }

	post(set, "http://evil.example", `{"on":true}`, 403, "cross-origin")
	post(run, "http://evil.example", ``, 403, "cross-origin")
	if installed() || len(started) > 0 {
		t.Fatal("a cross-origin request acted")
	}
	post(set, s.origin, `{}`, 400, "error")
	post("/api/projects/nope/upkeep", s.origin, `{"on":true}`, 404, "error")
	post("/api/projects/elsewhere/upkeep", s.origin, `{"on":true}`, 409, "no repository folder")
	post("/api/projects/elsewhere/upkeep/run", "", ``, 409, "no repository folder")

	t.Setenv("BABYSIT_CURRENT_AGENT", "grok")
	post(set, s.origin, `{"on":true}`, 422, `{"error":"grok cannot run upkeep unattended`)
	post(run, s.origin, ``, 422, "grok")
	if installed() {
		t.Fatal("a refused switch installed a unit")
	}
	t.Setenv("BABYSIT_CURRENT_AGENT", "claude")
	post(set, s.origin, `{"on":true}`, 200, `"on":true`)
	if !installed() {
		t.Fatal("the switch installed nothing")
	}
	// A repeat keeps the agent already chosen, whatever this process runs under.
	t.Setenv("BABYSIT_CURRENT_AGENT", "grok")
	post(set, s.origin, `{"on":true}`, 200, `"on":true`)

	post(run, s.origin, ``, 202, `"started":true`)
	want := "factory upkeep run --agent claude --dir " + f.repo
	if len(started) != 1 || strings.Join(started[0], " ") != want {
		t.Errorf("started = %q", started)
	}
	release, err := upkeepLock(project)
	if err != nil {
		t.Fatal(err)
	}
	post(run, s.origin, ``, 409, "already going")
	release()

	dir := filepath.Join(f.home, "projects", project, "tickets", "bs-open0001")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(dir, "index.json"),
		`{"id":"bs-open0001","status":"in_review","title":"Weekly upkeep","labels":["upkeep"],"created_at":"2026-12-21T09:00:00Z"}`)
	post(run, s.origin, ``, 409, "waiting for you: bs-open0001")
	post(set, s.origin, `{"on":false}`, 200,
		`"last":{"ticket":"bs-open0001","title":"Weekly upkeep","at":"2026-12-21T09:00:00Z","status":"in_review"}`)
	if installed() || len(started) != 1 {
		t.Errorf("after off: installed=%v started=%d", installed(), len(started))
	}
}
