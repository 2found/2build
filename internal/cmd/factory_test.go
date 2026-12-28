package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runFactory(run func([]string, io.Writer, io.Writer) int, args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestFactoryCheckExitAndJSON(t *testing.T) {
	repo := copyRepo(t, "a.txt", "a\n")
	t.Setenv("BABYSIT_HOME", t.TempDir())
	type report struct {
		OK       bool                `json:"ok"`
		Source   string              `json:"source"`
		Problems []map[string]string `json:"problems"`
	}
	check := func(wantCode int) (report, string) {
		t.Helper()
		code, out, errOut := runFactory(runFactoryCheck, "--dir", repo, "--json")
		if code != wantCode {
			t.Fatalf("exit %d, want %d: %s%s", code, wantCode, out, errOut)
		}
		var r report
		var raw struct{ Problems []map[string]any }
		if err := json.Unmarshal([]byte(out), &raw); err != nil || raw.Problems == nil {
			t.Fatalf("problems must be a list: %s", out)
		}
		_ = json.Unmarshal([]byte(out), &r)
		return r, errOut
	}

	if r, errOut := check(0); !r.OK || r.Source != "built-in" || len(r.Problems) != 0 || errOut != "" {
		t.Fatalf("no folder: %+v %s", r, errOut)
	}

	flow := filepath.Join(repo, ".babysit/factory/workflows/default.yaml")
	if err := os.MkdirAll(filepath.Dir(flow), 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, flow, "blueprint:\n  start: { to: build }\n  stages:\n    build:\n      to: nowhere\n")
	code, out, _ := runFactory(runFactoryCheck, "--dir="+repo)
	want := "workflows/default.yaml:4 stage build: no path from this stage reaches `end`\n" +
		"workflows/default.yaml:5 stage build: `to` names stage \"nowhere\", which this workflow does not have\n"
	if code != 1 || out != want {
		t.Fatalf("exit %d\n got %q\nwant %q", code, out, want)
	}
	code, out, _ = runFactory(runFactoryCheck, "--dir", repo, "--json")
	for _, part := range []string{`"ok": false`, `"code": "missing_stage"`, `"file": "workflows/default.yaml"`, `"line": 5`, `"stage": "build"`} {
		if code != 1 || !strings.Contains(out, part) {
			t.Fatalf("exit %d, no %s in %s", code, part, out)
		}
	}

	// A sound folder, first one git would commit, then one it ignores.
	mustWrite(t, flow, "blueprint:\n  start: { to: build }\n  stages:\n    build:\n      to: end\n")
	r, errOut := check(0)
	top, _ := filepath.EvalSymlinks(repo)
	source, _ := filepath.EvalSymlinks(r.Source)
	if !r.OK || source != filepath.Join(top, ".babysit/factory") || errOut != "" {
		t.Fatalf("sound folder: %+v %q", r, errOut)
	}
	mustWrite(t, filepath.Join(repo, ".gitignore"), ".babysit/\n")
	if r, errOut = check(0); !r.OK || !strings.Contains(errOut, "git ignores .babysit/factory") {
		t.Fatalf("ignored folder: %+v %q", r, errOut)
	}
	runGit(t, repo, "add", "-f", ".babysit/factory")
	if _, errOut = check(0); errOut != "" {
		t.Fatalf("force-added files are shared: %q", errOut)
	}

	// From a folder below the root, the root's files are read.
	below := filepath.Join(repo, "sub")
	if err := os.MkdirAll(below, 0o755); err != nil {
		t.Fatal(err)
	}
	if code, out, _ = runFactory(runFactoryCheck, "--dir", below); code != 0 || !strings.Contains(out, ".babysit") {
		t.Fatalf("exit %d: %s", code, out)
	}

	// A linked worktree without the files answers with the primary checkout's.
	linked := filepath.Join(t.TempDir(), "wt")
	runGit(t, repo, "worktree", "add", "-q", "--detach", linked)
	if code, out, _ = runFactory(runFactoryCheck, "--dir", linked); code != 0 || !strings.Contains(out, filepath.Join(filepath.Base(repo), ".babysit")) {
		t.Fatalf("linked worktree: exit %d: %s", code, out)
	}
}

func TestFactoryUsage(t *testing.T) {
	for _, args := range [][]string{{"--nope"}, {"extra"}, {"--dir"}, {"--dir="}, {"--dir", filepath.Join(t.TempDir(), "absent")}} {
		for _, run := range []func([]string, io.Writer, io.Writer) int{runFactoryCheck, runFactoryShow} {
			if code, out, errOut := runFactory(run, args...); code != 2 || out != "" || !strings.Contains(errOut, "Usage:") {
				t.Errorf("%v: exit %d out %q err %q", args, code, out, errOut)
			}
		}
	}
}

// The built binary: the group is registered and the exit codes reach the shell.
func TestFactoryCommand(t *testing.T) {
	bin := buildTestBBS(t)
	dir := t.TempDir()
	run := func(args ...string) (int, string) {
		t.Helper()
		c := exec.Command(bin, args...)
		c.Dir = dir
		c.Env = []string{"HOME=" + dir, "BABYSIT_HOME=" + filepath.Join(dir, "state"), "PATH=" + os.Getenv("PATH")}
		out, err := c.CombinedOutput()
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			t.Fatal(err)
		}
		return c.ProcessState.ExitCode(), string(out)
	}
	for _, c := range []struct {
		args []string
		code int
		out  string
	}{
		{[]string{"factory", "check"}, 0, "ok: built-in"},
		{[]string{"factory", "check", "--typo"}, 2, "Usage:"},
		{[]string{"factory", "nope"}, 2, "unknown command"},
		{[]string{"factory"}, 0, "bbs factory check"},
		{[]string{"factory", "check", "--help"}, 0, "bbs factory check"},
		{[]string{"factory", "show"}, 0, "release-go after qa"},
		{[]string{"factory", "show", "--json"}, 0, `"source": null`},
	} {
		if code, out := run(c.args...); code != c.code || !strings.Contains(out, c.out) {
			t.Errorf("%v: exit %d, want %d with %q:\n%s", c.args, code, c.code, c.out, out)
		}
	}
}
