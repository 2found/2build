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
)

// acquireWatchLock takes a single-instance flock for the watch loop. The
// unscoped watcher uses daemon.lock; a scoped watcher uses its own lock so a
// manual `watch <id>` cannot block monitoring of other foremen.
func acquireWatchLock(id string) (func(), error) {
	if err := os.MkdirAll(watchDir(), 0o755); err != nil {
		return nil, err
	}
	name := "daemon.lock"
	if id != "" {
		name = id + ".lock"
	}
	f, err := os.OpenFile(filepath.Join(watchDir(), name), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, errWatchRunning
		}
		return nil, err
	}
	return func() { f.Close() }, nil
}

// binaryChanged returns a check for whether the file at path was replaced since
// this call. A missing file is not a change: there is nothing to move to.
func binaryChanged(path string) func() bool {
	was, err := os.Stat(path)
	return func() bool {
		now, statErr := os.Stat(path)
		return err == nil && statErr == nil && (!os.SameFile(was, now) || !was.ModTime().Equal(now.ModTime()))
	}
}

// followUpgrade returns a step that replaces this process with bbs once an
// upgrade or rebuild changed it: a watcher outlives many of those, and an old one
// neither knows the new Task fields nor keeps them when it writes a Task. The
// pid stays, so a supervisor sees no exit, and exec drops the watch lock.
func followUpgrade() func() {
	bin := supervisorBin()
	changed := binaryChanged(bin)
	return func() {
		if testing.Testing() || !changed() {
			return
		}
		fmt.Println("watch: bbs was updated — continuing on the new binary")
		if err := syscall.Exec(bin, append([]string{bin}, os.Args[1:]...), os.Environ()); err != nil {
			fmt.Printf("watch: cannot switch to the new bbs: %v\n", err)
		}
	}
}

// startWatcher launches `bbs team watch` detached: own session, output to
// watch.log, parent released. The child exits on its own when no foreman has
// an open terminal, so there is no stop path to wire. Under go test the
// executable is the test binary — spawning it recursively would run the suite
// as a watcher, so tests get no auto-start.
func startWatcher() error {
	if testing.Testing() {
		return nil
	}
	var out *os.File
	var err error
	if err := os.MkdirAll(watchDir(), 0o755); err == nil {
		out, _ = os.OpenFile(filepath.Join(watchDir(), "watch.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	}
	if out == nil {
		if out, err = os.OpenFile(os.DevNull, os.O_WRONLY, 0); err != nil {
			return err
		}
	}
	defer out.Close()
	return spawnDetached(out, "team", "watch")
}

// spawnDetached starts this bbs in its own session with output to out.
func spawnDetached(out *os.File, args ...string) error {
	cmd := exec.Command(selfBin(), args...)
	// The child belongs to no terminal. Inheriting the starter's handle (a
	// worker's `task ask` can start a watcher) would protect that worker's
	// terminal from the settle-time close for the child's whole life.
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "ORCA_TERMINAL_HANDLE=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Stdout, cmd.Stderr = out, out
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
