package cmd

import (
	"strings"
	"testing"
	"time"
)

// A worker past its time is told once to report what works; the lead is not
// woken for it, and a hand-over does not repeat it.
func TestBatchTellsALongWorkerOnceToWrapUp(t *testing.T) {
	f := newBatchFixture(t, "codex") // its Dispatches launched an hour ago
	f.kind = "ticket"
	f.start(t, "task-a", "task-b")
	now := time.Now()
	if line := f.tick(t, now.Add(50*time.Minute)); strings.Contains(line, "WRAP-UP") {
		t.Fatalf("told too early: %q", line)
	}
	f.sends(t)
	line := f.tick(t, now.Add(61*time.Minute))
	sends := strings.Join(f.sends(t), "\n")
	if strings.Count(line, "WRAP-UP") != 2 || !strings.Contains(sends, "--terminal term_w_task-a") ||
		!strings.Contains(sends, "## Remaining") || strings.Contains(sends, "--terminal term_0") {
		t.Fatalf("line=%q sends=%q", line, sends)
	}
	f.start(t, "task-a", "task-b")
	if line := f.tick(t, now.Add(62*time.Minute)); strings.Contains(line, "WRAP-UP") {
		t.Fatalf("told twice: %q", line)
	}
}

// A release watches production for as long as its profile says.
func TestWrapUpLimitFollowsTheKindOfWork(t *testing.T) {
	for kind, want := range map[string]time.Duration{
		"ticket": 2 * time.Hour, "repair": 2 * time.Hour, "phase-qa": 4 * time.Hour, "phase": 4 * time.Hour, "release": 0, "design": 0,
	} {
		if got := batchWrapUpAfter(kind); got != want {
			t.Errorf("%s: %v, want %v", kind, got, want)
		}
	}
}
