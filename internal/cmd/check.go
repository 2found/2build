package cmd

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/2found/2build/internal/config"
	"github.com/2found/2build/internal/identity"
)

// `bbs check` runs a project's checks (tests, typecheck, lint, builds) through
// one queue per machine. Several agent sessions on one computer each start
// their own suites; without a queue they slow each other down until tests time
// out, and every agent invents its own lock file and sleep loop.
//
// A check is one shell command in one directory. It runs in a detached worker,
// so a tool call that times out loses nothing: `bbs check wait <id>` picks the
// run up again. The same command asked for twice while it still waits in the
// queue runs once, and a pass is reused while the checkout's content is
// unchanged. A failure is never reused.
//
// State is files under $BABYSIT_HOME/checks; the kernel drops every lock when
// its holder dies, so there is nothing to clean up after a crash.

const checkUsage = `Usage:
  bbs check [<service>...] [--all] [flags]     services of .babysit/qa.yaml; none named: the changed ones
  bbs check --run '<command>' [--run ...]      any command, in --dir (default: here)
  bbs check wait <id>...                       keep waiting for runs that were still going
  bbs check status                             what runs and what waits on this machine
  bbs check stop <id>...

Flags:
  --dir <path>     directory for --run
  --fresh          run again even when this exact content already passed
  --wait <dur>     return after this long with RUNNING ids (default 9m; keep it below your tool's limit)
  --timeout <dur>  stop one check after this long once it runs (default 30m)
  --json           print results as JSON

Prints one line per check, the end of the log for a failure, and RESULTS=<file>,
which "bbs autopilot verification record --file" takes as is.
Exit: 0 all passed, 1 a check failed, 2 usage, 3 still running.
`

const (
	checkDefaultWait    = 9 * time.Minute
	checkDefaultTimeout = 30 * time.Minute
	checkReuseFor       = 12 * time.Hour
	checkKeepJobs       = 7 * 24 * time.Hour
	checkQuickSeconds   = 20
	checkTailLines      = 30
	checkTailWidth      = 400
)

// checkPoll is how often waiters look again; tests shorten it.
var checkPoll = 250 * time.Millisecond

type checkJob struct {
	ID      string    `json:"id"`
	Key     string    `json:"key"`
	Name    string    `json:"name"`
	Dir     string    `json:"dir"`
	Command string    `json:"command"`
	Fresh   bool      `json:"fresh"`
	Timeout float64   `json:"timeout_s"`
	Lane    string    `json:"lane"`
	Created time.Time `json:"created"`
	PID     int       `json:"pid,omitempty"`
	Started time.Time `json:"started,omitzero"`
	Tree    string    `json:"tree,omitempty"`
}

type checkResult struct {
	State    string    `json:"state"` // pass | fail | timeout | stopped | lost
	Exit     int       `json:"exit_code"`
	Seconds  float64   `json:"seconds"`
	Log      string    `json:"log"`
	Tree     string    `json:"tree,omitempty"`
	Finished time.Time `json:"finished"`
	Moved    bool      `json:"content_changed_during_run,omitempty"`
	Reused   bool      `json:"reused,omitempty"`
}

type checkSpec struct{ Name, Dir, Command string }

func checksHome() string              { return filepath.Join(identity.BabysitHome(), "checks") }
func checkJobDir(id string) string    { return filepath.Join(checksHome(), "jobs", id) }
func checkKeyDir(key string) string   { return filepath.Join(checksHome(), "keys", key) }
func checkResultPath(d string) string { return filepath.Join(d, "result.json") }

func newCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:                "check",
		Short:              "run tests, typecheck, lint and builds through one queue per machine",
		DisableFlagParsing: true,
		RunE: func(_ *cobra.Command, args []string) error {
			code, err := runCheck(args)
			if err != nil {
				fmt.Fprintln(os.Stderr, "check:", err)
			}
			if code != 0 {
				os.Exit(code)
			}
			return nil
		},
	}
}

type checkOptions struct {
	names, runs, ids []string
	verb, dir        string
	all, fresh, json bool
	wait, timeout    time.Duration
}

