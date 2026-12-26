//go:build unix

package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/2found/2build/internal/config"
)

// autoUpdateEvery is the shortest time between two background updates.
const autoUpdateEvery = 6 * time.Hour

func autoUpdateStamp() string { return filepath.Join(config.Dir(), "last-auto-update") }

// skillsPendingFile exists while the CLI moved but a plugin update failed, so
// the next run retries the skills although the CLI is already current.
func skillsPendingFile() string { return filepath.Join(config.Dir(), "auto-update-skills") }

func lockAutoUpdate() (*os.File, error) {
	return checkFlock(filepath.Join(config.Dir(), "auto-update.lock"), syscall.LOCK_EX|syscall.LOCK_NB)
}

// autoUpdatable reports whether this install updates itself: a Homebrew CLI
// with neither setting off. A checkout is the operator's to pull.
//
// Codex deletes the installed plugin version when it adds the next one, which
// takes the skill files from a running session, so a machine with that plugin
// keeps the notice. Claude Code and OMP keep the old version on disk.
func autoUpdatable() bool {
	for _, key := range []string{"auto_upgrade", "update_check"} {
		if v, _ := config.Get(key); v == "false" {
			return false
		}
	}
	if ci := os.Getenv("CI"); ci != "" && ci != "false" {
		return false
	}
	return strings.Contains(babysitDir(), "/Cellar/") && hasCmd("brew") && !codexPluginCached()
}

// startAutoUpdate starts a background update when one is due, and reports
// whether one is running now. An open Team batch waits: its workers are in the
// middle of runs that call this CLI.
func startAutoUpdate() bool {
	if !autoUpdatable() {
		return false
	}
	lock, err := lockAutoUpdate()
	if err != nil {
		return errors.Is(err, syscall.EWOULDBLOCK)
	}
	defer lock.Close()
	stamp := autoUpdateStamp()
	if st, err := os.Stat(stamp); err == nil && time.Since(st.ModTime()) < autoUpdateEvery {
		return false
	}
	if anyOpenBatch("") || os.WriteFile(stamp, nil, 0o644) != nil {
		return false
	}
	lock.Close() // the child takes it
	return spawnAutoUpdate() == nil
}

var spawnAutoUpdate = func() error {
	if testing.Testing() {
		return nil
	}
	out, err := os.Create(filepath.Join(config.Dir(), "auto-update.log"))
	if err != nil {
		return err
	}
	defer out.Close()
	return spawnDetached(out, "update", "--auto")
}

// runAutoUpdate is `bbs update --auto`, the background half. Its output is the
// log; the next skill run shows JUST_UPGRADED, or the usual notice if the
// version did not move.
func runAutoUpdate() error {
	if !autoUpdatable() {
		return nil
	}
	lock, err := lockAutoUpdate()
	if err != nil {
		return nil
	}
	defer lock.Close()

	state := config.Dir()
	prefix, _, _ := strings.Cut(babysitDir(), "/Cellar/")
	installed := func() string {
		out, _ := exec.Command(filepath.Join(prefix, "opt", "bbs", "bin", "bbs"), "--version").Output()
		return strings.TrimPrefix(strings.TrimSpace(string(out)), "bbs ")
	}
	old := installed()
	if old == "" {
		return fmt.Errorf("cannot read the installed bbs version")
	}
	url := os.Getenv("BABYSIT_REMOTE_URL")
	if url == "" {
		url = defaultRemoteURL
	}
	body, err := fetchRemote(url)
	if err != nil {
		return err
	}
	remote := stripSpace(body)
	if !versionRe.MatchString(remote) {
		return fmt.Errorf("unexpected answer from %s", url)
	}

	// The keg this process and any watcher or dashboard runs from is removed
	// below them otherwise.
	os.Setenv("HOMEBREW_NO_INSTALL_CLEANUP", "1")
	if home, err := os.UserHomeDir(); err == nil {
		_ = os.Chdir(home)
	}
	if remote != old && !checkSnooze(filepath.Join(state, "update-snoozed"), remote) {
		refreshBrewTap()
		if err := runVisible("brew", "upgrade", "bbs"); err != nil {
			return fmt.Errorf("brew upgrade bbs: %w", err)
		}
		// main carries the new VERSION minutes before the formula does.
		now := installed()
		if now == old || now == "" {
			return fmt.Errorf("Homebrew does not have %s yet; still on %s", remote, old)
		}
		fmt.Printf("✓ bbs %s → %s\n", old, now)
		if err := os.WriteFile(skillsPendingFile(), nil, 0o644); err != nil {
			return err
		}
		if err := writeCache(filepath.Join(state, "just-upgraded-from"), old); err != nil {
			return err
		}
		_ = rmF(filepath.Join(state, "last-update-check"))
	}
	if !fileExists(skillsPendingFile()) {
		return nil
	}
	for _, plugin := range []struct {
		cached func() bool
		update func() (driveable, ok bool)
	}{{pluginCached, upgradePlugin}, {ompPluginCached, upgradeOmpPlugin}} {
		if !plugin.cached() {
			continue
		}
		if _, ok := plugin.update(); !ok {
			return fmt.Errorf("the skills did not update; the next run tries again")
		}
	}
	if _, err := upgradeAntigravityPlugin(); err != nil {
		return err
	}
	return rmF(skillsPendingFile())
}
