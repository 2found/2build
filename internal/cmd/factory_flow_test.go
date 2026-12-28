package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/2found/2build/internal/dashboard"
	"github.com/2found/2build/internal/factory"
)

var flowNow = time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

// flowCommit is one commit of a fixed history. Ages are hours before flowNow;
// authored is the committed age when zero. Parents are earlier commits, counted
// from 1; none makes a root.
type flowCommit struct {
	ref, subject        string
	committed, authored float64
	parents             []int
}

// flowRepo is a copyRepo repository whose history is replaced by commits, in
// one git process.
func flowRepo(t *testing.T, commits []flowCommit) string {
	t.Helper()
	// No ~/.gitconfig and no real state under these tests.
	t.Setenv("HOME", t.TempDir())
	t.Setenv("BABYSIT_HOME", t.TempDir())
	dir := copyRepo(t, "a.txt", "a\n")
	var stream strings.Builder
	at := func(age float64) int64 { return flowNow.Add(-time.Duration(age * float64(time.Hour))).Unix() }
	for i, c := range commits {
		ref := orDefault(c.ref, "main")
		authored := c.authored
		if authored == 0 {
			authored = c.committed
		}
		if len(c.parents) == 0 {
			fmt.Fprintf(&stream, "reset refs/heads/%s\n", ref)
		}
		fmt.Fprintf(&stream, "commit refs/heads/%s\nmark :%d\nauthor T <t@t.test> %d +0000\ncommitter T <t@t.test> %d +0000\ndata %d\n%s\n",
			ref, i+1, at(authored), at(c.committed), len(c.subject), c.subject)
		for j, p := range c.parents {
			verb := "merge"
			if j == 0 {
				verb = "from"
			}
			fmt.Fprintf(&stream, "%s :%d\n", verb, p)
		}
		stream.WriteString("\n")
	}
	cmd := exec.Command("git", "fast-import", "--quiet", "--force")
	cmd.Dir, cmd.Stdin = dir, strings.NewReader(stream.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("fast-import: %v\n%s", err, out)
	}
	return dir
}

// flowChain is direct commits on main, oldest first, one for each age.
func flowChain(subject string, ages ...float64) []flowCommit {
	var out []flowCommit
	for i, age := range ages {
		c := flowCommit{subject: subject, committed: age}
		if i > 0 {
			c.parents = []int{i}
		}
		out = append(out, c)
	}
	return out
}

func readFlow(t *testing.T, dir string) string {
	t.Helper()
	r, err := factory.Flow(context.Background(), dir, flowNow)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(r)
	s := strings.TrimPrefix(string(b), `{"window_days":7,"at":"2026-12-28T12:00:00Z",`)
	return strings.TrimSuffix(s, "}")
}

func wantFlow(t *testing.T, dir, want string) {
	t.Helper()
	if got := readFlow(t, dir); got != want {
		t.Errorf("flow\n got %s\nwant %s", got, want)
	}
}

func TestFlowDirectSquashReleaseAndRevert(t *testing.T) {
	h := []flowCommit{{subject: "feat: too old", committed: 400}}
	add := func(subject string, age float64) {
		h = append(h, flowCommit{subject: subject, committed: age, parents: []int{len(h)}})
	}
	for _, age := range []float64{300, 290, 280, 270, 200} {
		add("feat: before", age)
	}
	add("feat: one", 150)
	// A slow clock: not counted, and it does not hide what is under it.
	add("feat: slow clock", 360)
	add("Add the thing (#12)", 100) // a squash merge is one direct commit
	add(`Revert "feat: one"`, 90)
	add("fix(api): two", 50)
	add("chore(release): v1.2.0", 40)
	add("docs: three", -2) // a clock that runs ahead
	dir := flowRepo(t, h)
	wantFlow(t, dir, `"ref":"main","shipped":{"now":5,"before":5,"few":false},`+
		`"lead":{"now":null,"before":null,"few":true,"untimed":5},"repair":{"now":0.4,"before":0,"few":false}`)

	// A new commit is seen at once: nothing is remembered between two readings.
	runGit(t, dir, "-c", "user.name=T", "-c", "user.email=t@t.test", "commit", "-q", "--allow-empty", "-m", "fix: four")
	if got := readFlow(t, dir); !strings.Contains(got, `"shipped":{"now":6,`) {
		t.Errorf("after a commit: %s", got)
	}
}