func parseCheckArgs(args []string) (checkOptions, error) {
	o := checkOptions{wait: checkDefaultWait, timeout: checkDefaultTimeout}
	if len(args) > 0 {
		switch args[0] {
		case "wait", "status", "stop", "worker":
			o.verb, args = args[0], args[1:]
		}
	}
	for i := 0; i < len(args); i++ {
		name, value, inline := strings.Cut(args[i], "=")
		next := func() (string, error) {
			if inline {
				return value, nil
			}
			if i++; i >= len(args) {
				return "", fmt.Errorf("%s needs a value", name)
			}
			return args[i], nil
		}
		var v string
		var err error
		switch name {
		case "--all":
			o.all = true
		case "--fresh":
			o.fresh = true
		case "--json":
			o.json = true
		case "--run":
			if v, err = next(); err == nil {
				o.runs = append(o.runs, v)
			}
		case "--dir":
			o.dir, err = next()
		case "--wait", "--timeout":
			if v, err = next(); err != nil {
				break
			}
			var d time.Duration
			if d, err = time.ParseDuration(v); err != nil || d <= 0 {
				return o, fmt.Errorf("%s needs a duration such as 9m, got %q", name, v)
			}
			if name == "--wait" {
				o.wait = d
			} else {
				o.timeout = d
			}
		default:
			if strings.HasPrefix(args[i], "-") {
				return o, fmt.Errorf("unknown flag %s", args[i])
			}
			if o.verb != "" {
				o.ids = append(o.ids, args[i])
			} else {
				o.names = append(o.names, args[i])
			}
		}
		if err != nil {
			return o, err
		}
	}
	if len(o.runs) > 0 && (len(o.names) > 0 || o.all) {
		return o, errors.New("name services or pass --run, not both")
	}
	if (o.verb == "wait" || o.verb == "stop" || o.verb == "worker") && len(o.ids) == 0 {
		return o, fmt.Errorf("%s needs a run id", o.verb)
	}
	for _, id := range o.ids {
		if !idRe.MatchString(id) {
			return o, fmt.Errorf("%q is not a run id", id)
		}
	}
	return o, nil
}

func runCheck(args []string) (int, error) {
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		fmt.Print(checkUsage)
		return 0, nil
	}
	o, err := parseCheckArgs(args)
	if err != nil {
		return 2, fmt.Errorf("%w\n%s", err, checkUsage)
	}
	switch o.verb {
	case "worker":
		return 0, runCheckWorker(o.ids[0])
	case "status":
		return 0, printCheckStatus()
	case "stop":
		return stopChecks(o.ids)
	}

	var jobs []checkJob
	if o.verb == "wait" {
		for _, id := range o.ids {
			job, err := readCheckJob(id)
			if err != nil {
				return 2, fmt.Errorf("no run %s", id)
			}
			jobs = append(jobs, job)
		}
	} else {
		specs, err := checkSpecs(o)
		if err != nil {
			return 2, err
		}
		pruneCheckJobs(time.Now())
		for _, spec := range specs {
			job, err := requestCheck(spec, o.fresh, o.timeout)
			if err != nil {
				return 2, err
			}
			jobs = append(jobs, job)
		}
		if !o.json {
			// Printed first, so a caller cut off mid-wait still has the ids.
			if ids := unfinishedChecks(jobs); len(ids) > 0 {
				fmt.Printf("started; if this call is cut off: bbs check wait %s\n", strings.Join(ids, " "))
			}
		}
	}
	return reportChecks(jobs, awaitChecks(jobs, o.wait), o.json)
}

// ─── what to run ─────────────────────────────────────────────────────────────

