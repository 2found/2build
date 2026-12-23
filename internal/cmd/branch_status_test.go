package cmd

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The merged status call must report exactly what the separate questions do.
func TestBranchStatusMatchesTheSeparateQuestions(t *testing.T) {
	repo := initSnapshotRepo(t)
	remote := filepath.Join(t.TempDir(), "remote.git")
	runGit(t, "", "clone", "-q", "--bare", repo, remote)
	runGit(t, repo, "remote", "add", "origin", remote)

	check := func(name string, wantDirty bool) {
		t.Helper()
		raw, err := gitOutputBytes(repo, "status", "--porcelain=v2", "--branch", "-z", "--untracked-files=all")
		if err != nil {
			t.Fatal(err)
		}
		head, branch, upstream, dirty := parseBranchStatus(string(raw))
		out, _ := exec.Command("git", "-C", repo, "rev-parse", "--abbrev-ref", "@{u}").Output()
		wantUp := strings.TrimSpace(string(out))
		if wantUp == "@{u}" {
			wantUp = ""
		}
		if head != gitOutIn(repo, "rev-parse", "HEAD") || branch != gitOutIn(repo, "branch", "--show-current") || upstream != wantUp || dirty != wantDirty {
			t.Fatalf("%s: head=%s branch=%q upstream=%q (want %q) dirty=%v", name, head, branch, upstream, wantUp, dirty)
		}
	}
	check("no upstream", false)
	runGit(t, repo, "push", "-q", "-u", "origin", "main")
	check("upstream", false)
	mustWrite(t, filepath.Join(repo, "new.txt"), "x")
	check("untracked file", true)
	runGit(t, repo, "add", "new.txt")
	runGit(t, repo, "commit", "-q", "-m", "ahead")
	check("ahead", false)
	runGit(t, repo, "update-ref", "-d", "refs/remotes/origin/main")
	check("upstream gone", false)
	runGit(t, repo, "switch", "-q", "--detach")
	check("detached", false)

	if head, _, _, _ := parseBranchStatus("# branch.oid (initial)\x00# branch.head main\x00"); head != "" {
		t.Fatalf("unborn branch reports head %q", head)
	}
}