func TestFlowMergeLead(t *testing.T) {
	h := []flowCommit{{subject: "feat: root", committed: 500}}
	tip := 1
	// merge adds a branch of the given (authored, subject) commits and its merge.
	merge := func(subject string, committed float64, branch ...flowCommit) {
		from := tip
		for _, c := range branch {
			c.ref, c.parents = "side", []int{from}
			h = append(h, c)
			from = len(h)
		}
		h = append(h, flowCommit{subject: subject, committed: committed, parents: []int{tip, from}})
		tip = len(h)
	}
	work := func(subject string, authored, committed float64) flowCommit {
		return flowCommit{subject: subject, authored: authored, committed: committed}
	}
	// Before: one merge, 2 h from the first commit.
	merge("Merge branch 'a'", 200, work("feat: a", 202, 201))
	// Now: 1 h, 3 h (oldest of two) and 10 h; the branch names the change when
	// git wrote the merge subject.
	merge("Merge branch 'b'", 100, work("fix: b", 101, 100.5))
	merge("Merge pull request #3 from o/c", 80, work("fix: c", 83, 82), work("feat: more", 81, 80.5))
	merge("feat: d", 60, work("fix: d", 70, 61))
	// Authored after the merge (clock skew): no start time, never a negative one.
	merge("Merge branch 'e'", 40, work("feat: e", 30, 41))
	dir := flowRepo(t, h)
	wantFlow(t, dir, `"ref":"main","shipped":{"now":4,"before":1,"few":true},`+
		`"lead":{"now":180,"before":120,"few":true,"untimed":1},"repair":{"now":0.5,"before":0,"few":true}`)
}

func TestFlowRefAndShallow(t *testing.T) {
	ages := []float64{900, 300, 250, 200, 190, 180, 100, 90, 80, 70, 60}
	origin := flowRepo(t, flowChain("feat: x", ages...))
	clone := func(args ...string) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), "clone")
		runGit(t, "", append(append([]string{"clone", "-q", "--no-local"}, args...), "file://"+filepath.ToSlash(origin), dir)...)
		return dir
	}
	full := clone()
	// origin/HEAD is read, not the branch checked out here.
	runGit(t, full, "checkout", "-q", "-b", "other", "HEAD~8")
	wantFlow(t, full, `"ref":"origin/main","shipped":{"now":5,"before":5,"few":false},`+
		`"lead":{"now":null,"before":null,"few":true,"untimed":5},"repair":{"now":0,"before":0,"few":false}`)

	// Ten days of history: the window before is unknown, not small.
	wantFlow(t, clone("--depth", "8"), `"ref":"origin/main","shipped":{"now":5,"before":null,"few":true},`+
		`"lead":{"now":null,"before":null,"few":true,"untimed":5},"repair":{"now":0,"before":null,"few":true}`)
	wantFlow(t, clone("--depth", "3"), `"ref":"origin/main","shipped":{"now":null,"before":null,"few":true},`+
		`"lead":{"now":null,"before":null,"few":true,"untimed":0},"repair":{"now":null,"before":null,"few":true}`)

	// Without main, master or a remote, HEAD is read.
	runGit(t, origin, "branch", "-q", "-m", "trunk")
	if got := readFlow(t, origin); !strings.HasPrefix(got, `"ref":"HEAD",`) {
		t.Errorf("trunk only: %s", got)
	}
}