func checkSpecs(o checkOptions) ([]checkSpec, error) {
	if len(o.runs) > 0 {
		dir, err := physicalDir(orDefault(o.dir, "."))
		if err != nil {
			return nil, err
		}
		var specs []checkSpec
		for _, run := range o.runs {
			if strings.TrimSpace(run) == "" {
				return nil, errors.New("--run needs a command")
			}
			specs = append(specs, checkSpec{Name: cutRunes(run, 60), Dir: dir, Command: run})
		}
		return specs, nil
	}
	if o.dir != "" {
		return nil, errors.New("--dir goes with --run")
	}
	top := gitOut("rev-parse", "--show-toplevel")
	if top == "" {
		return nil, errors.New("not in a git checkout; use --run '<command>'")
	}
	raw, err := os.ReadFile(filepath.Join(top, ".babysit", "qa.yaml"))
	if err != nil {
		return nil, errors.New("no .babysit/qa.yaml here; use --run '<command>'")
	}
	var doc struct {
		Check    string `yaml:"check"`
		Services map[string]struct {
			Dir   string `yaml:"dir"`
			Check string `yaml:"check"`
		} `yaml:"services"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf(".babysit/qa.yaml: %w; use --run '<command>'", err)
	}
	services := map[string]checkSpec{}
	var known []string
	for name, s := range doc.Services {
		if s.Check != "" {
			services[name] = checkSpec{Name: name, Dir: filepath.Join(top, s.Dir), Command: s.Check}
			known = append(known, name)
		}
	}
	sort.Strings(known)
	if len(known) == 0 {
		if doc.Check == "" {
			return nil, errors.New(".babysit/qa.yaml names no check; use --run '<command>'")
		}
		if len(o.names) > 0 {
			return nil, errors.New(".babysit/qa.yaml has no services; run bbs check with no name")
		}
		return []checkSpec{{Name: "check", Dir: top, Command: doc.Check}}, nil
	}
	names := o.names
	if o.all {
		names = known
	} else if len(names) == 0 {
		for _, name := range known {
			if dirChanged(top, services[name].Dir) {
				names = append(names, name)
			}
		}
		if len(names) == 0 {
			return nil, fmt.Errorf("no service has uncommitted changes; name one (%s) or pass --all", strings.Join(known, ", "))
		}
	}
	var specs []checkSpec
	for _, name := range names {
		spec, ok := services[name]
		if !ok {
			return nil, fmt.Errorf("no service %q in .babysit/qa.yaml (%s)", name, strings.Join(known, ", "))
		}
		if spec.Dir, err = physicalDir(spec.Dir); err != nil {
			return nil, err
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

func dirChanged(top, dir string) bool {
	return gitOutIn(top, "status", "--porcelain", "--", dir) != ""
}

func physicalDir(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if abs, err = filepath.EvalSymlinks(abs); err != nil {
		return "", err
	}
	if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
		return "", fmt.Errorf("%s is not a directory", dir)
	}
	return abs, nil
}

func cutRunes(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// checkTree identifies the content a check in dir sees: every tracked and
// untracked file of its checkout. Empty means a result cannot be reused: no
// git, or a submodule with edits, whose content the parent's index leaves out.
func checkTree(dir string) string {
	top := gitOutIn(dir, "rev-parse", "--show-toplevel")
	if top == "" {
		return ""
	}
	if fileExists(filepath.Join(top, ".gitmodules")) {
		status, err := gitPlumb(top, nil, "status", "--porcelain=v2", "--ignore-submodules=none")
		if err != nil {
			return ""
		}
		for _, line := range strings.Split(status, "\n") {
			// "1 .M S.MU …": the third field of a submodule starts with S and
			// holds M (edited files) or U (untracked files).
			if f := strings.Fields(line); len(f) > 2 && len(f[2]) == 4 && f[2][0] == 'S' && strings.ContainsAny(f[2][2:], "MU") {
				return ""
			}
		}
	}
	digest, err := contentDigest(top)
	if err != nil {
		return ""
	}
	return digest
}

const checkIndexPrefix = "tree-"

// contentDigest hashes the mode, path and content of every tracked and
// untracked file of the checkout at top, .gitignore honored. An index of its
// own under checksHome remembers what each file hashed to, so git reads only
// files whose stat changed. --info-only hashes without storing: nothing is
// written into the repository. The digest is no tree object; what needs one
// calls worktreeTree.
func contentDigest(top string) (string, error) {
	sum := sha256.Sum256([]byte(top))
	key := checkIndexPrefix + hex.EncodeToString(sum[:8])
	// One at a time per checkout: a second caller waits, then finds it hashed.
	unlock, err := lockCheckKey(key)
	if err != nil {
		return "", err
	}
	defer unlock()
	index := filepath.Join(checkKeyDir(key), "index")
	os.Remove(index + ".lock") // left by a killed run; ours is the only one now

	git := func(env []string, stdin string, args ...string) ([]string, error) {
		// The first two keep the private index one plain file. Without the LFS
		// filter an untracked large file is not copied into .git/lfs.
		c := exec.Command("git", append([]string{"-c", "core.splitIndex=false", "-c", "core.fsmonitor=false",
			"-c", "filter.lfs.process=", "-c", "filter.lfs.clean=", "-c", "filter.lfs.required=false"}, args...)...)
		c.Dir = top
		c.Env = append(os.Environ(), env...)
		c.Stdin = strings.NewReader(stdin)
		out, err := c.Output()
		if err != nil {
			return nil, fmt.Errorf("git %s: %w", args[0], err)
		}
		return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }), nil
	}

	// The repository's own index says which files count.
	listed, err := git(nil, "", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return "", err
	}
	deleted, err := git(nil, "", "diff-files", "-z", "--name-only", "--diff-filter=D")
	if err != nil {
		return "", err
	}
	present := make(map[string]bool, len(listed))
	for _, path := range listed {
		present[strings.TrimSuffix(path, "/")] = true // a nested repository ends in /
	}
	for _, path := range deleted {
		delete(present, path)
	}
	var paths strings.Builder
	for path := range present {
		paths.WriteString(path + "\x00")
	}
	private := []string{"GIT_INDEX_FILE=" + index}
	if _, err := git(private, paths.String(), "update-index", "-z", "--add", "--remove", "--replace", "--info-only", "--stdin"); err != nil {
		os.Remove(index) // it may be the unreadable part; the next call starts over
		return "", err
	}
	entries, err := git(private, "", "ls-files", "-z", "--stage")
	if err != nil {
		return "", err
	}
	digest := sha256.New()
	for _, entry := range entries {
		// The index may still hold files that are gone or ignored by now.
		if _, path, _ := strings.Cut(entry, "\t"); present[path] {
			digest.Write([]byte(entry + "\x00"))
		}
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

// ─── queue ───────────────────────────────────────────────────────────────────

// checkSlots bounds how many checks run at once: a main lane for suites and
// builds, and a quick lane so that a check known to take seconds never waits
// behind a ten-minute one.
func checkSlots(cpus int) (main, quick int, err error) {
	main, quick = max(1, cpus/4), max(1, cpus/4)
	value, ok := config.Get("check_slots")
	if value = strings.TrimSpace(value); !ok || value == "" || value == "auto" {
		return main, quick, nil
	}
	n, convErr := strconv.Atoi(value)
	if convErr != nil || n <= 0 {
		return 0, 0, fmt.Errorf("config check_slots needs 'auto' or a positive integer, got %q", value)
	}
	return n, quick, nil
}

// requestCheck returns a finished job when this content already passed, the
// job that will answer the request when one is on its way, or a new one.
func requestCheck(spec checkSpec, fresh bool, timeout time.Duration) (checkJob, error) {
	sum := sha256.Sum256([]byte(spec.Dir + "\x00" + spec.Command))
	key := hex.EncodeToString(sum[:8])
	if err := os.MkdirAll(checkKeyDir(key), 0o755); err != nil {
		return checkJob{}, err
	}
	unlock, err := lockCheckKey(key)
	if err != nil {
		return checkJob{}, err
	}
	defer unlock()

	tree := checkTree(spec.Dir)
	last, hasPass := lastCheckPass(key)
	if !fresh && hasPass && reusablePass(last, tree) {
		job := newCheckJob(spec, key, fresh, timeout)
		return job, finishReused(job, last)
	}
	if id, err := os.ReadFile(filepath.Join(checkKeyDir(key), "current")); err == nil {
		// A job still in the queue reads the files when it starts, after this
		// request; one already running answers only for the same content.
		if job, err := readCheckJob(string(id)); err == nil && checkAlive(job.ID) && !fileExists(checkResultPath(checkJobDir(job.ID))) &&
			(job.Started.IsZero() || (tree != "" && job.Tree == tree)) {
			return job, nil
		}
	}
	job := newCheckJob(spec, key, fresh, timeout)
	if hasPass && last.Seconds <= checkQuickSeconds {
		job.Lane = "quick"
	}
	if _, _, err := checkSlots(runtime.NumCPU()); err != nil {
		return job, err
	}
	if err := writeCheckJSON(filepath.Join(checkJobDir(job.ID), "job.json"), job); err != nil {
		return job, err
	}
	if err := startCheckWorker(job.ID); err != nil {
		return job, err
	}
	return job, os.WriteFile(filepath.Join(checkKeyDir(key), "current"), []byte(job.ID), 0o644)
}

func newCheckJob(spec checkSpec, key string, fresh bool, timeout time.Duration) checkJob {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return checkJob{
		ID: "ck-" + hex.EncodeToString(b), Key: key, Name: spec.Name, Dir: spec.Dir, Command: spec.Command,
		Fresh: fresh, Timeout: timeout.Seconds(), Lane: "main", Created: time.Now(),
	}
}

func reusablePass(last checkResult, tree string) bool {
	return tree != "" && last.Tree == tree && time.Since(last.Finished) < checkReuseFor && fileExists(last.Log)
}

func finishReused(job checkJob, last checkResult) error {
	last.Reused = true
	if err := writeCheckJSON(filepath.Join(checkJobDir(job.ID), "job.json"), job); err != nil {
		return err
	}
	return writeCheckJSON(checkResultPath(checkJobDir(job.ID)), last)
}

func lastCheckPass(key string) (checkResult, bool) {
	var r checkResult
	return r, readCheckJSON(filepath.Join(checkKeyDir(key), "pass.json"), &r) == nil
}

func readCheckJob(id string) (checkJob, error) {
	var job checkJob
	if !idRe.MatchString(id) {
		return job, fmt.Errorf("%q is not a run id", id)
	}
	return job, readCheckJSON(filepath.Join(checkJobDir(id), "job.json"), &job)
}

func readCheckJSON(path string, v any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

func writeCheckJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(append(raw, '\n'))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

func pruneCheckJobs(now time.Time) {
	entries, _ := os.ReadDir(filepath.Join(checksHome(), "jobs"))
	for _, e := range entries {
		fi, err := e.Info()
		if err != nil || now.Sub(fi.ModTime()) < checkKeepJobs || checkAlive(e.Name()) {
			continue
		}
		os.RemoveAll(checkJobDir(e.Name()))
	}
	// Every use of a checkout's index touches its directory.
	keys, _ := filepath.Glob(checkKeyDir(checkIndexPrefix + "*"))
	for _, dir := range keys {
		if fi, err := os.Stat(dir); err == nil && now.Sub(fi.ModTime()) >= checkKeepJobs {
			os.RemoveAll(dir)
		}
	}
}

// ─── waiting and reporting ───────────────────────────────────────────────────

func unfinishedChecks(jobs []checkJob) []string {
	var ids []string
	for _, job := range jobs {
		if !fileExists(checkResultPath(checkJobDir(job.ID))) {
			ids = append(ids, job.ID)
		}
	}
	return ids
}

// awaitChecks returns one result per job; nil means still going after wait.
func awaitChecks(jobs []checkJob, wait time.Duration) []*checkResult {
	deadline := time.Now().Add(wait)
	results := make([]*checkResult, len(jobs))
	for {
		open := false
		for i, job := range jobs {
			if results[i] != nil {
				continue
			}
			// Liveness first: a worker writes its result before it lets go.
			alive := checkAlive(job.ID)
			var r checkResult
			if readCheckJSON(checkResultPath(checkJobDir(job.ID)), &r) == nil {
				results[i] = &r
			} else if !alive {
				results[i] = &checkResult{State: "lost", Exit: -1, Log: filepath.Join(checkJobDir(job.ID), "log")}
			} else {
				open = true
			}
		}
		if !open || !time.Now().Before(deadline) {
			return results
		}
		time.Sleep(checkPoll)
	}
}

func reportChecks(jobs []checkJob, results []*checkResult, asJSON bool) (int, error) {
	type row struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		*checkResult
	}
	type evidence struct {
		Argv []string `json:"argv"`
		CWD  string   `json:"cwd"`
		Exit int      `json:"exit_code"`
		Log  string   `json:"log_path"`
	}
	var rows []row
	var running []string
	done := []evidence{}
	code := 0
	for i, job := range jobs {
		r := results[i]
		if r == nil {
			running = append(running, job.ID)
			rows = append(rows, row{job.ID, job.Name, &checkResult{State: "running"}})
			if !asJSON {
				fmt.Printf("RUNNING  %s  %s\n", job.Name, checkProgress(job.ID))
			}
			continue
		}
		rows = append(rows, row{job.ID, job.Name, r})
		if r.State != "pass" {
			code = 1
		}
		if r.State == "pass" || r.State == "fail" {
			done = append(done, evidence{[]string{"sh", "-c", job.Command}, job.Dir, r.Exit, r.Log})
		}
		if !asJSON {
			printCheckResult(job, *r)
		}
	}
	path := ""
	if len(done) > 0 {
		path = filepath.Join(checkJobDir(jobs[0].ID), "results-"+strconv.FormatInt(time.Now().UnixNano(), 36)+".json")
		if err := writeCheckJSON(path, map[string]any{"checks": done, "unresolved_findings": []any{}, "limitations": []any{}}); err != nil {
			return 1, err
		}
	}
	if code == 0 && len(running) > 0 {
		code = 3
	}
	if asJSON {
		raw, err := json.MarshalIndent(map[string]any{"checks": rows, "results": path, "running": running}, "", "  ")
		if err != nil {
			return 1, err
		}
		fmt.Println(string(raw))
		return code, nil
	}
	if path != "" {
		fmt.Printf("RESULTS=%s\n", path)
	}
	if len(running) > 0 {
		fmt.Printf("still running; continue with: bbs check wait %s\n", strings.Join(running, " "))
	}
	return code, nil
}

func printCheckResult(job checkJob, r checkResult) {
	took := time.Duration(r.Seconds * float64(time.Second)).Round(100 * time.Millisecond)
	switch r.State {
	case "pass":
		note := took.String()
		if r.Reused {
			note = fmt.Sprintf("reused, passed %s ago on this content", time.Since(r.Finished).Round(time.Second))
		}
		if r.Moved {
			note += "; files changed while it ran"
		}
		fmt.Printf("PASS  %s  %s\n", job.Name, note)
		return
	case "lost":
		fmt.Printf("LOST  %s  its runner died; run it again\n", job.Name)
	default:
		note := fmt.Sprintf("exit %d, %s", r.Exit, took)
		if r.Moved {
			note += "; files changed while it ran"
		}
		fmt.Printf("%s  %s  %s\n", strings.ToUpper(r.State), job.Name, note)
	}
	fmt.Printf("  log: %s\n", r.Log)
	for _, line := range checkLogTail(r.Log, checkTailLines) {
		fmt.Println("  | " + line)
	}
}

func checkLogTail(path string, n int) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	// Enough for n lines of any useful width; a log can be hundreds of MB.
	const window = 256 << 10
	if fi, err := f.Stat(); err == nil && fi.Size() > window {
		_, _ = f.Seek(-window, 2)
	}
	var lines []string
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 0, 64<<10), window+1)
	for s.Scan() {
		if line := strings.TrimRight(s.Text(), " \r\t"); line != "" {
			if r := []rune(line); len(r) > checkTailWidth {
				line = string(r[:checkTailWidth]) + "…"
			}
			lines = append(lines, line)
		}
	}
	return lines[max(0, len(lines)-n):]
}

func checkProgress(id string) string {
	job, err := readCheckJob(id)
	if err != nil {
		return ""
	}
	if job.Started.IsZero() {
		return "in the queue for " + time.Since(job.Created).Round(time.Second).String()
	}
	return "running for " + time.Since(job.Started).Round(time.Second).String()
}

func printCheckStatus() error {
	main, quick, err := checkSlots(runtime.NumCPU())
	if err != nil {
		return err
	}
	fmt.Printf("slots: %d for suites, %d for checks under %ds\n", main, quick, checkQuickSeconds)
	entries, _ := os.ReadDir(filepath.Join(checksHome(), "jobs"))
	for _, e := range entries {
		if fileExists(checkResultPath(checkJobDir(e.Name()))) || !checkAlive(e.Name()) {
			continue
		}
		if job, err := readCheckJob(e.Name()); err == nil {
			fmt.Printf("%s  %s  %s  %s  (%s)\n", job.ID, job.Lane, checkProgress(job.ID), job.Name, job.Dir)
		}
	}
	return nil
}
