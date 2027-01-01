package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/2found/2build/internal/config"
	"github.com/2found/2build/internal/delivery"
)

// Read before any test changes folder.
var fakeGH, _ = filepath.Abs("../../tests/fixtures/fake-gh")

const shopURL = "https://github.com/acme/shop.git"

// onFakeGitHub gives repo an origin that is a bare repository beside a fake
// `gh`, with the branches named pushed to it, and returns its folder.
func onFakeGitHub(t *testing.T, repo string, branches ...string) string {
	t.Helper()
	home := t.TempDir()
	bare := filepath.Join(home, "origin.git")
	runGit(t, "", "init", "-q", "--bare", "-b", "main", bare)
	runGit(t, repo, "config", "url."+bare+".insteadOf", shopURL)
	runGit(t, repo, "remote", "add", "origin", shopURL)
	runGit(t, repo, append([]string{"push", "-q", "origin"}, branches...)...)
	runGit(t, repo, "remote", "set-head", "origin", "main")
	if _, err := os.Stat(filepath.Join(fakeGH, "gh")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", fakeGH+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_GH", home)
	poll, grace := pullPoll, pullGrace
	pullPoll, pullGrace = time.Millisecond, 0
	t.Cleanup(func() { pullPoll, pullGrace = poll, grace })
	return home
}

// stubChecks records the checks a landing runs; one named "false" fails.
func stubChecks(t *testing.T) *[]string {
	t.Helper()
	var ran []string
	saved := runLandChecks
	runLandChecks = func(dir string, checks []string) error {
		for _, c := range checks {
			ran = append(ran, c)
			if c == "false" {
				return errors.New("check failed: " + c)
			}
		}
		return nil
	}
	t.Cleanup(func() { runLandChecks = saved })
	return &ran
}

func releaseDoc(block string) string { return "---\ndelivery: " + block + "\n---\n# Release\n" }

func deliveryRepo(t *testing.T, block string) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("BABYSIT_HOME", home)
	t.Setenv("BABYSIT_STATE_DIR", home)
	t.Setenv("BBS_BASE_BRANCH", "")
	t.Setenv("SOOT_FACTORY_JOB", "")
	repo := copyRepo(t, "a.txt", "one\n")
	if block != "" {
		commitFile(t, repo, delivery.File, releaseDoc(block), "how work lands")
	}
	return repo
}

func commitFile(t *testing.T, dir, file, body, msg string) {
	t.Helper()
	mustWrite(t, filepath.Join(dir, file), body)
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-qm", msg)
}

func rulesAt(t *testing.T, dir string) string {
	t.Helper()
	var out bytes.Buffer
	payload, _ := json.Marshal(map[string]string{"session_id": "s", "hook_event_name": "SessionStart", "cwd": dir})
	injectSessionRules(payload, &out)
	var got struct {
		HookSpecificOutput struct{ AdditionalContext string }
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got.HookSpecificOutput.AdditionalContext
}

func wantAll(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(text, w) {
			t.Errorf("does not say %q:\n%s", w, text)
		}
	}
}

func TestSessionStartSaysHowWorkLands(t *testing.T) {
	plain := strings.TrimSpace(sessionRules)
	if got := rulesAt(t, deliveryRepo(t, "")); got != plain {
		t.Fatalf("a repository without a block got more than the rules:\n%s", got)
	}
	if got := rulesAt(t, t.TempDir()); got != plain {
		t.Fatalf("a folder outside git got more than the rules:\n%s", got)
	}

	repo := deliveryRepo(t, "{flow: develop, check: [make lint, make test], release: {when: weekly, on: mon, at: '09:30'}}")
	runGit(t, repo, "branch", "develop")
	onFakeGitHub(t, repo, "main", "develop")
	got := rulesAt(t, repo)
	wantAll(t, got, plain, "Start from origin/develop", "branch of your own", "Never commit on develop or main", "Push the branch with your first commit",
		"`bbs delivery land` opens the pull request into develop and merges it", "`make lint`, `make test`", "on mon at 09:30, built by CI", "owner's yes")
	if extra := len(got) - len(plain); extra > 1300 {
		t.Errorf("the lines are %d bytes; every session pays for them", extra)
	}
	t.Setenv("SOOT_FACTORY_JOB", "/x")
	if got := rulesAt(t, repo); got != plain {
		t.Error("a factory job was told to land its own work")
	}
	t.Setenv("SOOT_FACTORY_JOB", "")

	repo = deliveryRepo(t, "{flow: review}")
	onFakeGitHub(t, repo, "main")
	wantAll(t, rulesAt(t, repo), "Never commit on main.", "leaves it to a person to merge: never merge it yourself", "at most once a day")

	// No GitHub: work lands here, and nobody is told to open a pull request.
	got = rulesAt(t, deliveryRepo(t, "{flow: trunk, land: ask, check: [make]}"))
	wantAll(t, got, "Start from main", "merged into main on this machine, with no pull request, once a person said yes", "Run first: `make`.")
	if strings.Contains(got, "delivery land") {
		t.Error("offered a pull request without GitHub")
	}

	got = rulesAt(t, deliveryRepo(t, "{flow: trunk, lnad: ask}"))
	wantAll(t, got, "RELEASE.md of main: delivery.lnad is not a known setting", "land and release nothing")
	if n := strings.Count(strings.TrimPrefix(got, plain), "\n"); n != 2 {
		t.Errorf("an invalid block takes %d lines, want one", n-1)
	}
}

