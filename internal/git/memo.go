package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Run is `git <args>` in dir ("" = process cwd) and returns raw stdout. One bbs
// command asks git the same few questions dozens of times, and each answer is
// a process, so the ones that cannot change under a command are remembered.
//
// Remembered: where a directory's repository is, and that a full commit id
// exists. Never remembered: HEAD, branches, status, ancestry of a named ref —
// a command moves those itself. A failure is never remembered either.
func Run(dir string, args ...string) ([]byte, error) {
	key, repo, ok := memoKey(dir, args)
	if ok {
		if out, hit := memoGet(key, repo); hit {
			return out, nil
		}
	}
	c := exec.Command("git", args...)
	c.Dir = dir
	out, err := c.Output()
	if ok && err == nil {
		memoPut(key, repo, out)
	}
	return out, err
}

// memoTTL bounds how long an answer lives in the processes that stay up
// (`team watch`, the dashboard), where a gc could drop a commit meanwhile.
const memoTTL = time.Minute

type memoEntry struct {
	out  []byte
	repo os.FileInfo
	at   time.Time
}

var (
	memoMu sync.Mutex
	memo   = map[string]memoEntry{}

	commitProbeRe = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})\^\{commit\}$`)
)

func memoizable(args []string) bool {
	switch strings.Join(args[:len(args)-1], " ") {
	case "rev-parse", "rev-parse --path-format=absolute":
		switch args[len(args)-1] {
		case "--show-toplevel", "--absolute-git-dir", "--git-common-dir":
			return true
		}
	case "cat-file -e":
		return commitProbeRe.MatchString(args[len(args)-1])
	}
	return false
}

// memoKey names the question by the real directory it is asked in, and returns
// the .git entry that answers it. An answer holds only while that entry is the
// same file: a worktree removed and added again at one path is another one.
func memoKey(dir string, args []string) (string, os.FileInfo, bool) {
	if len(args) == 0 || !memoizable(args) {
		return "", nil, false
	}
	// Inside a hook git names the repository through the environment.
	for _, k := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY", "GIT_CEILING_DIRECTORIES"} {
		if os.Getenv(k) != "" {
			return "", nil, false
		}
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", nil, false
	}
	if abs, err = filepath.EvalSymlinks(abs); err != nil {
		return "", nil, false
	}
	for d := abs; ; d = filepath.Dir(d) {
		if fi, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return abs + "\x00" + strings.Join(args, "\x00"), fi, true
		}
		if d == filepath.Dir(d) {
			return "", nil, false
		}
	}
}

func memoGet(key string, repo os.FileInfo) ([]byte, bool) {
	memoMu.Lock()
	defer memoMu.Unlock()
	e, ok := memo[key]
	if !ok || time.Since(e.at) > memoTTL || !os.SameFile(e.repo, repo) {
		return nil, false
	}
	// A linked worktree's .git is a file git writes once; a new one can reuse
	// the inode. A .git directory's mtime moves with every ref update.
	if !repo.IsDir() && !e.repo.ModTime().Equal(repo.ModTime()) {
		return nil, false
	}
	return append([]byte(nil), e.out...), true
}

func memoPut(key string, repo os.FileInfo, out []byte) {
	memoMu.Lock()
	defer memoMu.Unlock()
	memo[key] = memoEntry{out: append([]byte(nil), out...), repo: repo, at: time.Now()}
}