// A shallow clone that cuts a merged branch cannot say when its work started.
func TestFlowShallowCutBranch(t *testing.T) {
	h := []flowCommit{
		{subject: "feat: a", committed: 900},
		{subject: "feat: b", committed: 400, parents: []int{1}},
		{subject: "feat: c", committed: 300, parents: []int{2}},
	}
	from := 3
	for _, age := range []float64{60, 50, 40, 30, 25, 20} {
		h = append(h, flowCommit{ref: "side", subject: "fix: part", committed: age, parents: []int{from}})
		from = len(h)
	}
	h = append(h, flowCommit{subject: "Merge branch 'side'", committed: 10, parents: []int{3, from}})
	origin := flowRepo(t, h)
	if got := readFlow(t, origin); !strings.Contains(got, `"lead":{"now":3000,"before":null,"few":true,"untimed":0}`) {
		t.Errorf("full: %s", got)
	}
	dir := filepath.Join(t.TempDir(), "clone")
	runGit(t, "", "clone", "-q", "--no-local", "--depth", "4", "file://"+filepath.ToSlash(origin), dir)
	if got := readFlow(t, dir); !strings.Contains(got, `"lead":{"now":null,"before":null,"few":true,"untimed":1}`) {
		t.Errorf("cut: %s", got)
	}
}

func TestFlowCommandExitAndOutput(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("BABYSIT_HOME", t.TempDir())
	code, out, errOut := runFactory(runFactoryFlow, "--dir", t.TempDir())
	if code != 1 || out != "" || !strings.HasSuffix(errOut, "is not a git repository\n") || strings.Count(errOut, "\n") != 1 {
		t.Errorf("plain folder: exit %d %q %q", code, out, errOut)
	}
	unborn := t.TempDir()
	runGit(t, "", "init", "-q", unborn)
	code, out, errOut = runFactory(runFactoryFlow, "--dir", unborn, "--json")
	if code != 1 || out != "" || !strings.HasSuffix(errOut, "has no commits yet\n") || strings.Count(errOut, "\n") != 1 {
		t.Errorf("unborn: exit %d %q %q", code, out, errOut)
	}
	if code, _, errOut = runFactory(runFactoryFlow, "--nope"); code != 2 || !strings.Contains(errOut, "Usage:") {
		t.Errorf("usage: exit %d %q", code, errOut)
	}

	repo := copyRepo(t, "a.txt", "a\n")
	code, out, errOut = runFactory(runFactoryFlow, "--dir", repo)
	for _, part := range []string{"on main", "shipped          1", "too few to judge", "with no start time: 1 "} {
		if code != 0 || !strings.Contains(out, part) {
			t.Fatalf("text: exit %d, no %q in %q %q", code, part, out, errOut)
		}
	}
	code, out, _ = runFactory(runFactoryFlow, "--dir", repo, "--json")
	var r factory.FlowReport
	if err := json.Unmarshal([]byte(out), &r); err != nil || code != 0 || r.WindowDays != 7 || *r.Shipped.Now != 1 || r.Lead.Untimed != 1 {
		t.Errorf("json: exit %d %v %s", code, err, out)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := factory.Flow(cancelled, repo, flowNow); err == nil || !strings.Contains(err.Error(), "took too long") {
		t.Errorf("cancelled: %v", err)
	}
}

// fakeFlow counts readings and holds each one until release is closed.
type fakeFlow struct {
	mu            sync.Mutex
	calls         map[string]int
	running, most int
	release       chan struct{}
	err           error
	panics        bool
}

func newFakeFlow() *fakeFlow {
	return &fakeFlow{calls: map[string]int{}, release: make(chan struct{})}
}

func (f *fakeFlow) measure(_ context.Context, repo string, _ time.Time) (factory.FlowReport, error) {
	f.mu.Lock()
	f.calls[repo]++
	f.running++
	f.most = max(f.most, f.running)
	f.mu.Unlock()
	<-f.release
	f.mu.Lock()
	defer f.mu.Unlock()
	f.running--
	if f.panics {
		panic("boom")
	}
	return factory.FlowReport{WindowDays: 7, Ref: repo}, f.err
}

func (f *fakeFlow) count(repo string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[repo]
}

// settle waits until no refresh of the cache is running or queued.
func settle(t *testing.T, c *flowCache) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(time.Millisecond) {
		c.mu.Lock()
		busy := false
		for _, e := range c.repos {
			busy = busy || e.busy
		}
		c.mu.Unlock()
		if !busy {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("a refresh never ended")
		}
	}
}