func TestBaseBranchOrder(t *testing.T) {
	repo := deliveryRepo(t, "")
	want := func(why, base string) {
		t.Helper()
		if got := baseBranchIn(repo); got != base {
			t.Errorf("%s: base %s, want %s", why, got, base)
		}
	}
	want("nothing", "main")
	mustWrite(t, config.Path(), "base_branch: trunk\n")
	want("config", "trunk")
	commitFile(t, repo, delivery.File, releaseDoc("{check: [make]}"), "a block that names no branch")
	want("config still, under a block without flow", "trunk")
	commitFile(t, repo, delivery.File, releaseDoc("{flow: develop, base: next}"), "block")
	want("the repository's own word", "next")
	mustWrite(t, filepath.Join(repo, delivery.File), releaseDoc("{flow: trunk, base: other}"))
	want("an edit that is not committed", "next")
	t.Setenv("BBS_BASE_BRANCH", "mine")
	want("a person", "mine")
	t.Setenv("BBS_BASE_BRANCH", "main")
	if d := deliveryIn(repo); d.Use.Land != delivery.LandAsk || d.Use.Production != "main" {
		t.Errorf("base moved onto the live branch still merges by itself: %+v", d.Use)
	}
	t.Setenv("BBS_BASE_BRANCH", "")
	commitFile(t, repo, delivery.File, releaseDoc("{flow: develop, bsae: x}"), "typo")
	said := captureStderr(t, func() { want("an invalid block", "trunk") })
	wantAll(t, said, "delivery.bsae is not a known setting")
}

func TestGitHubRemotes(t *testing.T) {
	repo := copyRepo(t, "a.txt", "one\n")
	runGit(t, repo, "remote", "add", "origin", "x")
	for url, want := range map[string]bool{
		"https://github.com/a/b.git": true, "https://github.com/a/b": true, "git@github.com:a/b.git": true, "ssh://git@github.com/a/b.git": true,
		"https://me@github.com/a/b/": true, "https://gitlab.com/a/b.git": false, "https://github.com.evil.io/a/b": false, "/srv/github.com/a/b": false, "https://github.com/a": false,
	} {
		runGit(t, repo, "remote", "set-url", "origin", url)
		if onGitHub(repo) != want {
			t.Errorf("%s: want %v", url, want)
		}
	}
}

func delivering(t *testing.T, repo string, args ...string) (int, string, error) {
	t.Helper()
	t.Chdir(repo)
	var code int
	var err error
	out := captureStdout(t, func() { code, err = runDelivery(args) })
	return code, out, err
}

