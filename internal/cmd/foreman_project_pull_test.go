package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/2found/2build/internal/delivery"
	"github.com/2found/2build/internal/ticket"
)

// pullFixture is a built one-ticket phase in a repository on the fake GitHub
// whose main carries block.
func pullFixture(t *testing.T, block string) (st, child *ticket.Store, repo, home string) {
	t.Helper()
	st, child, repo = executionFixture(t)
	t.Setenv("BBS_BASE_BRANCH", "")
	t.Setenv("BABYSIT_STATE_DIR", t.TempDir())
	moveMain(t, repo, delivery.File, releaseDoc(block))
	return st, child, repo, onFakeGitHub(t, repo, "main")
}

func candidateOf(t *testing.T, st *ticket.Store) projectCandidate {
	t.Helper()
	var c projectCandidate
	if err := readProjectJSON(projectCandidatePath(st, "p1"), &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func land(t *testing.T, st *ticket.Store, kv map[string]string) (string, error) {
	t.Helper()
	if kv == nil {
		kv = map[string]string{}
	}
	kv["phase"] = "p1"
	var err error
	out := captureStdout(t, func() { err = projectLandCommand(st, kv) })
	return out, err
}

func passPhaseQA(t *testing.T, st *ticket.Store) {
	t.Helper()
	for _, kind := range []string{"integration", "product"} {
		finishExecutionEvidence(t, st, executionEvidence(t, st, kind), kind, false)
	}
	if problems := phaseQAProblems(t, st, "p1"); problems != nil {
		t.Fatal(problems)
	}
}

// The pull request opens first, phase QA runs on its commit, and only then is
// it merged: unverified work never reaches the base others share.
func TestPhaseLandsThroughAPullRequestAfterItsQA(t *testing.T) {
	st, child, repo, home := pullFixture(t, "{flow: trunk, check: [make]}")
	ran := stubChecks(t)
	integratePhase(t, st, "p1")
	// Base moves on GitHub before anything is proposed: composed again.
	advance(t, home, "hotfix.txt", "hotfix\n")
	before := onOrigin(t, home, "%H")
	out, err := land(t, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantAll(t, out, "REINTEGRATED=p1", "PR=https://github.com/acme/shop/pull/1", "phase QA on the phase commit")
	if onOrigin(t, home, "%H") != before {
		t.Fatal("merged before phase QA")
	}
	if got := nextFor(t, st, "p1"); got.Do != "verify" {
		t.Fatalf("next = %+v", got)
	}
	// Landing again changes nothing while QA has not passed.
	if _, err := land(t, st, nil); err != nil || len(*ran) != 1 {
		t.Fatalf("land again: %v, ran %v", err, *ran)
	}

	passPhaseQA(t, st)
	if got := nextFor(t, st, "p1"); got.Do != "land" {
		t.Fatalf("next = %+v", got)
	}
	composed := candidateOf(t, st).Repos[0]
	if out, err = land(t, st, nil); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	got := candidateOf(t, st)
	r := got.Repos[0]
	if got.LandedAt == "" || !r.Pull.Merged || r.Commit != onOrigin(t, home, "%H") || r.Whole != composed.Commit || r.PhaseBase != composed.BaseHead || r.BaseHead != before {
		t.Fatalf("candidate does not follow the merge: %+v %+v", r, r.Pull)
	}
	if !strings.HasPrefix(onOrigin(t, home, "%s"), "Tasks (phase p1) (#1)") || !strings.Contains(onOrigin(t, home, "%b"), "Phase p1 of parent: ready") {
		t.Errorf("base got %q", onOrigin(t, home, "%B"))
	}
	if gitOutIn(repo, "rev-parse", "main") != r.Commit {
		t.Error("local base did not follow")
	}
	if marks, _ := filepath.Glob(filepath.Join(gitOutIn(repo, "rev-parse", "--absolute-git-dir"), "bbs-landed", "*")); len(marks) != 0 {
		t.Error("a verified phase is marked as unverified")
	}
	if reasons := phaseReadiness(t, st, "land", "p1"); len(reasons) > 0 {
		t.Error(reasons)
	}

	// A fix after the merge is one more commit, through a pull request of its
	// own, and takes nothing of what others merged back out.
	advance(t, home, "later.txt", "later\n")
	m, err := ticket.ReadManifest(child.ManifestPath())
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(m.Repos[0].Worktree, "feature.txt"), "working journey\nfixed\n")
	c := integratePhase(t, st, "p1")
	if c.Repos[0].Pull.Branch != "phase/parent_p1-fix2" || c.Repos[0].Pull.Merged {
		t.Fatalf("fix pull = %+v", c.Repos[0].Pull)
	}
	if out, err = land(t, st, nil); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	wantAll(t, out, "pull/2")
	// Recorded evidence stands on a later commit, so the fix merged at once.
	for file, want := range map[string]string{"feature.txt": "working journey\nfixed", "hotfix.txt": "hotfix", "later.txt": "later"} {
		if got := gitOutIn(filepath.Join(home, "origin.git"), "show", "main:"+file); got != want {
			t.Errorf("%s = %q", file, got)
		}
	}
}

// A fix before the merge rebuilds the phase commit: it goes on top of what was
// pushed, with no force-push.
func TestPhaseFixUpdatesItsPullRequestWithoutForce(t *testing.T) {
	st, child, _, home := pullFixture(t, "{flow: trunk}")
	stubChecks(t)
	integrateAndLand(t, st, "p1")
	first := candidateOf(t, st).Repos[0].Pull.Head
	m, err := ticket.ReadManifest(child.ManifestPath())
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(m.Repos[0].Worktree, "feature.txt"), "working journey\nfixed\n")
	integratePhase(t, st, "p1")
	if got := phaseReadiness(t, st, "verify", "p1"); !hasReason(got, "not landed yet") {
		t.Errorf("QA may run on a commit no pull request has: %v", got)
	}
	if err := landPhase(t, st, "p1"); err != nil {
		t.Fatal(err)
	}
	bare := filepath.Join(home, "origin.git")
	r := candidateOf(t, st).Repos[0]
	if r.Pull.Number != 1 || !gitOKIn(bare, "merge-base", "--is-ancestor", first, "phase/parent_p1") || gitOutIn(bare, "show", "phase/parent_p1:feature.txt") != "working journey\nfixed" {
		t.Fatalf("pull = %+v", r.Pull)
	}
	passPhaseQA(t, st)
	if err := landPhase(t, st, "p1"); err != nil {
		t.Fatal(err)
	}
	if got := gitOutIn(bare, "show", "main:feature.txt"); got != "working journey\nfixed" {
		t.Errorf("base has %q", got)
	}
}

// A base that conflicts once QA passed is resolved in the phase worktree.
func TestPhasePullConflictIsResolvedInPlace(t *testing.T) {
	st, _, _, home := pullFixture(t, "{flow: trunk}")
	stubChecks(t)
	integrateAndLand(t, st, "p1")
	passPhaseQA(t, st)
	advance(t, home, "feature.txt", "theirs\n")
	_, err := land(t, st, nil)
	wt := candidateOf(t, st).Repos[0].Worktree
	if err == nil || !strings.Contains(err.Error(), "resolve it in "+wt) {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(wt, "feature.txt"), "theirs\nworking journey\n")
	runGit(t, wt, "add", ".")
	runGit(t, wt, "-c", "user.name=T", "-c", "user.email=t@example.com", "commit", "-q", "--no-edit")
	if _, err := land(t, st, nil); err != nil {
		t.Fatal(err)
	}
	if got := gitOutIn(filepath.Join(home, "origin.git"), "show", "main:feature.txt"); got != "theirs\nworking journey" {
		t.Errorf("base has %q", got)
	}
}

func TestPhaseWaitsForAPersonToMerge(t *testing.T) {
	st, _, _, home := pullFixture(t, "{flow: review}")
	stubChecks(t)
	integrateAndLand(t, st, "p1")
	passPhaseQA(t, st)
	before := onOrigin(t, home, "%H")
	out, err := land(t, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantAll(t, out, "a person merges https://github.com/acme/shop/pull/1")
	if onOrigin(t, home, "%H") != before {
		t.Fatal("merged without the person")
	}
	if got := nextFor(t, st, "p1"); got.Do != "wait" || got.Target != "human" {
		t.Fatalf("next = %+v", got)
	}
	if state, _, err := taskDonePhaseGate("ready"); err != nil || !strings.Contains(state, "waits for a person") {
		t.Errorf("the phase session cannot report: %q %v", state, err)
	}
	// The person merges it on GitHub.
	pr := candidateOf(t, st).Repos[0].Pull
	if _, err := gh(t.TempDir(), "pr", "merge", "1", "--squash", "--match-head-commit", pr.Head, "--subject", "s", "--body", "Phase p1 of parent: ready"); err != nil {
		t.Fatal(err)
	}
	if _, err := land(t, st, nil); err != nil {
		t.Fatal(err)
	}
	if c := candidateOf(t, st); c.LandedAt == "" || c.Repos[0].Commit != onOrigin(t, home, "%H") {
		t.Fatalf("%+v", c)
	}
}

// With a block and no pull request the phase lands on this machine, after the
// checks and, where it says so, a person's yes.
func TestPhaseLandsLocallyByTheBlock(t *testing.T) {
	st, _, repo := executionFixture(t)
	t.Setenv("BBS_BASE_BRANCH", "")
	t.Setenv("BABYSIT_STATE_DIR", t.TempDir())
	moveMain(t, repo, delivery.File, releaseDoc("{flow: review, pr: false, check: ['false']}"))
	ran := stubChecks(t)
	integratePhase(t, st, "p1")
	before := gitOutIn(repo, "rev-parse", "main")
	if _, err := land(t, st, nil); err == nil || !strings.Contains(err.Error(), "--approved") || len(*ran) != 0 {
		t.Fatal(err, *ran)
	}
	if _, err := land(t, st, map[string]string{"approved": "go ahead"}); err == nil || !strings.Contains(err.Error(), "check failed") {
		t.Fatal(err)
	}
	if gitOutIn(repo, "rev-parse", "main") != before {
		t.Fatal("landed past a failing check")
	}
	runLandChecks = func(string, []string) error { return nil }
	if _, err := land(t, st, map[string]string{"approved": "go ahead"}); err != nil {
		t.Fatal(err)
	}
	if gitOutIn(repo, "rev-parse", "main^") != before {
		t.Error("the phase is not one commit on base")
	}
}

func TestAnInvalidBlockLandsNothing(t *testing.T) {
	st, _, repo := executionFixture(t)
	t.Setenv("BBS_BASE_BRANCH", "")
	t.Setenv("BABYSIT_STATE_DIR", t.TempDir())
	moveMain(t, repo, delivery.File, releaseDoc("{flow: trunk, lnad: ask}"))
	var err error
	captureStdout(t, func() { err = projectIntegrateCommand(st, map[string]string{"phase": "p1"}) })
	if err == nil || !strings.Contains(err.Error(), "delivery.lnad is not a known setting") {
		t.Fatal(err)
	}
	if _, err := os.Stat(projectCandidatePath(st, "p1")); err == nil {
		t.Error("composed a phase over an invalid block")
	}
}
