//go:build unix

package cmd

// The parts of a round that need a unix: the lock, the agent's process group
// and the detached start.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/2found/2build/internal/agent"
)

func upkeepLockPath(project string) string {
	return filepath.Join(watchDir(), "upkeep-"+project+".lock")
}

// upkeepLock is one round per project at a time. The kernel drops it with the
// process, however that ends.
func upkeepLock(project string) (func(), error) {
	if err := os.MkdirAll(watchDir(), 0o755); err != nil {
		return nil, err
	}
	// Retried briefly: a dashboard poll holds it for an instant.
	for try := 0; ; try++ {
		f, err := checkFlock(upkeepLockPath(project), syscall.LOCK_EX|syscall.LOCK_NB)
		switch {
		case err == nil:
			return func() { f.Close() }, nil
		case !errors.Is(err, syscall.EWOULDBLOCK):
			return nil, err
		case try == 10:
			return nil, errors.New("an upkeep run is already going")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// upkeepRunning asks whether the lock is held, creating nothing.
func upkeepRunning(project string) bool {
	f, err := os.Open(upkeepLockPath(project))
	if err != nil {
		return false
	}
	defer f.Close()
	return errors.Is(syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB), syscall.EWOULDBLOCK)
}

// upkeepAgentRun runs the agent to its end, the time limit or a signal. It
// leaves no process of the agent's group behind.
func upkeepAgentRun(ctx context.Context, p agent.Profile, dir string, env []string) error {
	c := exec.Command(p.Bin, p.HeadlessArgs(upkeepPrompt(p))...)
	c.Dir, c.Env = dir, env
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := c.Start(); err != nil {
		return err
	}
	signalGroup := func(sig syscall.Signal) { _ = syscall.Kill(-c.Process.Pid, sig) }
	defer signalGroup(syscall.SIGKILL)
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	var why error
	select {
	case err := <-done:
		return err
	case <-time.After(upkeepTimeLimit):
		why = fmt.Errorf("stopped at the %s limit", upkeepTimeLimit)
	case <-ctx.Done():
		why = errors.New("stopped by a signal")
	}
	signalGroup(syscall.SIGTERM)
	select {
	case <-done:
	case <-time.After(upkeepGrace):
		signalGroup(syscall.SIGKILL)
		<-done
	}
	return why
}

// upkeepDetach starts a round that outlives the request, writing to log. Tests
// replace it: the test binary must never start itself.
var upkeepDetach = func(log string, args ...string) error {
	if testing.Testing() {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(log), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(log, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	return spawnDetached(out, args...)
}
