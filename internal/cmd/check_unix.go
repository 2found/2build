//go:build unix

package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"
)

// checkFlock opens path and takes its lock. Go opens files close-on-exec, so a
// process a test leaves behind never holds one.
func checkFlock(path string, how int) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	for {
		if err = syscall.Flock(int(f.Fd()), how); !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func lockCheckKey(key string) (func(), error) {
	f, err := checkFlock(filepath.Join(checkKeyDir(key), "lock"), syscall.LOCK_EX)
	if err != nil {
		return nil, err
	}
	return func() { f.Close() }, nil
}

// checkAlive reports whether a job's worker still holds the job's lock.
func checkAlive(id string) bool {
	path := filepath.Join(checkJobDir(id), "lock")
	if !fileExists(path) {
		return false
	}
	f, err := checkFlock(path, syscall.LOCK_SH|syscall.LOCK_NB)
	if err != nil {
		return true
	}
	f.Close()
	return false
}

// startCheckWorker launches the detached runner. The job's lock is taken here
// and inherited, so the job is never seen without a live holder in between.
// Tests replace it: under go test the executable is the test binary.
var startCheckWorker = func(id string) error {
	lock, err := checkFlock(filepath.Join(checkJobDir(id), "lock"), syscall.LOCK_EX)
	if err != nil {
		return err
	}
	defer lock.Close()
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer null.Close()
	c := exec.Command(selfBin(), "check", "worker", id)
	c.Stdin, c.Stdout, c.Stderr = null, null, null
	c.ExtraFiles = []*os.File{lock}
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}

func runCheckWorker(id string) error {
	syscall.CloseOnExec(3) // the inherited job lock: ours until exit, never the check's
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	return runCheckJob(id, stop)
}

// takeCheckSlot waits for a free slot of the lane. Waiters queue on the
// turnstile, so only the first in line looks for a slot.
func takeCheckSlot(lane string, slots int) (*os.File, error) {
	dir := filepath.Join(checksHome(), "slots")
	turn, err := checkFlock(filepath.Join(dir, lane+".turn"), syscall.LOCK_EX)
	if err != nil {
		return nil, err
	}
	defer turn.Close()
	for {
		for i := range slots {
			f, err := checkFlock(filepath.Join(dir, lane+"-"+strconv.Itoa(i)), syscall.LOCK_EX|syscall.LOCK_NB)
			if err == nil {
				return f, nil
			}
			if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EAGAIN) {
				return nil, err
			}
		}
		time.Sleep(checkPoll)
	}
}

func runCheckJob(id string, stop <-chan os.Signal) error {
	dir := checkJobDir(id)
	job, err := readCheckJob(id)
	if err != nil {
		return err
	}
	job.PID = os.Getpid()
	logPath := filepath.Join(dir, "log")
	finish := func(r checkResult) error {
		r.Log, r.Finished = logPath, time.Now()
		return writeCheckJSON(checkResultPath(dir), r)
	}
	unlock, err := lockCheckKey(job.Key)
	if err != nil {
		return err
	}
	err = writeCheckJSON(filepath.Join(dir, "job.json"), job)
	unlock()
	if err != nil {
		return err
	}

	mainSlots, quickSlots, err := checkSlots(runtime.NumCPU())
	if err != nil {
		return err
	}
	slots, procs := mainSlots, max(2, runtime.NumCPU()/mainSlots)
	if job.Lane == "quick" {
		slots, procs = quickSlots, 2
	}
	type taken struct {
		slot *os.File
		err  error
	}
	got := make(chan taken, 1)
	go func() {
		slot, err := takeCheckSlot(job.Lane, slots)
		got <- taken{slot, err}
	}()
	var slot *os.File
	select {
	case t := <-got:
		if t.err != nil {
			return t.err
		}
		slot = t.slot
	case <-stop: // still in the queue; exiting drops our place in it
		return finish(checkResult{State: "stopped", Exit: 143})
	}
	defer slot.Close()

	// Read the content and mark the start in one step, so a request either
	// sees a job that will read its files or one that no longer will.
	if unlock, err = lockCheckKey(job.Key); err != nil {
		return err
	}
	job.Tree = checkTree(job.Dir)
	if last, ok := lastCheckPass(job.Key); ok && !job.Fresh && reusablePass(last, job.Tree) {
		unlock()
		last.Reused = true
		return writeCheckJSON(checkResultPath(dir), last)
	}
	job.Started = time.Now()
	err = writeCheckJSON(filepath.Join(dir, "job.json"), job)
	unlock()
	if err != nil {
		return err
	}

	log, err := os.Create(logPath)
	if err != nil {
		return err
	}
	defer log.Close()
	fmt.Fprintf(log, "$ %s\n# in %s\n", job.Command, job.Dir)
	c := exec.Command("nice", "-n", "10", "sh", "-c", job.Command)
	c.Dir, c.Stdout, c.Stderr = job.Dir, log, log
	c.Env = os.Environ()
	for name, value := range map[string]string{"GOMAXPROCS": strconv.Itoa(procs), "NO_COLOR": "1"} {
		if _, set := os.LookupEnv(name); !set {
			c.Env = append(c.Env, name+"="+value)
		}
	}
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	r := checkResult{State: "pass", Tree: job.Tree}
	if err := c.Start(); err != nil {
		fmt.Fprintln(log, "#", err)
		r.State, r.Exit = "fail", 127
		return finish(r)
	}
	// The whole process group goes: a suite's own children must not outlive it.
	var why atomic.Value
	done := make(chan struct{})
	go func() {
		timer := time.NewTimer(time.Duration(job.Timeout * float64(time.Second)))
		defer timer.Stop()
		select {
		case <-done:
			return
		case <-timer.C:
			why.Store("timeout")
		case <-stop:
			why.Store("stopped")
		}
		_ = syscall.Kill(-c.Process.Pid, syscall.SIGTERM)
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
		}
	}()
	err = c.Wait()
	close(done)
	r.Seconds = time.Since(job.Started).Seconds()
	r.Exit = c.ProcessState.ExitCode()
	if err != nil {
		r.State = "fail"
	}
	if cause, ok := why.Load().(string); ok {
		r.State = cause
		if r.Exit <= 0 {
			r.Exit = 143
		}
	}
	fmt.Fprintf(log, "# %s, exit %d, %.1fs\n", r.State, r.Exit, r.Seconds)
	if job.Tree != "" {
		r.Moved = checkTree(job.Dir) != job.Tree
	}
	if err := finish(r); err != nil {
		return err
	}
	if r.State != "pass" || r.Moved {
		return nil
	}
	if unlock, err = lockCheckKey(job.Key); err != nil {
		return err
	}
	defer unlock()
	r.Log, r.Finished = logPath, time.Now()
	return writeCheckJSON(filepath.Join(checkKeyDir(job.Key), "pass.json"), r)
}

func stopChecks(ids []string) (int, error) {
	for _, id := range ids {
		job, err := readCheckJob(id)
		if err != nil {
			return 2, fmt.Errorf("no run %s", id)
		}
		// The held lock proves the recorded PID is still this job's worker.
		if job.PID == 0 || !checkAlive(id) {
			fmt.Printf("%s is not running\n", id)
			continue
		}
		if err := syscall.Kill(job.PID, syscall.SIGTERM); err != nil {
			return 1, err
		}
		fmt.Printf("%s stopping\n", id)
	}
	return 0, nil
}
