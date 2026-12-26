//go:build unix

package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func putFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, path, body)
}

// brewInstall fakes a Homebrew keg of bbs 1.0.0, a remote VERSION of 2.0.0 and
// the brew and claude commands, which log their calls. It returns the state
// directory and a reader of that log. FAKE_BREW=lag leaves the version as it is.
func brewInstall(t *testing.T) (string, func() string) {
	t.Helper()
	root, state, home := t.TempDir(), t.TempDir(), t.TempDir()
	for _, v := range []string{"1.0.0", "2.0.0"} {
		putFile(t, filepath.Join(root, "Cellar/bbs", v, "bin/bbs"), "#!/bin/sh\necho bbs "+v+"\n")
		if err := os.Chmod(filepath.Join(root, "Cellar/bbs", v, "bin/bbs"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	opt := filepath.Join(root, "opt/bbs")
	if err := os.MkdirAll(filepath.Dir(opt), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "Cellar/bbs/1.0.0"), opt); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(root, "calls")
	for name, body := range map[string]string{
		"brew": `echo "brew $* cleanup=$HOMEBREW_NO_INSTALL_CLEANUP" >> "$CALLS"
if [ "$1" = upgrade ] && [ "$FAKE_BREW" != lag ]; then ln -sfn "` + root + `/Cellar/bbs/2.0.0" "` + opt + `"; fi`,
		"claude": `echo "claude $*" >> "$CALLS"; exit ${FAKE_CLAUDE:-0}`,
	} {
		putFile(t, filepath.Join(root, "fake", name), "#!/bin/sh\n"+body+"\n")
		if err := os.Chmod(filepath.Join(root, "fake", name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(home, ".claude/plugins/cache/babysit"), 0o755); err != nil {
		t.Fatal(err)
	}
	putFile(t, filepath.Join(root, "remote"), "2.0.0\n")
	for key, value := range map[string]string{
		"BABYSIT_DIR": filepath.Join(root, "Cellar/bbs/1.0.0"), "BABYSIT_STATE_DIR": state, "BABYSIT_HOME": state,
		"BABYSIT_REMOTE_URL": "file://" + filepath.Join(root, "remote"), "HOME": home, "CALLS": log, "CI": "",
		"PATH":                        filepath.Join(root, "fake") + ":/usr/bin:/bin",
		"HOMEBREW_NO_INSTALL_CLEANUP": "",
	} {
		t.Setenv(key, value)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	return state, func() string { return readRegular(log) }
}

func TestAutoUpdateStartsOnlyWhenDueAndAllowed(t *testing.T) {
	started := 0
	real := spawnAutoUpdate
	spawnAutoUpdate = func() error { started++; return nil }
	t.Cleanup(func() { spawnAutoUpdate = real })

	for name, tc := range map[string]struct {
		setup func(state string)
		want  int
	}{
		"homebrew":           {func(string) {}, 1},
		"auto_upgrade false": {func(s string) { putFile(t, filepath.Join(s, "config.yaml"), "auto_upgrade: false\n") }, 0},
		"update_check false": {func(s string) { putFile(t, filepath.Join(s, "config.yaml"), "update_check: false\n") }, 0},
		"CI":                 {func(string) { t.Setenv("CI", "true") }, 0},
		"checkout":           {func(string) { t.Setenv("BABYSIT_DIR", t.TempDir()) }, 0},
		"codex plugin": {func(string) {
			putFile(t, filepath.Join(os.Getenv("HOME"), ".codex/plugins/cache/babysit/x"), "")
		}, 0},
		"open Team batch": {func(s string) { putFile(t, filepath.Join(watchDir(), "fm.batch.json"), `{"id":"b1"}`) }, 0},
		"ran an hour ago": {func(s string) {
			putFile(t, autoUpdateStamp(), "")
			then := time.Now().Add(-time.Hour)
			_ = os.Chtimes(autoUpdateStamp(), then, then)
		}, 0},
		"ran yesterday": {func(s string) {
			putFile(t, autoUpdateStamp(), "")
			then := time.Now().Add(-24 * time.Hour)
			_ = os.Chtimes(autoUpdateStamp(), then, then)
		}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			state, _ := brewInstall(t)
			tc.setup(state)
			started = 0
			if got := startAutoUpdate(); got != (tc.want == 1) || started != tc.want {
				t.Fatalf("running=%v started=%d, want %d", got, started, tc.want)
			}
			// A second session a moment later starts nothing more.
			startAutoUpdate()
			if started != tc.want {
				t.Fatalf("started again: %d", started)
			}
		})
	}
}

func TestAutoUpdateRunningIsReportedAndNotStacked(t *testing.T) {
	brewInstall(t)
	lock, err := lockAutoUpdate()
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if !startAutoUpdate() || fileExists(autoUpdateStamp()) {
		t.Fatal("a running update must be reported and leave the stamp alone")
	}
}

func TestAutoUpdateInstallsCLIThenSkills(t *testing.T) {
	state, calls := brewInstall(t)
	if err := runAutoUpdate(); err != nil {
		t.Fatal(err)
	}
	want := "brew update cleanup=1\nbrew upgrade bbs cleanup=1\n" +
		"claude plugin marketplace update babysit\nclaude plugin update bbs@babysit\n"
	if got := calls(); got != want {
		t.Fatalf("calls:\n%s\nwant:\n%s", got, want)
	}
	if got := readVersion(filepath.Join(state, "just-upgraded-from")); got != "1.0.0" {
		t.Fatalf("marker = %q", got)
	}
	// Now current: nothing runs.
	if err := runAutoUpdate(); err != nil || calls() != want {
		t.Fatalf("a current install ran again: %v\n%s", err, calls())
	}
}

func TestAutoUpdateLeavesSkillsWhenHomebrewLags(t *testing.T) {
	state, calls := brewInstall(t)
	t.Setenv("FAKE_BREW", "lag")
	if err := runAutoUpdate(); err == nil {
		t.Fatal("want an error while the formula has no new version")
	}
	if strings.Contains(calls(), "claude") || fileExists(filepath.Join(state, "just-upgraded-from")) {
		t.Fatalf("claimed an upgrade: %s", calls())
	}
}

func TestAutoUpdateRetriesSkillsAfterAFailure(t *testing.T) {
	_, calls := brewInstall(t)
	t.Setenv("FAKE_CLAUDE", "1")
	if err := runAutoUpdate(); err == nil {
		t.Fatal("want the plugin failure")
	}
	t.Setenv("FAKE_CLAUDE", "0")
	if err := runAutoUpdate(); err != nil {
		t.Fatal(err)
	}
	if got := calls(); strings.Count(got, "brew upgrade") != 1 || !strings.HasSuffix(got, "claude plugin update bbs@babysit\n") {
		t.Fatalf("calls:\n%s", got)
	}
}

func TestAutoUpdateRespectsSnooze(t *testing.T) {
	state, calls := brewInstall(t)
	putFile(t, filepath.Join(state, "last-update-check"), "UPGRADE_AVAILABLE 1.0.0 2.0.0\n")
	if err := runSnooze([]string{"--snooze"}, filepath.Join(state, "last-update-check"), filepath.Join(state, "update-snoozed")); err != nil {
		t.Fatal(err)
	}
	if err := runAutoUpdate(); err != nil || calls() != "" {
		t.Fatalf("ran while snoozed: %v %s", err, calls())
	}
}

// A keg ships no VERSION file, so the check reads the version built into the
// binary; without it a Homebrew install never heard of a release.
func TestUpdateCheckWorksWithoutAVersionFile(t *testing.T) {
	state, _ := brewInstall(t)
	version = "1.0.0"
	t.Cleanup(func() { version = "" })
	if err := runUpdateCheck(nil); err != nil {
		t.Fatal(err)
	}
	if got := readRegular(filepath.Join(state, "last-update-check")); got != "UPGRADE_AVAILABLE 1.0.0 2.0.0\n" {
		t.Fatalf("cache = %q", got)
	}
}
