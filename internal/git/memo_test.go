package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mustGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t.test", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t.test")
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func ask(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := Run(dir, args...)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func newRepo(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mustGit(t, dir, "init", "-q", "-b", "main")
	mustGit(t, dir, "commit", "-q", "--allow-empty", "-m", "first")
	return dir
}

// gitCalls runs fn with a git on PATH that logs each start, and counts them.
func gitCalls(t *testing.T, fn func()) int {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	log := filepath.Join(bin, "log")
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\necho x >> '"+log+"'\nexec '"+real+"' \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	old := os.Getenv("PATH")
	os.Setenv("PATH", bin+string(os.PathListSeparator)+old)
	defer os.Setenv("PATH", old)
	fn()
	b, _ := os.ReadFile(log)
	return strings.Count(string(b), "x")
}

func TestFixedAnswersAreAskedOnce(t *testing.T) {
	repo := newRepo(t)
	sha := mustGit(t, repo, "rev-parse", "HEAD")
	n := gitCalls(t, func() {
		for i := 0; i < 5; i++ {
			if got := ask(t, repo, "rev-parse", "--show-toplevel"); got != repo {
				t.Fatalf("toplevel = %q, want %q", got, repo)
			}
			if _, err := Run(repo, "cat-file", "-e", sha+"^{commit}"); err != nil {
				t.Fatal(err)
			}
		}
	})
	if n != 2 {
		t.Fatalf("git started %d times for 2 distinct questions", n)
	}
}

// What a command itself moves is read fresh every time.
func TestMovingStateIsNeverRemembered(t *testing.T) {
	repo := newRepo(t)
	before := ask(t, repo, "rev-parse", "HEAD")
	if got := ask(t, repo, "branch", "--show-current"); got != "main" {
		t.Fatalf("branch = %q", got)
	}
	mustGit(t, repo, "switch", "-q", "-c", "feat/x")
	mustGit(t, repo, "commit", "-q", "--allow-empty", "-m", "second")
	if got := ask(t, repo, "branch", "--show-current"); got != "feat/x" {
		t.Fatalf("branch after switch = %q", got)
	}
	if ask(t, repo, "rev-parse", "HEAD") == before {
		t.Fatal("HEAD is stale after a commit")
	}
	if memoizable([]string{"cat-file", "-e", "main^{commit}"}) {
		t.Fatal("a named ref must not be remembered")
	}
}

// integrate removes a phase worktree and adds it again at the same path.
func TestWorktreeReplacedAtTheSamePath(t *testing.T) {
	repo := newRepo(t)
	other := newRepo(t)
	wt := filepath.Join(filepath.Dir(repo), "wt")
	mustGit(t, repo, "worktree", "add", "-q", "--detach", wt)
	if got := ask(t, wt, "rev-parse", "--path-format=absolute", "--git-common-dir"); got != filepath.Join(repo, ".git") {
		t.Fatalf("common dir = %q", got)
	}
	mustGit(t, repo, "worktree", "remove", "--force", wt)
	if got := ask(t, wt, "rev-parse", "--path-format=absolute", "--git-common-dir"); got != "" {
		t.Fatalf("a removed worktree still answers %q", got)
	}
	mustGit(t, other, "worktree", "add", "-q", "--detach", wt)
	if got := ask(t, wt, "rev-parse", "--path-format=absolute", "--git-common-dir"); got != filepath.Join(other, ".git") {
		t.Fatalf("common dir after replacing the worktree = %q, want %s's", got, other)
	}
}

func TestNestedRepoAndSymlinkResolveToTheirOwnRepo(t *testing.T) {
	repo := newRepo(t)
	sub := filepath.Join(repo, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := ask(t, sub, "rev-parse", "--show-toplevel"); got != repo {
		t.Fatalf("toplevel of sub = %q", got)
	}
	mustGit(t, sub, "init", "-q")
	if got := ask(t, sub, "rev-parse", "--show-toplevel"); got != sub {
		t.Fatalf("toplevel after git init in sub = %q", got)
	}
	other := newRepo(t)
	link := filepath.Join(repo, "link")
	if err := os.Symlink(other, link); err != nil {
		t.Skip(err)
	}
	if got := ask(t, link, "rev-parse", "--show-toplevel"); got != other {
		t.Fatalf("toplevel through a symlink = %q, want %q", got, other)
	}
}

func TestFailuresAndGitEnvironmentAreNotRemembered(t *testing.T) {
	dir := t.TempDir()
	if ask(t, dir, "rev-parse", "--show-toplevel") != "" {
		t.Skip("temp dir is inside a repository")
	}
	mustGit(t, dir, "init", "-q")
	if ask(t, dir, "rev-parse", "--show-toplevel") == "" {
		t.Fatal("a failure was remembered")
	}
	t.Setenv("GIT_DIR", filepath.Join(newRepo(t), ".git"))
	if got := ask(t, dir, "rev-parse", "--absolute-git-dir"); got != os.Getenv("GIT_DIR") {
		t.Fatalf("GIT_DIR ignored: %q", got)
	}
}

func TestAnswersExpire(t *testing.T) {
	repo := newRepo(t)
	ask(t, repo, "rev-parse", "--show-toplevel")
	memoMu.Lock()
	for k, e := range memo {
		e.at = time.Now().Add(-2 * memoTTL)
		memo[k] = e
	}
	memoMu.Unlock()
	if n := gitCalls(t, func() { ask(t, repo, "rev-parse", "--show-toplevel") }); n != 1 {
		t.Fatalf("an expired answer was served (%d git starts)", n)
	}
}