func TestFlowBlockNeverWaits(t *testing.T) {
	fake := newFakeFlow()
	c := newFlowCache(fake.measure)
	now := flowNow
	var clock sync.Mutex
	c.now = func() time.Time { clock.Lock(); defer clock.Unlock(); return now }
	advance := func(d time.Duration) { clock.Lock(); defer clock.Unlock(); now = now.Add(d) }

	if c.block("", false) != nil || c.block("", true) != nil {
		t.Fatal("a project with no folder has no numbers")
	}
	// The readings are held, so a poll that waited would never get here.
	repos := []string{"a", "b", "c", "d", "e", "f"}
	for range 3 {
		for _, r := range repos {
			if got := c.block(r, false); got != nil {
				t.Fatalf("%s: %v before any reading", r, got)
			}
		}
	}
	close(fake.release)
	settle(t, c)
	for _, r := range repos {
		if got := c.block(r, false); got == nil || got["ref"] != r || fake.count(r) != 1 {
			t.Fatalf("%s: %v after %d readings", r, got, fake.count(r))
		}
	}
	if fake.most > flowAtOnce {
		t.Errorf("%d readings together, at most %d", fake.most, flowAtOnce)
	}

	// Stale: the old answer at once, one refresh behind it.
	fake.release = make(chan struct{})
	advance(flowFreshFor)
	for range 3 {
		if got := c.block("a", false); got == nil {
			t.Fatal("the old answer is served while refreshing")
		}
	}
	fake.err = errors.New("broken")
	close(fake.release)
	settle(t, c)
	// A failed reading is kept as long as a good one.
	for range 3 {
		if got := c.block("a", false); got != nil {
			t.Fatalf("after a failure: %v", got)
		}
		settle(t, c)
	}
	if n := fake.count("a"); n != 2 {
		t.Fatalf("%d readings, want 2", n)
	}

	// A panic is a failed reading, not the end of the process.
	fake.err, fake.panics = nil, true
	advance(flowFreshFor)
	c.block("a", false)
	settle(t, c)
	if c.block("a", false) != nil || fake.count("a") != 3 {
		t.Fatalf("after a panic: %d readings", fake.count("a"))
	}
	if len(c.slots) != 0 {
		t.Errorf("%d slots still held", len(c.slots))
	}
}

func TestFlowBlockStaticAndWiring(t *testing.T) {
	fake := newFakeFlow()
	close(fake.release)
	c := newFlowCache(fake.measure)
	// A static snapshot gets the numbers at once, and composing twice reads once.
	for range 2 {
		if got := c.block("a", true); got == nil || got["ref"] != "a" {
			t.Fatalf("static: %v", got)
		}
	}
	fake.err = errors.New("broken")
	for range 2 {
		if c.block("b", true) != nil {
			t.Fatal("static failure must be null")
		}
	}
	if fake.count("a") != 1 || fake.count("b") != 1 {
		t.Errorf("readings: %v", fake.calls)
	}

	var o dashboard.Options
	o.StateDir = t.TempDir()
	factoryOptions(&o)
	repo := copyRepo(t, "a.txt", "a\n")
	if got := o.Flow(repo, true); got == nil || got["ref"] != "main" {
		t.Errorf("the dashboard's callback: %v", got)
	}
	if got := o.Flow(filepath.Join(os.TempDir(), "bbs-no-such-folder"), true); got != nil {
		t.Errorf("missing folder: %v", got)
	}
}
