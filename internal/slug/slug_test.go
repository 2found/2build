package slug

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestACopyKeepsTheNameOfItsProject(t *testing.T) {
	root := t.TempDir()
	t.Setenv("BABYSIT_HOME", filepath.Join(root, "home"))
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	at := func(name string) string { return filepath.Join(root, name) }
	run("init", "-q", at("app"))
	run("-C", at("app"), "remote", "add", "origin", "https://github.com/acme/app.git")
	run("clone", "-q", at("app"), at("copy"))
	run("clone", "-q", "file://"+at("copy"), at("copy-of-copy"))
	run("init", "-q", "--bare", at("bare.git"))
	run("clone", "-q", at("bare.git"), at("lone"))

	for dir, want := range map[string]string{
		"app": "acme-app", "copy": "acme-app", "copy-of-copy": "acme-app",
		"lone": filepath.Base(root) + "-bare", // its origin has none to follow
	} {
		info, err := ResolveIn(at(dir))
		if err != nil || info.Slug != want {
			t.Errorf("%s: got %+v, %v; want %s", dir, info, err, want)
		}
	}
}
