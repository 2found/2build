//go:build unix

package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/2found/2build/internal/config"
)

// checkSandbox gives a test its own queue and a runner inside this process.
func checkSandbox(t *testing.T) string {
	t.Helper()
	t.Setenv("BABYSIT_HOME", t.TempDir())
	poll, start := checkPoll, startCheckWorker
	checkPoll = 5 * time.Millisecond
	startCheckWorker = func(id string) error {
		lock, err := checkFlock(filepath.Join(checkJobDir(id), "lock"), syscall.LOCK_EX)
		if err != nil {
			return err
		}
		go func() {
			defer lock.Close()
			if err := runCheckJob(id, make(chan os.Signal)); err != nil {
				t.Error(err)
			}
		}()
		return nil
	}
	t.Cleanup(func() { checkPoll, startCheckWorker = poll, start })
	repo, err := filepath.EvalSymlinks(copyRepo(t, "a.txt", "a\n"))
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

func request(t *testing.T, dir, command string, fresh bool) checkJob {
	t.Helper()
	job, err := requestCheck(checkSpec{Name: command, Dir: dir, Command: command}, fresh, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	return job
}

func await(t *testing.T, job checkJob) checkResult {
	t.Helper()
	r := awaitChecks([]checkJob{job}, 30*time.Second)[0]
	if r == nil {
		t.Fatalf("%s still running", job.Command)
	}
	return *r
}

func TestCheckReusesAPassOnlyForTheSameContent(t *testing.T) {
	repo := checkSandbox(t)
	runs := filepath.Join(t.TempDir(), "runs")
	command := "echo x >> " + runs
	count := func() int {
		raw, _ := os.ReadFile(runs)
		return strings.Count(string(raw), "x")
	}
	if r := await(t, request(t, repo, command, false)); r.State != "pass" || r.Reused {
		t.Fatalf("first run: %+v", r)
	}
	if r := await(t, request(t, repo, command, false)); !r.Reused || count() != 1 {
		t.Fatalf("same content must reuse the pass: %+v, runs %d", r, count())
	}
	if r := await(t, request(t, repo, command, true)); r.Reused || count() != 2 {
		t.Fatalf("--fresh must run: %+v, runs %d", r, count())
	}
	// An untracked file is content too.
	if err := os.WriteFile(filepath.Join(repo, "new.txt"), []byte("n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := await(t, request(t, repo, command, false)); r.Reused || count() != 3 {
		t.Fatalf("changed content must run: %+v, runs %d", r, count())
	}
}

func TestCheckNeverReusesAFailureOrAMovedTree(t *testing.T) {
	repo := checkSandbox(t)
	fail := "echo broken; exit 3"
	for range 2 {
		r := await(t, request(t, repo, fail, false))
		if r.State != "fail" || r.Exit != 3 || r.Reused {
			t.Fatalf("%+v", r)
		}
		if tail := strings.Join(checkLogTail(r.Log, checkTailLines), "\n"); !strings.Contains(tail, "broken") {
			t.Fatalf("log tail %q", tail)
		}
	}
	moves := "date +%s%N >> moved.txt"
	if r := await(t, request(t, repo, moves, false)); r.State != "pass" || !r.Moved {
		t.Fatalf("a run that changed the tree must say so: %+v", r)
	}
	if r := await(t, request(t, repo, moves, false)); r.Reused {
		t.Fatalf("a pass on a tree that moved proves nothing: %+v", r)
	}
}

func TestCheckJoinsAWaitingRunAndLimitsHowManyRun(t *testing.T) {
	repo := checkSandbox(t)
	if err := config.Set("check_slots", "1"); err != nil {
		t.Fatal(err)
	}
	gate := filepath.Join(t.TempDir(), "gate")
	first := request(t, repo, "while [ ! -e "+gate+" ]; do sleep 0.02; done", false)
	started := func(id string) bool {
		job, err := readCheckJob(id)
		return err == nil && !job.Started.IsZero()
	}
	for deadline := time.Now().Add(20 * time.Second); !started(first.ID); time.Sleep(checkPoll) {
		if time.Now().After(deadline) {
			t.Fatal("first check never started")
		}
	}
	waiting := request(t, repo, "true", false)
	if err := os.WriteFile(filepath.Join(repo, "edit.txt"), []byte("e"), 0o644); err != nil {
		t.Fatal(err)
	}
	// It reads the files when it starts, so the edit above is covered.
	if again := request(t, repo, "true", false); again.ID != waiting.ID {
		t.Fatalf("a second request must join the waiting run: %s, %s", waiting.ID, again.ID)
	}
	if started(waiting.ID) {
		t.Fatal("one slot, yet two checks run")
	}
	if got := awaitChecks([]checkJob{waiting}, 20*time.Millisecond)[0]; got != nil {
		t.Fatalf("an unfinished run must report as running: %+v", got)
	}
	if err := os.WriteFile(gate, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if r := await(t, first); r.State != "pass" {
		t.Fatalf("%+v", r)
	}
	if r := await(t, waiting); r.State != "pass" || r.Tree != checkTree(repo) {
		t.Fatalf("the waiting run must have read the edited files: %+v", r)
	}
}

func TestCheckTimeoutStopsTheWholeGroup(t *testing.T) {
	repo := checkSandbox(t)
	left := filepath.Join(t.TempDir(), "left")
	spec := checkSpec{Name: "hang", Dir: repo, Command: "(sleep 2; touch " + left + ") & sleep 60"}
	job, err := requestCheck(spec, false, 200*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if r := await(t, job); r.State != "timeout" || r.Exit == 0 {
		t.Fatalf("%+v", r)
	}
	time.Sleep(2200 * time.Millisecond)
	if fileExists(left) {
		t.Fatal("a child of the stopped check kept running")
	}
}

func TestCheckReportsALostRunner(t *testing.T) {
	repo := checkSandbox(t)
	startCheckWorker = func(string) error { return nil }
	job := request(t, repo, "true", false)
	r := await(t, job)
	if r.State != "lost" {
		t.Fatalf("%+v", r)
	}
	if code, err := reportChecks([]checkJob{job}, []*checkResult{&r}, false); code != 1 || err != nil {
		t.Fatalf("a lost run is not a pass: %d, %v", code, err)
	}
}

func TestCheckPicksServicesFromQAConfig(t *testing.T) {
	repo := checkSandbox(t)
	t.Chdir(repo)
	write := func(path, body string) {
		t.Helper()
		path = filepath.Join(repo, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("api/a.txt", "a")
	write("web/w.txt", "w")
	write(".babysit/qa.yaml", "version: 1\nservices:\n  api:\n    dir: api\n    check: echo api\n  web:\n    dir: web\n    check: echo web\n")
	for _, args := range [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "x"}} {
		if _, err := gitPlumb(repo, nil, args...); err != nil {
			t.Fatal(err)
		}
	}
	names := func(o checkOptions) string {
		specs, err := checkSpecs(o)
		if err != nil {
			return "error: " + err.Error()
		}
		var out []string
		for _, s := range specs {
			out = append(out, s.Name)
		}
		return strings.Join(out, " ")
	}
	if got := names(checkOptions{}); !strings.Contains(got, "no service has uncommitted changes") {
		t.Fatal(got)
	}
	write("web/w.txt", "changed")
	if got := names(checkOptions{}); got != "web" {
		t.Fatal(got)
	}
	if got := names(checkOptions{all: true}); got != "api web" {
		t.Fatal(got)
	}
	if got := names(checkOptions{names: []string{"nope"}}); !strings.Contains(got, `no service "nope"`) {
		t.Fatal(got)
	}
}

func TestCheckTreeRefusesASubmoduleWithEdits(t *testing.T) {
	repo := checkSandbox(t)
	inner := copyRepo(t, "a.txt", "a\n")
	for _, args := range [][]string{
		{"-c", "protocol.file.allow=always", "submodule", "add", "-q", inner, "sub"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "sub"},
	} {
		if _, err := gitPlumb(repo, nil, args...); err != nil {
			t.Fatal(err)
		}
	}
	if checkTree(repo) == "" {
		t.Fatal("a clean submodule must not block reuse")
	}
	if err := os.WriteFile(filepath.Join(repo, "sub", "edit.txt"), []byte("e"), 0o644); err != nil {
		t.Fatal(err)
	}
	if tree := checkTree(repo); tree != "" {
		t.Fatalf("edits inside a submodule are invisible to the tree, got %s", tree)
	}
}

func TestCheckArguments(t *testing.T) {
	for _, bad := range [][]string{{"--wait", "soon"}, {"--nope"}, {"web", "--run", "true"}, {"wait"}, {"wait", "../x"}, {"--run"}} {
		if _, err := parseCheckArgs(bad); err == nil {
			t.Errorf("%v must be refused", bad)
		}
	}
	o, err := parseCheckArgs([]string{"--run", "a", "--run=b", "--wait=30s", "--fresh"})
	if err != nil || strings.Join(o.runs, ",") != "a,b" || o.wait != 30*time.Second || !o.fresh {
		t.Fatalf("%+v %v", o, err)
	}
}
