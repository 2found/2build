//go:build unix

package cmd

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// upkeepFixture is a repository, a temp home for state and units, and a PATH
// whose first folder holds a fake claude and schedulers that record any call.
type upkeepFixture struct{ repo, home, units, bin, called string }

func newUpkeepFixture(t *testing.T) upkeepFixture {
	t.Helper()
	repo := upkeepRepo(copyRepo(t, "app.txt", "one\n"))
	f := upkeepFixture{repo: repo, home: t.TempDir(), units: t.TempDir(), bin: t.TempDir()}
	f.called = filepath.Join(f.bin, "scheduler-called")
	t.Setenv("BABYSIT_HOME", f.home)
	t.Setenv("BABYSIT_STATE_DIR", f.home)
	t.Setenv("BBS_UNIT_HOME", f.units)
	t.Setenv("BBS_UPKEEP_SCHEDULER", "off")
	t.Setenv("BABYSIT_TICKET", "")
	t.Setenv("BABYSIT_CURRENT_AGENT", "claude")
	t.Setenv("HOME", t.TempDir())
	// No folder that holds a real agent: only the fakes and the system's git.
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", strings.Join([]string{f.bin, filepath.Dir(git), "/usr/bin", "/bin"}, string(os.PathListSeparator)))
	for _, name := range []string{"launchctl", "systemctl"} {
		f.script(t, name, "echo \"$0 $*\" >> "+shellQuote(f.called))
	}
	f.script(t, "claude", "exit 0")
	f.script(t, "codex", "exit 0")
	f.script(t, "omp", "exit 0")
	t.Cleanup(func() {
		if b, err := os.ReadFile(f.called); err == nil {
			t.Errorf("a scheduler was called under go test: %s", b)
		}
	})
	return f
}