func TestDeliveryShowCheckInit(t *testing.T) {
	repo := deliveryRepo(t, "")
	code, out, err := delivering(t, repo, "show")
	if code != 0 || err != nil {
		t.Fatal(code, err)
	}
	wantAll(t, out, "no delivery block in RELEASE.md; base main (default)")

	mustMkdirAll(t, filepath.Join(repo, ".github", "workflows"))
	mustWrite(t, filepath.Join(repo, ".github", "workflows", "release.yml"), "on:\n  push:\n    tags: ['v*']\n")
	mustWrite(t, filepath.Join(repo, delivery.File), "# How we ship\n\nBy hand.\n")
	runGit(t, repo, "tag", "app-1.2.0")
	if code, out, err = delivering(t, repo, "init", "--check", "make test", "--check=make lint"); code != 0 {
		t.Fatal(err)
	}
	wantAll(t, out, "flow: trunk", "it counts once it is committed on main")
	b, _ := os.ReadFile(filepath.Join(repo, delivery.File))
	wantAll(t, string(b), "flow: trunk", "base: main", "by: ci", "when: manual", "tag: app-", "- make test\n    - make lint", "\n---\n\n# How we ship\n\nBy hand.\n")

	// Written is not in force.
	if _, out, _ = delivering(t, repo, "show"); !strings.Contains(out, "counts once it is on main") {
		t.Errorf("show does not say the new block is not in force:\n%s", out)
	}
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-qm", "block")
	_, out, _ = delivering(t, repo, "show", "--json")
	var got struct {
		Found    bool              `json:"found"`
		Base     string            `json:"base"`
		From     string            `json:"base_from"`
		Pull     bool              `json:"pull_request"`
		Source   map[string]string `json:"source"`
		Settings delivery.Settings `json:"settings"`
		Notes    []string          `json:"notes"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if !got.Found || got.Base != "main" || got.From != "RELEASE.md" || got.Pull || got.Source["ref"] != "refs/heads/main" || got.Settings.Land != "auto" || len(got.Notes) != 1 {
		t.Errorf("show --json: %+v", got)
	}

	if code, _, _ = delivering(t, repo, "init"); code != 0 {
		t.Error("init over a block without flags failed")
	}
	if code, _, err = delivering(t, repo, "init", "--land", "pr"); code != 2 || err == nil {
		t.Errorf("init wrote a bad value: %d %v", code, err)
	}
	if code, _, err = delivering(t, repo, "init", "--flow", "develop", "--base", "develop"); code != 0 {
		t.Error(err)
	}
	if code, _, _ = delivering(t, repo, "check"); code != 0 {
		t.Error("check refused what init wrote")
	}
	mustWrite(t, filepath.Join(repo, delivery.File), releaseDoc("{flow: nope}"))
	if code, _, err = delivering(t, repo, "check"); code != 1 || !strings.Contains(err.Error(), "delivery.flow") {
		t.Errorf("check: %d %v", code, err)
	}
	for _, args := range [][]string{{"lnad"}, {"show", "--nope"}, {"show", "x"}, {"init", "--flow"}, {"land", "--wait", "soon"}} {
		if code, _, _ := delivering(t, repo, args...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}

func TestDeliveryInitOnTwoBranches(t *testing.T) {
	repo := deliveryRepo(t, "")
	runGit(t, repo, "branch", "develop")
	if code, _, err := delivering(t, repo, "init"); code != 0 {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(repo, delivery.File))
	wantAll(t, string(b), "flow: develop", "base: develop", "production: main", "by: local", "# Release")
}

// landRepo has a repository on the fake GitHub and a feature branch with one
// commit, checked out.
func landRepo(t *testing.T, block string) (repo, home string) {
	t.Helper()
	repo = deliveryRepo(t, block)
	home = onFakeGitHub(t, repo, "main")
	runGit(t, repo, "switch", "-qc", "feat/x")
	commitFile(t, repo, "x.txt", "x\n", "feat: x")
	return repo, home
}

func onOrigin(t *testing.T, home, what string) string {
	t.Helper()
	return gitOutIn(filepath.Join(home, "origin.git"), "log", "-1", "--format="+what, "main")
}

// advance puts a commit on GitHub's main from elsewhere.
func advance(t *testing.T, home, file, body string) {
	t.Helper()
	other := filepath.Join(t.TempDir(), "other")
	runGit(t, "", "clone", "-q", filepath.Join(home, "origin.git"), other)
	runGit(t, other, "config", "user.email", "o@example.com")
	runGit(t, other, "config", "user.name", "Other")
	commitFile(t, other, file, body, "other work")
	runGit(t, other, "push", "-q", "origin", "main")
}

func TestLandMergesThroughAPullRequest(t *testing.T) {
	repo, home := landRepo(t, "{flow: trunk, check: [make a, make b]}")
	ran := stubChecks(t)
	advance(t, home, "other.txt", "other\n")
	// The branch's own edit of the settings is not what it is checked by.
	commitFile(t, repo, delivery.File, releaseDoc("{flow: trunk, check: []}"), "loosen\n\nCo-Authored-By: A <a@example.com>")
	code, out, err := delivering(t, repo, "land", "--title", "feat: x and y")
	if code != 0 || err != nil {
		t.Fatalf("%d %v\n%s", code, err, out)
	}
	wantAll(t, out, "PR=https://github.com/acme/shop/pull/1", "LANDED=")
	if strings.Join(*ran, ",") != "make a,make b" {
		t.Errorf("ran %v", *ran)
	}
	if got := onOrigin(t, home, "%s|%an"); got != "feat: x and y (#1)|GitHub" {
		t.Errorf("base got %q", got)
	}
	wantAll(t, onOrigin(t, home, "%B"), "- feat: x\n- loosen", "Co-Authored-By: A <a@example.com>")
	if files := gitOutIn(filepath.Join(home, "origin.git"), "ls-tree", "--name-only", "main"); !strings.Contains(files, "other.txt") || !strings.Contains(files, "x.txt") {
		t.Errorf("base lost work: %s", files)
	}
	if gitOutIn(repo, "rev-parse", "main") != gitOutIn(repo, "rev-parse", "origin/main") {
		t.Error("the local base did not follow")
	}
	// Running it again neither opens nor merges anything.
	code, out, err = delivering(t, repo, "land")
	if code != 0 || err != nil || !strings.Contains(out, "has all of it already") {
		t.Errorf("second land: %d %v %s", code, err, out)
	}
	b, _ := os.ReadFile(filepath.Join(home, "calls"))
	if n := strings.Count(string(b), "pr create"); n != 1 {
		t.Errorf("%d pull requests opened", n)
	}
}

func TestLandRemovesTheWorktreeOnceMerged(t *testing.T) {
	repo, home := landRepo(t, "{flow: trunk, check: [make test]}")
	stubChecks(t)
	runGit(t, repo, "switch", "-q", "main")
	mustWrite(t, filepath.Join(repo, ".git", "info", "exclude"), "built.log\n")
	land := func(name string) (dir, out string) {
		t.Helper()
		dir = filepath.Join(t.TempDir(), name)
		runGit(t, repo, "worktree", "add", "-q", "-b", name, dir, "origin/main")
		commitFile(t, dir, name+".txt", "x\n", "add "+name)
		mustWrite(t, filepath.Join(dir, "built.log"), "x")
		code, out, err := delivering(t, dir, "land")
		if code != 0 || err != nil {
			t.Fatalf("exit %d, %v:\n%s", code, err, out)
		}
		return dir, out
	}
	dir, out := land("done")
	wantAll(t, out, "LANDED=", "REMOVED=")
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("the merged worktree is still there")
	}
	onGitHub := func(branch string) bool {
		return gitOKIn(filepath.Join(home, "origin.git"), "rev-parse", "-q", "--verify", "refs/heads/"+branch)
	}
	if gitOKIn(repo, "rev-parse", "-q", "--verify", "refs/heads/done") || onGitHub("done") {
		t.Error("its branch is still there")
	}

	// What was written while it landed is nowhere else.
	saved := runLandChecks
	runLandChecks = func(dir string, _ []string) error {
		mustWrite(t, filepath.Join(dir, "late.txt"), "x")
		return nil
	}
	defer func() { runLandChecks = saved }()
	dir, out = land("late")
	wantAll(t, out, "LANDED=", "KEPT=")
	if _, err := os.Stat(filepath.Join(dir, "late.txt")); err != nil {
		t.Error("a file in no commit was lost")
	}

	// Another pull request goes into the branch: GitHub would close it.
	runLandChecks = func(string, []string) error {
		mustWrite(t, filepath.Join(home, "pulls.json"), `[{"number":9,"url":"u9","state":"OPEN","baseRefName":"stacked","branch":"main","title":"t","body":""}]`)
		return nil
	}
	_, out = land("stacked")
	wantAll(t, out, "LANDED=", "KEPT=stacked on GitHub", "REMOVED=")
	if !onGitHub("stacked") {
		t.Error("a branch another pull request goes into was deleted")
	}

	// Somebody pushed to it after the merge.
	l := &pullLanding{dir: repo, branch: "stacked"}
	mustWrite(t, filepath.Join(home, "pulls.json"), "[]")
	if out := captureStdout(t, func() { l.dropPushed(gitOutIn(repo, "rev-parse", "main~1")) }); !strings.Contains(out, "KEPT=") || !onGitHub("stacked") {
		t.Errorf("a branch that moved on was deleted: %s", out)
	}
}

func TestLandLeavesItToAPerson(t *testing.T) {
	for _, block := range []string{"{flow: review}", "{flow: trunk, land: ask}"} {
		repo, home := landRepo(t, block)
		stubChecks(t)
		for range 2 {
			code, out, err := delivering(t, repo, "land")
			if code != 0 || err != nil {
				t.Fatal(code, err)
			}
			wantAll(t, out, "PR=https://github.com/acme/shop/pull/1", "a person merges it")
		}
		if strings.HasPrefix(onOrigin(t, home, "%s"), "feat") {
			t.Errorf("%s: merged without a person", block)
		}
	}
}

func TestLandStops(t *testing.T) {
	review := func(field string) func(t *testing.T, repo, home string) {
		return func(t *testing.T, repo, home string) { mustWrite(t, filepath.Join(home, "view.json"), field) }
	}
	checks := func(list string) func(t *testing.T, repo, home string) {
		return func(t *testing.T, repo, home string) { mustWrite(t, filepath.Join(home, "checks.json"), list) }
	}
	for name, c := range map[string]struct {
		block string
		setup func(t *testing.T, repo, home string)
		code  int
		want  string
	}{
		"no block":                         {"", nil, 1, "has no delivery block"},
		"invalid block":                    {"{flow: trunk, x: 1}", nil, 1, "delivery.x is not a known setting"},
		"no pull request":                  {"{flow: trunk, pr: false}", nil, 1, "with no pull request"},
		"on the base branch":               {"{flow: trunk}", func(t *testing.T, repo, home string) { runGit(t, repo, "switch", "-q", "main") }, 1, "main only receives pull requests"},
		"not committed":                    {"{flow: trunk}", func(t *testing.T, repo, home string) { mustWrite(t, filepath.Join(repo, "y"), "y") }, 1, "commit or drop these first: y"},
		"a failing check":                  {"{flow: trunk, check: ['false']}", nil, 1, "check failed: false"},
		"red on GitHub":                    {"{flow: trunk}", checks(`[{"name":"test","status":"COMPLETED","conclusion":"FAILURE","detailsUrl":"u"}]`), 1, "checks did not pass on https://github.com/acme/shop/pull/1: test FAILURE (u)"},
		"cancelled":                        {"{flow: trunk}", checks(`[{"name":"test","status":"COMPLETED","conclusion":"CANCELLED"}]`), 1, "checks did not pass"},
		"changes requested":                {"{flow: trunk}", review(`{"reviewDecision":"CHANGES_REQUESTED"}`), 1, "a reviewer asked for changes"},
		"needs a review":                   {"{flow: trunk}", review(`{"reviewDecision":"REVIEW_REQUIRED","mergeStateStatus":"BLOCKED"}`), 1, "approving review"},
		"somebody else's head":             {"{flow: trunk}", review(`{"headRefOid":"0000000000000000000000000000000000000001"}`), 1, "somebody else pushed"},
		"still running":                    {"{flow: trunk}", checks(`[{"name":"test","status":"IN_PROGRESS"}]`), 3, "run this again"},
		"a required check that never came": {"{flow: trunk}", review(`{"mergeStateStatus":"BLOCKED"}`), 3, "run this again"},
		"a conflict":                       {"{flow: trunk}", func(t *testing.T, repo, home string) { advance(t, home, "x.txt", "theirs\n") }, 1, "main conflicts with this work in x.txt"},
	} {
		t.Run(name, func(t *testing.T) {
			repo, home := landRepo(t, c.block)
			stubChecks(t)
			if c.setup != nil {
				c.setup(t, repo, home)
			}
			before := onOrigin(t, home, "%H")
			code, out, err := delivering(t, repo, "land", "--wait", "40ms")
			if code != c.code || err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("%d %v\n%s\nwant %d %s", code, err, out, c.code, c.want)
			}
			if onOrigin(t, home, "%H") != before {
				t.Error("base moved")
			}
		})
	}
	t.Run("a factory job", func(t *testing.T) {
		repo, _ := landRepo(t, "{flow: trunk}")
		t.Setenv("SOOT_FACTORY_JOB", "/x")
		if code, _, err := delivering(t, repo, "land"); code != 1 || !strings.Contains(err.Error(), "lands the work itself") {
			t.Fatal(code, err)
		}
	})
	t.Run("a push by somebody else before ours", func(t *testing.T) {
		repo, home := landRepo(t, "{flow: trunk}")
		stubChecks(t)
		bare := filepath.Join(home, "origin.git")
		runGit(t, bare, "update-ref", "refs/heads/feat/x", gitOutIn(bare, "commit-tree", "main^{tree}", "-p", "main", "-m", "theirs"))
		if code, _, err := delivering(t, repo, "land"); code != 1 || !strings.Contains(err.Error(), "somebody else pushed to feat/x") {
			t.Fatal(code, err)
		}
	})
}

// A conflict is resolved in place, committed and landed; CI that GitHub never
// started leaves the word to the repository's own checks.
func TestLandAfterAConflictAndWithoutCI(t *testing.T) {
	repo, home := landRepo(t, "{flow: trunk, check: [make]}")
	ran := stubChecks(t)
	advance(t, home, "x.txt", "theirs\n")
	if code, _, _ := delivering(t, repo, "land"); code != 1 {
		t.Fatal("no conflict")
	}
	if code, _, err := delivering(t, repo, "land"); code != 1 || !strings.Contains(err.Error(), "commit or drop these first") {
		t.Fatal("landed a merge in progress", err)
	}
	mustWrite(t, filepath.Join(repo, "x.txt"), "theirs\nx\n")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-q", "--no-edit")
	mustWrite(t, filepath.Join(home, "checks.json"), `[{"name":"test","status":"COMPLETED","conclusion":"FAILURE","detailsUrl":"https://github.com/acme/shop/actions/runs/1/job/2"}]`)
	code, out, err := delivering(t, repo, "land")
	if code != 0 || err != nil {
		t.Fatal(code, err)
	}
	wantAll(t, out, "CI did not run (The job was not started")
	if len(*ran) != 1 {
		t.Errorf("ran %v", *ran)
	}
	if got := gitOutIn(filepath.Join(home, "origin.git"), "show", "main:x.txt"); got != "theirs\nx" {
		t.Errorf("base has %q", got)
	}
}

// Checks that may still come are waited for; where no workflow is on, none will.
func TestLandWaitsForNoCheckWhereNoWorkflowIsOn(t *testing.T) {
	repo, home := landRepo(t, "{flow: trunk, check: [make]}")
	stubChecks(t)
	pullGrace = time.Hour
	mustWrite(t, filepath.Join(home, "checks.json"), "[]")
	if code, _, _ := delivering(t, repo, "land", "--wait", "50ms"); code != 3 {
		t.Fatalf("exit %d with a workflow on and no check yet, want 3", code)
	}
	mustWrite(t, filepath.Join(home, "workflows.json"), "0")
	code, out, err := delivering(t, repo, "land", "--wait", "5s")
	if code != 0 || err != nil {
		t.Fatal(code, err)
	}
	wantAll(t, out, "no workflow is on at GitHub", "LANDED=")
}

func TestRollupReadsTheNewestRun(t *testing.T) {
	s := rollup([]pullCheck{
		{Name: "a", Status: "COMPLETED", Conclusion: "FAILURE", StartedAt: "2027-01-01T00:00:00Z"},
		{Name: "a", Status: "COMPLETED", Conclusion: "SUCCESS", StartedAt: "2027-01-01T01:00:00Z"},
		{Name: "b", Status: "COMPLETED", Conclusion: "SKIPPED"}, {Context: "ci/x", State: "SUCCESS"},
	})
	if s.pending || len(s.failed) != 0 || s.passed != 3 {
		t.Errorf("%+v", s)
	}
	if s := rollup([]pullCheck{{Context: "ci/x", State: "PENDING"}, {Context: "ci/y", State: "ERROR"}}); !s.pending || len(s.failed) != 1 {
		t.Errorf("%+v", s)
	}
}

// A ticket's worktree starts from what GitHub has where work lands there, and
// an invalid block cuts nothing.
func TestHookGateCoversDeliveryLand(t *testing.T) {
	if got := classifyGateStage("bbs delivery land --title x"); got != "merge" {
		t.Errorf("stage %q", got)
	}
}
