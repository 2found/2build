package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// git lists a submodule's git dir as its main worktree; the checkout is wanted,
// from the submodule and from a linked worktree of it.
func TestPrimaryWorktreeOfASubmodule(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com",
			"-c", "protocol.file.allow=always", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	lib, app := filepath.Join(root, "lib"), filepath.Join(root, "app")
	for _, dir := range []string{lib, app} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		run(dir, "init", "-q", "-b", "main")
		run(dir, "commit", "-q", "--allow-empty", "-m", "init")
	}
	run(app, "submodule", "add", "-q", lib, "vendor/lib")
	sub := filepath.Join(app, "vendor", "lib")
	linked := filepath.Join(root, "linked")
	run(sub, "worktree", "add", "-q", "--detach", linked)

	for name, dir := range map[string]string{"submodule": sub, "linked worktree": linked, "superproject": app} {
		want := sub
		if dir == app {
			want = app
		}
		if got, ok := PrimaryWorktreeIn(dir); !ok || got != want {
			t.Errorf("%s: %q %v, want %q", name, got, ok, want)
		}
	}
}