func (f upkeepFixture) script(t *testing.T, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(f.bin, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func upkeepCLI(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = runFactoryUpkeep(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func setUpkeepGOOS(t *testing.T, goos string) {
	old := upkeepGOOS
	upkeepGOOS = goos
	t.Cleanup(func() { upkeepGOOS = old })
}

func readUnit(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// plistScript is the sh -c argument of a plist, as launchd reads it.
func plistScript(t *testing.T, body string) string {
	t.Helper()
	var doc struct {
		Strings []string `xml:"dict>array>string"`
	}
	if err := xml.Unmarshal([]byte(body), &doc); err != nil || len(doc.Strings) != 3 {
		t.Fatalf("plist: %v %q", err, doc.Strings)
	}
	return doc.Strings[2]
}

// serviceScript is the sh -c argument of a service, as systemd reads it.
func serviceScript(t *testing.T, body string) string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^ExecStart=/bin/sh -c (.*)$`).FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("no ExecStart:\n%s", body)
	}
	s, err := strconv.Unquote(m[1])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ReplaceAll(s, "%%", ""), "%") || strings.Contains(strings.ReplaceAll(s, "$$", ""), "$") {
		t.Fatalf("unescaped specifier or variable: %s", s)
	}
	return strings.ReplaceAll(strings.ReplaceAll(s, "%%", "%"), "$$", "$")
}

// Paths with every character one of the three readers treats as its own reach
// bbs as written, through the plist, sh and systemd.
func TestUpkeepUnitsCarryAwkwardPaths(t *testing.T) {
	f := newUpkeepFixture(t)
	odd := filepath.Join(t.TempDir(), `a b's "q" & <x> 50% $HOME ;#`)
	if err := os.MkdirAll(odd, 0o755); err != nil {
		t.Fatal(err)
	}
	got := filepath.Join(f.bin, "args")
	bin := filepath.Join(odd, "bbs")
	fake := func(statusExit int) {
		t.Helper()
		body := fmt.Sprintf("#!/bin/sh\n[ \"$3\" = status ] && exit %d\nprintf '%%s\\n' $$ \"$@\" > %s\n", statusExit, shellQuote(got))
		if err := os.WriteFile(bin, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	log := filepath.Join(odd, "upkeep.log")
	env := map[string]string{"PATH": "/usr/bin:" + odd, "HOME": odd}
	want := "factory\nupkeep\nrun\n--scheduled\n--agent\nclaude\n--dir\n" + odd + "\n"

	for _, goos := range []string{"darwin", "linux"} {
		setUpkeepGOOS(t, goos)
		u := upkeepUnitAt(odd)
		files := u.files(bin, "claude", odd, log, env)
		if _, err := writeUnitFiles(files...); err != nil {
			t.Fatal(err)
		}
		body := files[0].body
		var script string
		if goos == "darwin" {
			script = plistScript(t, body)
			for _, s := range []string{
				"<key>Weekday</key><integer>1</integer><key>Hour</key><integer>9</integer>",
				"<key>RunAtLoad</key><false/>",
				"<key>StandardOutPath</key><string>" + html.EscapeString(log) + "</string>",
			} {
				if !strings.Contains(body, s) {
					t.Errorf("plist lacks %q:\n%s", s, body)
				}
			}
			if plutil, err := exec.LookPath("plutil"); err == nil && runtime.GOOS == "darwin" {
				if out, err := exec.Command(plutil, "-lint", u.paths[0]).CombinedOutput(); err != nil {
					t.Fatalf("plist does not lint: %v %s", err, out)
				}
			}
		} else {
			script = serviceScript(t, body)
			for _, s := range []string{"Type=oneshot", "StandardOutput=append:" + strings.ReplaceAll(log, "%", "%%")} {
				if !strings.Contains(body, s) {
					t.Errorf("service lacks %q:\n%s", s, body)
				}
			}
			timer := files[1].body
			for _, s := range []string{"OnCalendar=Mon 09:00", "Persistent=true", "WantedBy=timers.target"} {
				if !strings.Contains(timer, s) {
					t.Errorf("timer lacks %q:\n%s", s, timer)
				}
			}
		}
		_ = os.Remove(got)
		// bbs is the scheduler's own child, so its stop signal reaches it.
		fake(0)
		run := exec.Command("/bin/sh", "-c", script)
		if out, err := run.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", goos, err, out)
		}
		if args, want := readUnit(t, got), fmt.Sprintf("%d\n%s", run.Process.Pid, want); args != want {
			t.Errorf("%s: bbs got\n%s\nwant\n%s", goos, args, want)
		}
		// A bbs older than upkeep starts nothing and leaves no failed job.
		_ = os.Remove(got)
		fake(2)
		if out, err := exec.Command("/bin/sh", "-c", script).CombinedOutput(); err != nil || fileExists(got) {
			t.Errorf("%s: an older bbs: %v %s, ran %v", goos, err, out, fileExists(got))
		}
		if agentName, path := u.settings(); agentName != "claude" || path != env["PATH"] {
			t.Errorf("%s: settings = %q %q", goos, agentName, path)
		}
		// A bbs that is gone is a quiet success.
		gone := u.files(filepath.Join(odd, "gone"), "claude", odd, log, env)[0].body
		if goos == "darwin" {
			script = plistScript(t, gone)
		} else {
			script = serviceScript(t, gone)
		}
		if out, err := exec.Command("/bin/sh", "-c", script).CombinedOutput(); err != nil || len(out) > 0 {
			t.Errorf("%s: missing bbs: %v %s", goos, err, out)
		}
	}
	if upkeepPrintable("/a\nb") == nil {
		t.Error("a newline went into a unit")
	}
}

func TestUpkeepOnOff(t *testing.T) {
	for goos, units := range map[string]int{"darwin": 1, "linux": 2} {
		t.Run(goos, func(t *testing.T) {
			f := newUpkeepFixture(t)
			setUpkeepGOOS(t, goos)
			u := upkeepUnitAt(f.repo)
			if len(u.paths) != units || !strings.HasPrefix(u.paths[0], f.units) || u.installed() {
				t.Fatalf("unit before on = %+v", u)
			}
			code, out, errOut := upkeepCLI("on", "--dir", f.repo)
			if code != 0 || !u.installed() || !strings.Contains(out, "Mondays 09:00, with claude") {
				t.Fatalf("on: %d %s %s", code, out, errOut)
			}
			first := readUnit(t, u.paths[0])
			if code, _, errOut := upkeepCLI("on", "--dir", f.repo); code != 0 || readUnit(t, u.paths[0]) != first {
				t.Fatalf("on again: %d %s", code, errOut)
			}
			project, err := upkeepProject(f.repo)
			if err != nil {
				t.Fatal(err)
			}
			block := upkeepBlock(project, f.repo, nil)
			if block["on"] != true || block["next"] == nil || block["note"] != nil || block["running"] != false {
				t.Errorf("block = %v", block)
			}
			// The agent gone from the run's PATH shows.
			if err := os.Remove(filepath.Join(f.bin, "claude")); err != nil {
				t.Fatal(err)
			}
			if note, _ := upkeepBlock(project, f.repo, nil)["note"].(string); !strings.Contains(note, "claude is not on the PATH") {
				t.Errorf("note = %q", note)
			}
			if code, out, _ := upkeepCLI("off", "--dir", f.repo); code != 0 || u.installed() || fileExists(u.paths[0]) || !strings.Contains(out, "is off") {
				t.Fatalf("off: %d %s", code, out)
			}
			if code, out, _ := upkeepCLI("off", "--dir", f.repo); code != 0 || !strings.Contains(out, "already off") {
				t.Fatalf("off again: %d %s", code, out)
			}
		})
	}
}

// One repository has one unit, whichever of its folders names it.
func TestUpkeepRepoIsThePrimaryCheckout(t *testing.T) {
	f := newUpkeepFixture(t)
	wt := filepath.Join(t.TempDir(), "wt")
	runGit(t, f.repo, "worktree", "add", "-q", "-b", "side", wt)
	sub := filepath.Join(wt, "deep", "er")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(f.repo, link); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{f.repo, wt, sub, link} {
		if got := upkeepRepo(dir); got != f.repo {
			t.Errorf("upkeepRepo(%s) = %s, want %s", dir, got, f.repo)
		}
	}
}

func TestUpkeepOnRefuses(t *testing.T) {
	f := newUpkeepFixture(t)
	refused := func(want string, args ...string) {
		t.Helper()
		code, _, errOut := upkeepCLI(append([]string{"on", "--dir", f.repo}, args...)...)
		if code != 1 || !strings.Contains(errOut, want) || upkeepUnitAt(f.repo).installed() {
			t.Errorf("on %v: %d %q, want %q", args, code, errOut, want)
		}
	}
	refused("trust prompt", "--agent", "grok")
	refused("not verified", "--agent", "cursor")
	if err := os.Remove(filepath.Join(f.bin, "codex")); err != nil {
		t.Fatal(err)
	}
	refused("on PATH", "--agent", "codex")
	setUpkeepGOOS(t, "windows")
	refused(upkeepUnsupported)
	if code, _, _ := upkeepCLI("enable"); code != 2 {
		t.Errorf("unknown verb exits %d", code)
	}
}

func TestUpkeepSchedulerCalls(t *testing.T) {
	f := newUpkeepFixture(t)
	oldRun, oldOff := supervisorRun, upkeepSchedulerOff
	t.Cleanup(func() { supervisorRun, upkeepSchedulerOff = oldRun, oldOff })
	// Under go test alone, with the real seam and no opt-out, on and off
	// reach no scheduler. The fakes on PATH would show a call.
	t.Setenv("BBS_UPKEEP_SCHEDULER", "")
	for _, goos := range []string{"darwin", "linux"} {
		setUpkeepGOOS(t, goos)
		for _, verb := range []string{"on", "off"} {
			if code, _, errOut := upkeepCLI(verb, "--dir", f.repo); code != 0 {
				t.Fatalf("%s: %s", verb, errOut)
			}
		}
	}
	if fileExists(f.called) {
		t.Fatal("go test reached the scheduler")
	}
	if _, err := supervisorRun("launchctl", "probe"); err != nil || !fileExists(f.called) {
		t.Fatalf("the fake scheduler does not record: %v", err)
	}
	if err := os.Remove(f.called); err != nil {
		t.Fatal(err)
	}
	upkeepSchedulerOff = func() bool { return false }
	var calls []string
	refuse := ""
	supervisorRun = func(name string, args ...string) (string, error) {
		call := args[0]
		if name == "systemctl" {
			call = args[1]
		}
		calls = append(calls, call)
		if call == refuse {
			return "no", exec.ErrNotFound
		}
		return "", nil
	}
	run := func(want string, step func() error) {
		t.Helper()
		calls = nil
		err := step()
		if got := strings.Join(calls, " "); got != want {
			t.Errorf("calls = %q, want %q (%v)", got, want, err)
		}
	}
	on := func() error { _, err := upkeepOn(f.repo, "claude"); return err }
	off := func() error { return upkeepUnitAt(f.repo).uninstall() }

	setUpkeepGOOS(t, "darwin")
	// Never kickstart: that would run a round now.
	run("bootout bootstrap print", on)
	run("bootstrap print", on)
	run("bootout", off)
	refuse = "print"
	run("bootout bootstrap print bootstrap print bootout", on)
	if upkeepUnitAt(f.repo).installed() {
		t.Error("a unit launchd refused stays installed")
	}

	setUpkeepGOOS(t, "linux")
	refuse = ""
	run("daemon-reload enable start enable", on)
	run("start enable", on)
	run("disable stop clean daemon-reload", off)
	refuse = "start"
	run("daemon-reload enable start disable stop clean daemon-reload", on)
	if upkeepUnitAt(f.repo).installed() {
		t.Error("a timer systemd refused stays installed")
	}

}

// Reading status or the dashboard's poll never turns upkeep on.
func TestUpkeepStaysOffUntilAsked(t *testing.T) {
	f := newUpkeepFixture(t)
	if code, out, errOut := upkeepCLI("status", "--dir", f.repo); code != 0 || !strings.Contains(out, "upkeep:  off") {
		t.Fatalf("status: %d %s %s", code, out, errOut)
	}
	project, _ := upkeepProject(f.repo)
	if err := os.MkdirAll(filepath.Join(f.home, "projects", project, "tickets"), 0o755); err != nil {
		t.Fatal(err)
	}
	s := &dashServer{stateDir: f.home, currentSlug: project, currentDir: f.repo}
	body := getSnapshot(t, s)
	if !strings.Contains(body, `"upkeep":{"last":null,"next":null,"note":null,"on":false,"running":false,"schedule":"Mondays 09:00"}`) {
		t.Errorf("snapshot lacks the block: %s", body)
	}
	if left, _ := os.ReadDir(f.units); len(left) > 0 {
		t.Errorf("unit home not empty: %v", left)
	}
}

func TestUpkeepNext(t *testing.T) {
	day := func(d, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, time.UTC) }
	// 2026-12-28 is a Monday.
	for _, c := range [][2]time.Time{
		{day(28, 8), day(28, 9)},
		{day(28, 9), time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)},
		{day(27, 23), day(28, 9)},
	} {
		if got := upkeepNext(c[0]); !got.Equal(c[1]) {
			t.Errorf("next after %s = %s", c[0], got)
		}
	}
}
